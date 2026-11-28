// .gitattributes is the one list of generated files: its `linguist-generated` patterns. This checks
// that the list and the files agree, in both directions:
// - every tracked file with a generated header (Go's `// Code generated … DO NOT EDIT.` line, or
//   `// @ts-nocheck` on the frontend, in its first lines) is marked `linguist-generated`;
// - every `linguist-generated` pattern still matches a tracked file.
// A file under a `testdata/` directory is a fixture of a test, whatever its header says.
import { execFileSync, spawnSync } from 'node:child_process'
import { readFileSync } from 'node:fs'

const header = String.raw`^(// Code generated .* DO NOT EDIT\.|// @ts-nocheck)$`
const headLines = 5

// The files with a header that git's own pathspecs leave in: not marked generated, not a fixture.
// `git grep -n -z` prints <path> NUL <line> NUL <text> per match; it exits 1 on no match.
const grep = spawnSync(
  'git',
  [
    'grep',
    '-n',
    '-z',
    '-E',
    '-e',
    header,
    '--',
    '.',
    ':(exclude,attr:linguist-generated=true)',
    ':(exclude,glob)**/testdata/**',
  ],
  { encoding: 'utf8', maxBuffer: 64 * 1024 * 1024 },
)
if (grep.status !== 0 && grep.status !== 1) {
  process.stderr.write(grep.stderr)
  process.exit(2)
}
const unmarked = new Set(
  grep.stdout
    .split('\n')
    .map((match) => match.split('\0'))
    .filter(([path, line]) => path !== undefined && path !== '' && Number(line) <= headLines)
    .map(([path]) => path),
)

const errors = [...unmarked].map(
  (path) =>
    `${path} has a generated header, but no .gitattributes pattern marks it linguist-generated`,
)

for (const line of readFileSync('.gitattributes', 'utf8').split('\n')) {
  const [pattern, ...attributes] = line.trim().split(/\s+/)
  if (
    pattern === undefined ||
    pattern === '' ||
    pattern.startsWith('#') ||
    !attributes.some((attribute) => attribute.startsWith('linguist-generated'))
  ) {
    continue
  }
  // A gitattributes pattern without a slash matches a name at any depth.
  const glob = pattern.includes('/') ? pattern.replace(/^\//, '') : `**/${pattern}`
  if (execFileSync('git', ['ls-files', '--', `:(glob)${glob}`], { encoding: 'utf8' }) === '') {
    errors.push(`.gitattributes: ${pattern} matches no tracked file; remove its line`)
  }
}

for (const error of errors) {
  process.stderr.write(`error: ${error}\n`)
}
process.exit(errors.length > 0 ? 1 : 0)
