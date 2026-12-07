// Waits for a pull request's CI and says only what matters: one line when the checks are done, and
// for a red one its name, link and the tail of its failed job's log. With --merge it squashes the
// pull request once every check passed, after `gh pr update-branch --rebase` (and another wait) when
// GitHub reports it behind main. Run it in the background and wait for it to exit: 0 green (merged
// with --merge), 1 red or timed out.
//
//   mise run pr:wait -- [--merge] [<pr>]
//
// `gh pr checks --watch` alone exits at once when it runs before the workflows have registered their
// checks, which is right after a push: this waits for every check the ruleset requires of main to
// appear, and for the set to hold still for a grace period, before it trusts an all-done answer.
import { spawnSync } from 'node:child_process'
import { stripVTControlCharacters } from 'node:util'

import { z } from 'zod'

const checkList = z.array(
  z.object({ name: z.string(), bucket: z.string(), link: z.string(), workflow: z.string() }),
)
type Check = z.infer<typeof checkList>[number]

const pollSeconds = 20
const graceSeconds = 40
const timeoutMinutes = Number(process.env.SPHERICON_PR_WAIT_MINUTES ?? '60')
const logLines = 60

function gh(args: string[]): { status: number; out: string; err: string } {
  const r = spawnSync('gh', args, { encoding: 'utf8' })
  return { status: r.status ?? 1, out: r.stdout.trim(), err: r.stderr.trim() }
}

function fail(message: string): never {
  process.stderr.write(`pr:wait: ${message}\n`)
  process.exit(1)
}

function sleep(seconds: number): void {
  Atomics.wait(new Int32Array(new SharedArrayBuffer(4)), 0, 0, seconds * 1000)
}

const merge = process.env.usage_merge === 'true'
let pr = process.env.usage_pr ?? ''
if (pr === '') {
  const current = gh(['pr', 'view', '--json', 'number', '--jq', '.number'])
  if (current.status !== 0) {
    fail(`no pull request for this branch: ${current.err}`)
  }
  pr = current.out
}
if (!/^\d+$/.test(pr)) {
  fail(`'${pr}' is not a pull request number`)
}

function checks(): Check[] {
  // gh exits 8 while checks are pending and 1 when one failed; the JSON is printed either way.
  const r = gh(['pr', 'checks', pr, '--json', 'name,bucket,link,workflow'])
  if (r.out === '') {
    return []
  }
  return checkList.parse(JSON.parse(r.out))
}

// The checks the ruleset requires of main. A fast workflow (the body's) can be all done while CI has not
// registered yet, and a pull request that conflicts with main runs no CI at all: until each of these
// has reported, an all-done answer is early. Unreadable rules leave the grace period alone to judge.
function requiredChecks(): string[] {
  const r = gh([
    'api',
    'repos/{owner}/{repo}/rules/branches/main',
    '--jq',
    '.[] | select(.type == "required_status_checks") | .parameters.required_status_checks[].context',
  ])
  return r.status === 0 && r.out !== '' ? r.out.split('\n') : []
}

const required = requiredChecks()

function summary(list: Check[]): string {
  const counts = new Map<string, number>()
  for (const c of list) {
    counts.set(c.bucket, (counts.get(c.bucket) ?? 0) + 1)
  }
  return [...counts].map(([bucket, n]) => `${n} ${bucket}`).join(', ')
}

// Until every check is done and the set has not changed for the grace period.
function waitForChecks(): Check[] {
  const deadline = Date.now() + timeoutMinutes * 60_000
  let doneSince = 0
  let doneKey = ''
  let last = ''
  for (;;) {
    const list = checks()
    const pending = list.filter((c) => c.bucket === 'pending')
    const missing = required.filter((name) => !list.some((c) => c.name === name))
    const line =
      (list.length === 0 ? 'no checks yet' : summary(list)) +
      (missing.length > 0 ? `; not reported yet: ${missing.join(', ')}` : '')
    if (line !== last) {
      process.stdout.write(`#${pr}: ${line}\n`)
      last = line
    }
    if (list.some((c) => c.bucket === 'fail' || c.bucket === 'cancel')) {
      return list
    }
    if (list.length > 0 && pending.length === 0 && missing.length > 0) {
      if (view('mergeable') === 'CONFLICTING') {
        fail(
          `#${pr} conflicts with main, so CI does not run on it: rebase onto origin/main and push`,
        )
      }
      doneKey = ''
    } else if (list.length > 0 && pending.length === 0) {
      const key = list
        .map((c) => c.name)
        .toSorted()
        .join('\n')
      if (key !== doneKey) {
        doneKey = key
        doneSince = Date.now()
      } else if (Date.now() - doneSince >= graceSeconds * 1000) {
        return list
      }
    } else {
      doneKey = ''
    }
    if (Date.now() > deadline) {
      fail(`#${pr}: CI still running after ${timeoutMinutes} minutes`)
    }
    sleep(pollSeconds)
  }
}

