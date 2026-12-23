// The checks that cover this branch's change against origin/main, committed or not: the ones CI runs
// on every branch (check:adr, check:i18n, check:upgrade on the last commit), then check:vet and
// check:be on the changed Go packages and their importers, and check:copies when its inputs changed.
// check:fe and the tests are left to CI. It is the local signal to run when it is worth the machine's
// time: `mise run land` runs none of it, and CI runs all of it on the pull request.
//
//   mise run check:diff
import { execFileSync, spawnSync } from 'node:child_process'

import { handwritten, lintPackages, planFor } from './diff-checks.ts'
import { changedFiles, changedPackages, importers } from './go-packages.ts'

// The first red check stops the run with its status and one readable line.
function run(task: string, args: string[] = []): void {
  const status = spawnSync('mise', ['run', task, ...args], { stdio: 'inherit' }).status ?? 1
  if (status !== 0) {
    process.stderr.write(`\ncheck:diff: ${task} failed\n`)
    process.exit(status)
  }
}

const plan = planFor(changedFiles())
const leftToCi: string[] = []

// The branch-wide checks, cheapest first.
run('check:adr')
run('check:i18n')
run('check:upgrade')
if (plan.go) {
  run('check:vet')
  // golangci-lint reads an import path as a directory: it is given ./relative ones.
  const modulePath = execFileSync('go', ['list', '-m'], { encoding: 'utf8' }).trim()
  const changed = changedPackages()
  const { packages, importersLeftToCi } = lintPackages(
    handwritten(modulePath, changed),
    changed.length === 0 ? [] : handwritten(modulePath, importers(new Set(changed))),
  )
  if (importersLeftToCi > 0) {
    leftToCi.push(`check:be on importers (${importersLeftToCi} packages)`)
  }
  if (packages.length > 0) {
    run(
      'check:be',
      packages.map((path) => path.replace(modulePath, '.')),
    )
  }
}
if (plan.copies) {
  run('check:copies')
}
if (plan.frontend) {
  leftToCi.push('check:fe (tsc, oxlint over the whole project)')
}
process.stdout.write(`check:diff: left to CI: ${[...leftToCi, 'the tests'].join(', ')}\n`)
