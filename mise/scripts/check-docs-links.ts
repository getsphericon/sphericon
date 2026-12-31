// ADR 0259: a Docs link a release carries answers for good, so every one of them is in the registry
// (internal/kernel/docslinks/links.json) the documentation site keeps answering. A Provider's guide
// is not in it and not checked here: its manifest names it (ADR 0422). This fails when:
// - a path of the registry does not start with `/` or carries a `?query` or a `#fragment`;
// - a shipped source holds a getsphericon.com address that is not the site followed by a
//   registered path, or one with a fragment;
// - the frontend's code or its translations hold a literal address of another host than the site
//   or a reserved example one (RFC 2606, RFC 6761): a vendor's page is reached through a Docs link.
//   The contract's production server is an address the frontend's samples call, not a page, and the
//   project's own community is linked as it is.
// With --remote it also asks the live site for every registered path, the release's gate: a release
// never carries a link to a page not yet written.
import { spawnSync } from 'node:child_process'

import registry from '../../internal/kernel/docslinks/links.json' with { type: 'json' }
import external from '../../openapi/external.openapi.json' with { type: 'json' }

const registryPath = 'internal/kernel/docslinks/links.json'
const site = 'https://getsphericon.com'

const registered = new Set(Object.values(registry))
const errors: string[] = []

for (const [id, path] of Object.entries(registry)) {
  if (!path.startsWith('/') || /[?#]/.test(path)) {
    errors.push(
      `${registryPath}: ${id} is ${path}, not a path that starts with / and has no ? or #`,
    )
  }
}

// The sources a release ships, tests, fixtures and generated files aside; the two files that hold
// the site's base hold no path.
const shipped = [
  'cmd',
  'config',
  'internal',
  'src',
  'locales',
  'charts',
  ':(exclude,attr:linguist-generated=true)',
  ':(exclude,glob)**/testdata/**',
  ':(exclude,glob)**/*_test.go',
  ':(exclude,glob)**/*.test.ts',
  ':(exclude,glob)**/*.test.tsx',
  ':(exclude)src/test',
  ':(exclude)internal/testhelper',
  ':(exclude)internal/fixtures',
  `:(exclude)${registryPath}`,
  ':(exclude)internal/kernel/docslinks/docslinks.go',
  ':(exclude)src/utils/docs.ts',
]

// Each match of pattern in the files of pathspecs: its place and the address. `git grep -o -n -z`
// prints <path> NUL <line> NUL <match> per match and exits 1 on none; --untracked reads a new file
// before it is added.
function matches(pattern: string, pathspecs: string[]): { where: string; url: string }[] {
  const grep = spawnSync(
    'git',
    ['grep', '--untracked', '-o', '-n', '-z', '-E', '-e', pattern, '--', ...pathspecs],
    { encoding: 'utf8', maxBuffer: 64 * 1024 * 1024 },
  )
  if (grep.status !== 0 && grep.status !== 1) {
    process.stderr.write(grep.stderr)
    process.exit(2)
  }
  const found: { where: string; url: string }[] = []
  for (const record of grep.stdout.split('\n')) {
    const [path, line, match] = record.split('\0')
    if (path === undefined || path === '' || match === undefined) {
      continue
    }
    // An address that ends a sentence keeps the sentence's punctuation out.
    let url = match
    while (/[.,;:]$/.test(url)) {
      url = url.slice(0, -1)
    }
    found.push({ where: `${path}:${line}`, url })
  }
  return found
}

for (const { where, url } of matches(
  String.raw`https?://(www\.)?getsphericon\.com[^][[:space:]"'\`()<>{}]*`,
  shipped,
)) {
  const { pathname, search, hash } = new URL(url)
  if (hash !== '' || search !== '') {
    errors.push(`${where}: ${url} has a ?query or a #fragment; a Docs link names a page`)
  } else if (!url.startsWith(`${site}/`) && url !== site) {
    errors.push(`${where}: ${url} is not on ${site}`)
  } else if (!registered.has(pathname)) {
    errors.push(`${where}: ${url} is not a path of ${registryPath}`)
  }
}

// A reserved name for examples and placeholders: example.com, a subdomain of it, *.example, *.test.
const reserved = /(^|\.)example\.(com|org|net)$|\.(example|test|invalid|localhost)$/
const frontendSources = [
  'src',
  'locales',
  ':(exclude,attr:linguist-generated=true)',
  ':(exclude,glob)**/*.test.ts',
  ':(exclude,glob)**/*.test.tsx',
  ':(exclude)src/test',
  ':(exclude)src/utils/docs.ts',
]
// The help menu's link: the project's own page, which GitHub keeps answering if the repository moves.
const community = 'https://github.com/getsphericon/sphericon/discussions'
const apiHosts = new Set(external.servers.map((server) => new URL(server.url).hostname))
for (const { where, url } of matches(
  String.raw`https?://[a-z0-9-]+(\.[a-z0-9-]+)+(/[^][[:space:]"'\`()<>{}]*)?`,
  frontendSources,
)) {
  const host = new URL(url).hostname
  if (
    url !== community &&
    host !== 'getsphericon.com' &&
    !apiHosts.has(host) &&
    !reserved.test(host)
  ) {
    errors.push(`${where}: ${url} is another site; link its page on ours through a Docs link`)
  }
}

if (process.argv.includes('--remote')) {
  const answers = await Promise.all(
    Object.entries(registry).map(async ([id, path]) => {
      const response = await fetch(site + path, {
        redirect: 'follow',
        signal: AbortSignal.timeout(30_000),
      })
      return { id, path, status: response.status, ok: response.ok }
    }),
  )
  for (const { id, path, status, ok } of answers) {
    if (!ok) {
      errors.push(`${site}${path} (${id}) answers ${status}: write its page on the site first`)
    }
  }
}

if (errors.length > 0) {
  process.stderr.write(
    `${errors.join('\n')}\n\nADR 0259: every Docs link is a path of ${registryPath}.\n`,
  )
  process.exit(1)
}
