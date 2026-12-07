// Opens the pull request for the work of this worktree, the way AGENTS.md describes it: rebase onto a
// freshly fetched origin/main, the checks CI runs on the title, the body and the rebased branch (ADR
// numbers, i18n drift, a breaking change's `Upgrade:` line), then push the branch and open (or reuse)
// the pull request. The full check and test suites are CI's job: the checks and tests that
// cover the change are run before this, by hand. Nothing reaches main from here: it is merged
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
import { mkdtempSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

type Ai = 'none' | 'helped' | 'wrote'

const aiLines: Record<Ai, string> = {
  none: 'No AI tool was used.',
  helped: 'An AI tool helped; I reviewed the change and understand every line.',
  wrote: 'An AI tool wrote most of the change; I reviewed it and understand every line.',
}

function run(command: string, args: string[], env: Record<string, string> = {}): void {
  execFileSync(command, args, { stdio: 'inherit', env: { ...process.env, ...env } })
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
run('git', ['rebase', 'origin/main'])
if (output('git', ['rev-parse', 'HEAD']) === output('git', ['rev-parse', 'origin/main'])) {
  fail('nothing to land, HEAD is origin/main')
}

const subjects = output('git', ['log', '--reverse', '--format=%s', 'origin/main..HEAD']).split('\n')
const [onlySubject] = subjects
const title = titleFlag ?? (subjects.length === 1 ? onlySubject : undefined)
if (title === undefined) {
  fail(`${subjects.length} commits: pass --title, the squashed commit takes it`)
}

const evidence = 'the checks and tests that cover the change passed locally; CI runs the full suite'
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
