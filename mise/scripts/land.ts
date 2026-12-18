// Opens the pull request for the work of this worktree, the way AGENTS.md describes it: rebase onto a
// freshly fetched origin/main, check the title and the body it writes (check:pr-title, check:pr-body:
// instant, and the pull request is opened with them), then push the branch and open (or reuse) the
// pull request. It runs no check of the code: CI runs them all, and `mise run check:diff` runs the
// ones that cover the change locally when that is worth the machine's time. A failed check or a
// rebase conflict ends with a one-line `land: <task> failed` (the conflicted files and, when all are
// generated, the way out) and the child's exit status. Nothing reaches main from here: it is merged
// on GitHub once CI is green.
//
//   mise run land -- --door <one-way|two-way> --blast <word> [--ai <none|helped|wrote>]
//     [--title <conventional commit>] [<issue>...]
//
// A worktree lands from its own branch with a clean tree. Each <issue> is the ticket the work was for: the body says
// `Closes #<n>` and GitHub closes it when the pull request is merged. The title defaults to the
// subject of the branch's only commit; with several commits pass --title, because the repository
// squashes with it and release-please reads it. --door and --blast fill the template's "Merge Danger".
import { execFileSync } from 'node:child_process'

import { conflictMessage, exitStatus, generatedFiles } from './land-parts.ts'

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
  '- **After:** CI runs the checks and the tests.',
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

// The title and the body land writes, checked as CI checks them before the pull request opens.
run('mise', ['run', 'check:pr-title'], { SPHERICON_PR_TITLE: title })
run('mise', ['run', 'check:pr-body'], { SPHERICON_PR_BODY: body })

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
