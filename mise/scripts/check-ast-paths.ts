// The path tests of the ast-grep rules: what `ast-grep test` cannot exercise. Its cases are code
// with no path, so a rule's `files` and `ignores` (a folder where the rule does not apply, a listed
// exception) go untested there. Each ast-grep/path-tests/<rule>.json names one piece of code, the
// paths where the rule must flag it and the paths where it must pass. The code is written at every
// one of those paths in a scratch tree beside a copy of sgconfig.yml and the rules, and one scan of
// that tree must flag exactly the `flagged` paths.
import { spawnSync } from 'node:child_process'
import {
  cpSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  readdirSync,
  rmSync,
  writeFileSync,
} from 'node:fs'
import { tmpdir } from 'node:os'
import { dirname, join } from 'node:path'

import { z } from 'zod'

const pathTest = z.object({
  id: z.string(),
  code: z.string(),
  flagged: z.array(z.string()),
  passes: z.array(z.string()),
})
const finding = z.object({ file: z.string() })

const dir = 'ast-grep/path-tests'

function flaggedIn(test: z.infer<typeof pathTest>): Set<string> {
  const root = mkdtempSync(join(tmpdir(), 'ast-grep-paths-'))
  try {
    cpSync('sgconfig.yml', join(root, 'sgconfig.yml'))
    cpSync('ast-grep/rules', join(root, 'ast-grep/rules'), { recursive: true })
    for (const path of [...test.flagged, ...test.passes]) {
      mkdirSync(dirname(join(root, path)), { recursive: true })
      writeFileSync(join(root, path), test.code)
    }
    // The globs of `files` and `ignores` are matched against the paths under the scanned root.
    const scan = spawnSync('ast-grep', ['scan', '--filter', `^${test.id}$`, '--json=stream'], {
      cwd: root,
      encoding: 'utf8',
    })
    // ast-grep exits 1 when it finds an error, 2 or more when the scan itself fails.
    if (scan.status !== 0 && scan.status !== 1) {
      process.stderr.write(scan.stderr)
      process.exit(2)
    }
    return new Set(
      scan.stdout
        .split('\n')
        .filter((line) => line !== '')
        .map((line) => finding.parse(JSON.parse(line)).file),
    )
  } finally {
    rmSync(root, { recursive: true, force: true })
  }
}

const failures = readdirSync(dir)
  .filter((name) => name.endsWith('.json'))
  .flatMap((name) => {
    const test = pathTest.parse(JSON.parse(readFileSync(join(dir, name), 'utf8')))
    const flagged = flaggedIn(test)
    return [
      ...test.flagged
        .filter((path) => !flagged.has(path))
        .map((path) => `${test.id}: ${path} is not flagged; it should be (${dir}/${name})`),
      ...test.passes
        .filter((path) => flagged.has(path))
        .map((path) => `${test.id}: ${path} is flagged; it should pass (${dir}/${name})`),
    ]
  })
for (const failure of failures) {
  process.stderr.write(`${failure}\n`)
}
process.exit(failures.length === 0 ? 0 : 1)