// A log line is "<time> <text>": the text, without its colours.
function logText(line: string): string {
  return stripVTControlCharacters(line.replace(/^\d{4}-\d\d-\d\dT[\d:.]+Z ?/, ''))
}

// The tail of the failed step: the job's log up to its first `##[error]`, from that step's start. The
// job's own log, because `gh run view --log-failed` prints nothing while the run's other jobs go on.
function failedStepTail(job: string): string[] {
  const log = gh([
    'api',
    '--allow-escape-sequences',
    `repos/{owner}/{repo}/actions/jobs/${job}/logs`,
  ])
  const lines = log.out.split('\n')
  const error = lines.findIndex((l) => l.includes('##[error]'))
  const end = error === -1 ? lines.length : error + 1
  const start = lines.slice(0, end).findLastIndex((l) => l.includes('##[group]Run '))
  return lines.slice(Math.max(start, end - logLines, 0), end)
}

function reportFailures(list: Check[]): never {
  for (const c of list.filter((check) => check.bucket === 'fail' || check.bucket === 'cancel')) {
    process.stdout.write(`\nFAIL ${c.workflow ? `${c.workflow} / ` : ''}${c.name}\n  ${c.link}\n`)
    const job = /\/actions\/runs\/\d+\/job\/(\d+)/.exec(c.link)?.[1]
    if (job === undefined) {
      continue
    }
    process.stdout.write(
      failedStepTail(job)
        .map((l) => `  ${logText(l)}`)
        .join('\n') + '\n',
    )
  }
  fail(`#${pr} is red`)
}

function view(field: string): string {
  return gh(['pr', 'view', pr, '--json', field, '--jq', `.${field}`]).out
}

// GitHub computes the merge state after the checks settle and reads UNKNOWN until then.
function mergeState(): string {
  for (let i = 0; i < 6; i++) {
    const state = view('mergeStateStatus')
    if (state !== 'UNKNOWN') {
      return state
    }
    sleep(5)
  }
  return 'UNKNOWN'
}

for (let rebases = 0; ; rebases++) {
  // The commit whose checks are watched: the merge is refused if the head moves on from it.
  const head = view('headRefOid')
  const list = waitForChecks()
  if (list.some((c) => c.bucket === 'fail' || c.bucket === 'cancel')) {
    reportFailures(list)
  }
  if (view('headRefOid') !== head) {
    process.stdout.write(`#${pr}: the branch moved on while CI ran, waiting for the new head\n`)
    continue
  }
  process.stdout.write(`#${pr}: CI green on ${head.slice(0, 9)}\n`)
  if (!merge) {
    process.exit(0)
  }

  const state = mergeState()
  if (state === 'BEHIND' && rebases < 3) {
    process.stdout.write(`#${pr}: behind main, rebasing it and waiting for CI again\n`)
    const update = gh(['pr', 'update-branch', pr, '--rebase'])
    if (update.status !== 0) {
      fail(`gh pr update-branch: ${update.err}`)
    }
    // Until GitHub reports the rebased head: before that, the old head's green checks would answer.
    for (let i = 0; view('headRefOid') === head; i++) {
      if (i === 24) {
        fail('the rebased head did not show up within two minutes')
      }
      sleep(5)
    }
    continue
  }
  // An admin's plain merge bypasses what the ruleset requires, so only a clean state merges: BLOCKED
  // (an owner's review a CODEOWNERS path needs) is the user's to decide, never --admin from here.
  if (state !== 'CLEAN') {
    fail(`#${pr} is green but its merge state is ${state}; merge it by hand once that is resolved`)
  }
  const merged = gh(['pr', 'merge', pr, '--squash', '--match-head-commit', head])
  if (merged.status !== 0) {
    fail(`gh pr merge: ${merged.err}`)
  }
  process.stdout.write(
    `#${pr}: merged as ${gh(['pr', 'view', pr, '--json', 'mergeCommit', '--jq', '.mergeCommit.oid']).out}\n`,
  )
  process.exit(0)
}
