// The pure parts of `mise run check:diff` (check-diff.ts): which checks a changed-file list calls for
// and which Go packages check:be lints.

export interface Plan {
  // check:vet and check:be: any Go file changed (they pick the packages themselves).
  go: boolean
  // check:be over the whole module: a rule of the linter's config can refuse a package that the change
  // does not touch.
  lintConfig: boolean
  // check:ast: its rules read Go and TypeScript.
  ast: boolean
  // check:deps: knip reads the TypeScript and the package manifests.
  deps: boolean
  // check:providers: which files it scans is its own list (internal/providerguard); it takes seconds, so
  // only a change of Markdown alone skips it.
  providers: boolean
  // check:arch, when a boundary itself changed; importsChanged says whether an import did.
  boundaries: boolean
  // check:copies: its inputs are the Go and TypeScript sources, the fixtures, the contracts and the
  // click-to-load rule (internal/contractcopy).
  copies: boolean
  // check:fe is not run here (tsc and oxlint cover the whole project); the plan only says it was
  // left to CI.
  frontend: boolean
}

function isTypeScript(file: string): boolean {
  return file.endsWith('.ts') || file.endsWith('.tsx')
}

function isGoSource(file: string): boolean {
  return file.endsWith('.go') && !file.split('/').includes('testdata')
}

export function planFor(files: string[]): Plan {
  return {
    go: files.some((file) => file.endsWith('.go')),
    lintConfig: files.includes('.golangci.yml'),
    ast: files.some(
      (file) =>
        file.endsWith('.go') ||
        isTypeScript(file) ||
        file.startsWith('ast-grep/') ||
        file === 'sgconfig.yml',
    ),
    deps: files.some(
      (file) => isTypeScript(file) || file === 'package.json' || file.endsWith('/package.json'),
    ),
    providers: files.some((file) => !file.endsWith('.md')),
    boundaries: files.includes('easement.yml'),
    copies: files.some(
      (file) =>
        isGoSource(file) ||
        isTypeScript(file) ||
        (file.startsWith('fixtures/') && file.endsWith('.yml')) ||
        /^(ee\/)?openapi\/.*\.openapi\.json$/.test(file) ||
        file.startsWith('ast-grep/rules/'),
    ),
    frontend: files.some(
      (file) =>
        (file.startsWith('src/') ||
          file.startsWith('ee/console/') ||
          file.startsWith('packages/') ||
          file.startsWith('libs/')) &&
        (isTypeScript(file) || file.endsWith('.css')),
    ),
  }
}

// The lines that import a package or a module.
const importForms = [
  // A Go import spec, alone on its line, with or without a name.
  /^(?:(?!return\b)[\w.]+ )?"[^"\s]+"$/,
  // An import statement of either language.
  /^import\b/,
  // The last line of a long TypeScript import, and a re-export.
  /\bfrom ['"]/,
  // A dynamic import and a require.
  /\b(?:import|require)\(/,
]

// Whether a diff of the Go and TypeScript sources adds or drops an import: easement indexes the whole
// repository for minutes, and only an import can cross a boundary.
export function importsChanged(diff: string): boolean {
  return diff
    .split('\n')
    .filter((line) => line.startsWith('+') || line.startsWith('-'))
    .some((line) => importForms.some((form) => form.test(line.slice(1).trim())))
}

// A change to a widely imported package would lint most of the repo, through heavy.
export const maxLintPackages = 40

// The generated trees, which check:be leaves out of a whole run too (mise/tasks.toml): golangci-lint
// drops every finding there, after half an hour on a cold gen/external.
function isHandwritten(modulePath: string, path: string): boolean {
  const [tree, sub] = path
    .slice(modulePath.length + 1)
    .replace(/^ee\/gen\b/, 'gen')
    .split('/')
  return tree !== 'gen' && (tree !== 'ent' || sub === 'schema')
}

export function handwritten(modulePath: string, packages: string[]): string[] {
  return packages.filter((path) => isHandwritten(modulePath, path))
}

// The packages check:be lints: the changed ones and their importers, or the changed ones alone when
// that is more than maxLintPackages; `importersLeftToCi` is then how many packages that leaves out.
export function lintPackages(
  changed: string[],
  importers: string[],
): { packages: string[]; importersLeftToCi: number } {
  const all = [...new Set([...changed, ...importers])].toSorted()
  if (all.length <= maxLintPackages) {
    return { packages: all, importersLeftToCi: 0 }
  }
  return {
    packages: [...new Set(changed)].toSorted(),
    importersLeftToCi: all.length - new Set(changed).size,
  }
}
