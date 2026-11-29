// Builds dist/emaildoc.js: the editor's own export code as one IIFE for the Go binary's embedded
// JavaScript runtime (goja), and dist/schema.json: the node and mark listing derived from the same
// extensions. `mise run build:emaildoc` runs it and copies both into internal/kernel/emaildoc/.
import { mkdirSync, readdirSync, readFileSync, realpathSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { runInThisContext } from 'node:vm'

import { build, transformSync } from 'esbuild'
import type { Plugin } from 'esbuild'

const editorDist = realpathSync(join(import.meta.dirname, 'node_modules/@react-email/editor/dist'))

// The image node is not a public export of @react-email/editor: it sits in an internal chunk whose
// file name carries a content hash, so the chunk is found by the symbol it exports.
function imageChunk(): string {
  const found = readdirSync(editorDist).filter(
    (name) =>
      name.startsWith('extension-') &&
      name.endsWith('.mjs') &&
      readFileSync(join(editorDist, name), 'utf8').includes('export { createImageExtension as t }'),
  )
  const [chunk, ...others] = found
  if (chunk === undefined || others.length > 0) {
    throw new Error(
      `expected one editor chunk exporting createImageExtension, found ${found.length}`,
    )
  }
  return join(editorDist, chunk)
}

/** A rewrite of a dependency's source: in the files `file` matches, `pattern` becomes `replacement`. */
interface Rewrite {
  file: RegExp
  pattern: RegExp
  replacement: string | ((match: string, ...groups: string[]) => string)
}

// Source rewrites for what goja cannot run. Each must match exactly once, so a dependency update that
// moves the code fails the build instead of silently shipping the unpatched version.
//
// - goja has no dynamic import(). The only one in the render path is the code block's lazy Prism
//   language loader, which a server render never reaches: it becomes a rejected promise.
// - @react-email/render loads Prettier with import() for its `pretty` pass, which esbuild inlines:
//   250 KB of the bundle that the render never runs (src/entry.ts passes `pretty: false`).
//   The load becomes a rejected promise, so Prettier leaves the bundle.
// - react-email's code block registers every Prism language (about 400 names, 14,000 lines) when
//   its module loads. In goja that is nearly all of a runtime's start (3 to 7 seconds on a quiet
//   machine, 15 or more on one a full test run shares), and their regular expressions are nearly
//   all of the bundle's compile (2 of its 2 seconds), which a document without a code block never
//   needs. The registration becomes `registerCodeLanguages`, which the host calls before it
//   renders a code block (internal/kernel/emaildoc), and its source a string that only that call
//   compiles; the first read of `Prism.languages` still runs it, in case the host does not. The
//   same languages register in the same order, so a code block exports as before, and the bundle
//   compiles in about 0.2 seconds and starts a runtime in about 0.1.
// - composeReactEmail derives a plain-text part from the HTML on every render, which no caller
//   reads: the sender derives its own from the final HTML, tracked links and footer included. The
//   derivation becomes an empty string, so the render skips it (src/entry.ts returns no text).
const rewrites: Rewrite[] = [
  {
    file: /@react-email[\\/]editor[\\/]dist[\\/].*\.mjs$/,
    pattern: /import\(\s*(?:\/\*[\s\S]*?\*\/\s*)?`[^`]*`\s*\)/g,
    replacement: "Promise.reject(new Error('dynamic import is not available'))",
  },
  {
    file: /@react-email[\\/]render[\\/]dist[\\/]browser[\\/]index\.mjs$/,
    pattern:
      /Promise\.all\(\[import\("prettier\/standalone"\), import\("prettier\/plugins\/html"\)\]\)/g,
    replacement:
      "Promise.reject(new Error('Prettier is not bundled: the render passes pretty: false'))",
  },
  {
    file: /@react-email[\\/]editor[\\/]dist[\\/]core-[^\\/]*\.mjs$/,
    pattern: /toPlainText\(unformattedHtml\)/g,
    replacement: "''",
  },
  {
    file: /react-email[\\/]dist[\\/]components[\\/]code-block[\\/]prism\.mjs$/,
    pattern:
      /(const Prism\$1 = PrismImport\.default \?\? PrismImport;\n)([\s\S]*)\nexport \{ Prism\$1 as Prism \};/g,
    replacement: (_match, head, languages) =>
      `${head}let languagesRegistered = false;
const codeLanguagesSource = ${JSON.stringify(
        transformSync(`'use strict';\n${languages}`, { minify: true, legalComments: 'none' }).code,
      )};
function registerCodeLanguages() {
  if (languagesRegistered) return;
  languagesRegistered = true;
  new Function('Prism$1', codeLanguagesSource)(Prism$1);
}
globalThis.registerCodeLanguages = registerCodeLanguages;
const Prism = {
  get languages() {
    registerCodeLanguages();
    return Prism$1.languages;
  },
  Token: Prism$1.Token,
  tokenize: (text, grammar) => Prism$1.tokenize(text, grammar),
};
export { Prism };`,
  },
]

// One load applies every rewrite whose file matches, since esbuild takes the contents of the first
// onLoad that returns any and two rewrites may concern one file.
const rewritten = new Map<Rewrite, number>()
const rewriteSources: Plugin = {
  name: 'rewrite-sources',
  setup(b) {
    const filter = new RegExp(rewrites.map((rewrite) => rewrite.file.source).join('|'))
    b.onLoad({ filter }, (args) => {
      let contents = readFileSync(args.path, 'utf8')
      for (const rewrite of rewrites.filter((r) => r.file.test(args.path))) {
        contents = contents.replace(rewrite.pattern, (match: string, ...groups: string[]) => {
          rewritten.set(rewrite, (rewritten.get(rewrite) ?? 0) + 1)
          return typeof rewrite.replacement === 'function'
            ? rewrite.replacement(match, ...groups)
            : rewrite.replacement
        })
      }
      return { contents, loader: 'js' }
    })
  },
}

const resolveImageChunk: Plugin = {
  name: 'resolve-image-chunk',
  setup(b) {
    b.onResolve({ filter: /^#editor-image-extension$/ }, () => ({ path: imageChunk() }))
  },
}

// The shims run before any module of the bundle, so they go in as a classic script before it,
// with the polyfills they take from npm.
const shimsBuild = await build({
  entryPoints: [join(import.meta.dirname, 'src/shims.ts')],
  bundle: true,
  write: false,
  format: 'iife',
  platform: 'browser',
  target: 'es2020',
  minify: true,
  legalComments: 'none',
  logLevel: 'warning',
})
const shims = shimsBuild.outputFiles[0]?.text ?? ''

const outdir = join(import.meta.dirname, 'dist')
mkdirSync(outdir, { recursive: true })

await build({
  entryPoints: [join(import.meta.dirname, 'src/entry.ts')],
  outfile: join(outdir, 'emaildoc.js'),
  bundle: true,
  format: 'iife',
  platform: 'browser',
  target: 'es2020',
  minify: true,
  legalComments: 'none',
  define: { 'process.env.NODE_ENV': '"production"' },
  banner: { js: shims },
  plugins: [rewriteSources, resolveImageChunk],
  logLevel: 'warning',
})

for (const rewrite of rewrites) {
  if (rewritten.get(rewrite) !== 1) {
    throw new Error(
      `expected one match of ${rewrite.pattern} in ${rewrite.file}, got ${rewritten.get(rewrite) ?? 0}`,
    )
  }
}

// The listing for agents comes out of the bundle itself, so it can never describe other extensions
// than the ones that render.
runInThisContext(readFileSync(join(outdir, 'emaildoc.js'), 'utf8'))
writeFileSync(
  join(outdir, 'schema.json'),
  `${JSON.stringify(globalThis.emaildoc.schema(), null, 2)}\n`,
)

// The editor version the bundle was built from: it is the lockfile's pin (the build reads the
// installed package), stored beside every document the server renders.
const editorPackage: { version: string } = JSON.parse(
  readFileSync(join(editorDist, '..', 'package.json'), 'utf8'),
)
writeFileSync(join(outdir, 'editor-version.txt'), `${editorPackage.version}\n`)
