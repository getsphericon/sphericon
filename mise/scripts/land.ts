// Opens the pull request for the work of this worktree, the way AGENTS.md describes it: rebase onto a
// freshly fetched origin/main, the checks CI runs on the title, the body and the rebased branch (ADR
// numbers, i18n drift, a breaking change's `Upgrade:` line), the cheap checks that cover the diff
// against origin/main (check:vet, check:be on the changed Go packages and their importers,
// check:copies when its inputs changed; check:fe and the tests are CI's), then push the branch and
// open (or reuse) the pull request. The full check and test suites are CI's job. A failed check or
// a rebase conflict ends with a one-line `land: <task> failed` (the conflicted files and, when all
// are generated, the way out) and the child's exit status. Nothing reaches main from here: it is
// merged on GitHub once CI is green.
//
//   mise run land -- --door <one-way|two-way> --blast <word> [--ai <none|helped|wrote>]
//     [--title <conventional commit>] [<issue>...]
//
// A worktree lands from its own branch with a clean tree. Each <issue> is the ticket the work was for: the body says
// `Closes #<n>` and GitHub closes it when the pull request is merged. The title defaults to the
// subject of the branch's only commit; with several commits pass --title, because the repository
// squashes with it and release-please reads it. --door and --blast fill the template's "Merge Danger".
import { execFileSync } from 'node:child_process'
import { mkdtempSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

import { changedPackages, importers } from './go-packages.ts'
import {
  conflictMessage,
  evidenceLine,
  exitStatus,
  lintPackages,
  generatedFiles,
  planFor,
} from './land-checks.ts'

type Ai = 'none' | 'helped' | 'wrote'

const aiLines: Record<Ai, string> = {
  none: 'No AI tool was used.',
  helped: 'An AI tool helped; I reviewed the change and understand every line.',
  wrote: 'An AI tool wrote most of the change; I reviewed it and understand every line.',
}

// A failing child ends land with its status and one readable line, not execFileSync's stack trace.
function run(command: string, args: string[], env: Record<string, string> = {}): void {
  try {
    execFileSync(command, args, { stdio: 'inherit', env: { ...process.env, ...env } })
  } catch (error) {
    const task = command === 'mise' && args[0] === 'run' ? args[1] : [command, args[0]].join(' ')
    process.stderr.write(`\nland: ${task} failed\n`)
    process.exit(exitStatus(error))
  }
}

function output(command: string, args: string[]): string {
  return execFileSync(command, args, { encoding: 'utf8' }).trim()
}

function fail(message: string): never {
  process.stderr.write(`land: ${message}\n`)
  process.exit(1)
}

// The task's usage spec (mise/tasks.toml) parses the flags, refuses an unknown --door or --ai and a
// missing --door or --blast, and hands them over as usage_* variables; it has no pattern for the
// issues, which are checked here.
const door = process.env.usage_door
const blast = process.env.usage_blast
const aiValue = process.env.usage_ai ?? 'wrote'
const titleFlag = process.env.usage_title
const issues = (process.env.usage_issue ?? '').split(/\s+/).filter((issue) => issue !== '')

if (door === undefined || blast === undefined) {
  fail(
    'run it as `mise run land -- --door <one-way|two-way> --blast <word> ...`, which parses the flags',
  )
}
for (const issue of issues) {
  if (!/^\d+$/.test(issue)) {
    fail(`'${issue}' is not an issue number`)
  }
}

const branch = output('git', ['branch', '--show-current'])
if (branch === '' || branch === 'main') {
  fail(`HEAD is on '${branch || 'a detached HEAD'}'; work lands from its own branch, never main`)
}
if (output('git', ['status', '--porcelain']) !== '') {
  fail('the working tree is not clean; commit or discard the changes first')
}

run('git', ['fetch', '-q', 'origin'])
try {
  execFileSync('git', ['rebase', 'origin/main'], { stdio: 'inherit' })
} catch (error) {
  const conflicted = output('git', ['diff', '--name-only', '--diff-filter=U'])
    .split('\n')
    .filter(Boolean)
  const attrs =
    conflicted.length === 0
      ? ''
      : execFileSync('git', ['check-attr', '-z', 'linguist-generated', '--', ...conflicted], {
          encoding: 'utf8',
        })
  process.stderr.write(`\n${conflictMessage(conflicted, generatedFiles(attrs))}\n`)
  process.exit(exitStatus(error))
}
if (output('git', ['rev-parse', 'HEAD']) === output('git', ['rev-parse', 'origin/main'])) {
  fail('nothing to land, HEAD is origin/main')
}

const subjects = output('git', ['log', '--reverse', '--format=%s', 'origin/main..HEAD']).split('\n')
const [onlySubject] = subjects
const title = titleFlag ?? (subjects.length === 1 ? onlySubject : undefined)
if (title === undefined) {
  fail(`${subjects.length} commits: pass --title, the squashed commit takes it`)
}

// What covers the diff against origin/main, decided before the body is written so that it says what
// really runs. The Go packages are the changed ones and those that import them, as check:vet picks.
const files = output('git', ['diff', '--name-only', '--no-renames', 'origin/main...HEAD'])
  .split('\n')
  .filter((file) => file !== '')
const plan = planFor(files)
const changed = plan.go ? changedPackages() : []
const { packages: goPackages, importersLeftToCi } = lintPackages(
  changed,
  changed.length === 0 ? [] : importers(new Set(changed)),
)
const leftToCi: string[] = []
const ran = ['check:pr-title', 'check:pr-body', 'check:upgrade', 'check:adr', 'check:i18n']
if (plan.go) {
  ran.push('check:vet')
  if (goPackages.length > 0) {
    ran.push(`check:be (${goPackages.length} packages)`)
  }
  if (importersLeftToCi > 0) {
    leftToCi.push(`check:be on importers (${importersLeftToCi} packages)`)
  }
}
if (plan.copies) {
  ran.push('check:copies')
}
if (plan.frontend) {
  leftToCi.push('check:fe')
}
const evidence = evidenceLine(ran, [...leftToCi, 'the tests'])
const body = [
  '## Issue',
  '',
  issues.length === 0 ? 'None.' : issues.map((issue) => `Closes #${issue}`).join('\n'),
  '',
  '## Summary',
  '',
  subjects.map((subject) => `- ${subject}`).join('\n'),
  '',
  '## Evidence',
  '',
  `- **After:** ${evidence}.`,
  '',
  '## Merge Danger',
  '',
  `**Door:** ${door}`,
  '',
  `**Blast Radius:** ${blast}`,
  '',
  '## AI assistance',
  '',
  ...Object.entries(aiLines).map(([key, line]) => `- [${key === aiValue ? 'x' : ' '}] ${line}`),
  '',
].join('\n')

// What CI runs on the title, the body and the rebased branch, before the branch leaves the machine:
// each of these fails fast here and costs a whole CI run there. A rebase can bring in a second ADR of
// the same number or locale keys whose generated types are stale.
const bodyFile = join(mkdtempSync(join(tmpdir(), 'land-')), 'body.md')
writeFileSync(bodyFile, body)
run('mise', ['run', 'check:pr-title'], { SPHERICON_PR_TITLE: title })
run('mise', ['run', 'check:pr-body'], { SPHERICON_PR_BODY: body })
run('mise', ['run', 'check:upgrade'], {
  SPHERICON_PR_TITLE: title,
  SPHERICON_PR_BODY_FILE: bodyFile,
})
run('mise', ['run', 'check:adr'])
run('mise', ['run', 'check:i18n'])
// The checks that cover the diff, cheapest first; the first red stops the push.
if (plan.go) {
  run('mise', ['run', 'check:vet'])
  if (goPackages.length > 0) {
    if (importersLeftToCi > 0) {
      process.stdout.write(
        `land: check:be on importers (${importersLeftToCi} packages) left to CI\n`,
      )
    }
    // golangci-lint reads an import path as a directory: it is given ./relative ones.
    const modulePath = output('go', ['list', '-m']).trim()
    run('mise', [
      'run',
      'check:be',
      '--',
      ...goPackages.map((path) => path.replace(modulePath, '.')),
    ])
  }
}
if (plan.copies) {
  run('mise', ['run', 'check:copies'])
}
if (plan.frontend) {
  process.stdout.write('land: check:fe (tsc, oxlint over the whole project) is left to CI\n')
}

run('git', ['push', '-u', 'origin', 'HEAD', '--force-with-lease'])

const existing = output('gh', [
  'pr',
  'list',
  '--head',
  branch,
  '--state',
  'open',
  '--json',
  'url',
  '--jq',
  '.[0].url // ""',
])
if (existing === '') {
  run('gh', ['pr', 'create', '--base', 'main', '--head', branch, '--title', title, '--body', body])
} else {
  run('gh', ['pr', 'edit', existing, '--title', title, '--body', body])
  process.stdout.write(`updated ${existing}\n`)
}

process.stdout.write(
  `Pushed ${branch}. \`mise run pr:wait -- --merge\` waits for CI and squashes it once green. ` +
    `Afterwards, from the primary checkout (it drops the databases too):\n` +
    `  mise run worktrees:rm ${output('git', ['rev-parse', '--show-toplevel'])}\n` +
    '  git fetch origin && git rebase origin/main\n',
)
