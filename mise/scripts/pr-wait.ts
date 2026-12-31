// Waits for a pull request's CI and says only what matters: one line when the checks are done, and
// for every red one its name, link, the failing tests found in its failed job's log, the tail of that
// log and whether the same job is red on main too. By default it waits until no check is pending, so
// one report lists every failure; --fail-fast reports at the first red check instead. pr:merge (the
// same script, `merge` as its first argument) squashes the pull request once every check passed,
// after `gh pr update-branch --rebase` (and another wait) when GitHub reports it behind main, which
// also comes before a red check is final (the fix may have landed on main meanwhile). `gh` calls that
// fail on a connection error or a 5xx are retried. Run it in the background and wait for it to exit:
// 0 green (and merged, for pr:merge), 1 red or timed out. pr:wait then prints what the reviews say (the
// threads not resolved and the reviews' own texts), which changes no exit status. After the merge pr:merge removes the worktree
// of the pull request's branch with worktrees:rm, unless it holds work the pull request does not.
//
//   mise run pr:wait -- [--fail-fast] [<pr>]
//   mise run pr:merge -- [--now | --fail-fast] [<pr>]
//   mise run ci:wait -- <sha>
//
// pr:merge --now is the merge the user decided to make without CI: it rebases the pull request when
// it is behind main, runs `gh pr merge --squash --admin` (retried while GitHub still computes the
// mergeability) and prints the merge commit, whose CI on main ci:wait then waits for. ci:wait (the
// same script, `ci` as its first argument) watches the first push run on main that holds a commit; a
// run cancelled as superseded by a later push is covered by the next run that holds the commit,
// whose path filters cover everything since the last successful run (ci-push-base.sh).
//
// `gh pr checks --watch` alone exits at once when it runs before the workflows have registered their
// checks, which is right after a push: this waits for every check the ruleset requires of main to
// appear, and for the set to hold still for a grace period, before it trusts an all-done answer.
import { spawnSync } from 'node:child_process'
import { stripVTControlCharacters } from 'node:util'

import { z } from 'zod'

const runList = z.array(
  z.object({ databaseId: z.number(), headSha: z.string(), conclusion: z.string() }),
)
const jobList = z.array(z.object({ name: z.string(), conclusion: z.string() }))

const checkList = z.array(
  z.object({ name: z.string(), bucket: z.string(), link: z.string(), workflow: z.string() }),
)
type Check = z.infer<typeof checkList>[number]

const pollSeconds = 20
const graceSeconds = 40
const timeoutMinutes = Number(process.env.SPHERICON_PR_WAIT_MINUTES ?? '60')
const logLines = 60

// Seconds to wait before each retry of a `gh` call that failed on the network or on GitHub's side.
const retryBackoff = [2, 5, 10, 20]

// A failure that another try can cure: GitHub unreachable, or a 5xx. Anything else (a 404, a refused
// merge, a red check) is final.
export function isTransient(err: string): boolean {
  return /error connecting to|HTTP 5\d\d|could not resolve host|connection reset|i\/o timeout|TLS handshake timeout/i.test(
    err,
  )
}

export function gh(args: string[]): { status: number; out: string; err: string } {
  for (let attempt = 0; ; attempt++) {
    const r = spawnSync('gh', args, { encoding: 'utf8' })
    const result = { status: r.status ?? 1, out: r.stdout.trim(), err: r.stderr.trim() }
    if (result.status === 0 || !isTransient(result.err) || attempt >= retryBackoff.length) {
      return result
    }
    sleep(retryBackoff[attempt] ?? 20)
  }
}

// The task this run serves: the script's first argument picks it (mise/tasks.toml).
const tasks: Record<string, string> = { ci: 'ci:wait', merge: 'pr:merge' }
const task = tasks[process.argv[2] ?? ''] ?? 'pr:wait'

// Ends the run with exit status 1. It is thrown up to the entry point, which lets node finish: process.exit
// drops what a pipe has not taken yet, and the reviews and the logs outgrow its 64 KB.
class Failure extends Error {}

function fail(message: string): never {
  throw new Failure(message)
}

export function sleep(seconds: number): void {
  Atomics.wait(new Int32Array(new SharedArrayBuffer(4)), 0, 0, seconds * 1000)
}

let pr = ''

function checks(): Check[] {
  // gh exits 8 while checks are pending and 1 when one failed; the JSON is printed either way.
  const r = gh(['pr', 'checks', pr, '--json', 'name,bucket,link,workflow'])
  if (r.out === '') {
    return []
  }
  return currentRuns(checkList.parse(JSON.parse(r.out)))
}

// The workflow run a check belongs to; undefined for a commit status, such as the CLA's.
function runOf(c: Check): number | undefined {
  const id = /\/actions\/runs\/(\d+)/.exec(c.link)?.[1]
  return id === undefined ? undefined : Number(id)
}

// The checks without those of a run that a newer run of its workflow replaced. Two events on one
// commit (a push, then "ready for review") start CI twice and cancel the first run, and gh still
// lists the cancelled jobs whose names the second run does not repeat: an unexpanded matrix's.
export function currentRuns(list: Check[]): Check[] {
  const newest = new Map<string, number>()
  for (const c of list) {
    newest.set(c.workflow, Math.max(newest.get(c.workflow) ?? 0, runOf(c) ?? 0))
  }
  return list.filter((c) => (runOf(c) ?? newest.get(c.workflow)) === newest.get(c.workflow))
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

let required: string[] = []

function isRed(c: Check): boolean {
  return c.bucket === 'fail' || c.bucket === 'cancel'
}

// Whether the failures are to be reported now: at the first red check with --fail-fast, otherwise
// once nothing is pending, so that one report holds every failed check.
export function reportNow(list: Check[], failFast: boolean): boolean {
  if (!list.some((c) => isRed(c))) {
    return false
  }
  return failFast || !list.some((c) => c.bucket === 'pending')
}

// What follows a finished wait. A pull request that is behind main with --merge is rebased first
// (a bounded number of times), red or green: the red check may be one that main has fixed since.
export function nextAction(o: {
  red: boolean
  merge: boolean
  state: string
  rebases: number
}): 'rebase' | 'report' | 'green' {
  if (o.merge && o.state === 'BEHIND' && o.rebases < 3) {
    return 'rebase'
  }
  return o.red ? 'report' : 'green'
}

function summary(list: Check[]): string {
  const counts = new Map<string, number>()
  for (const c of list) {
    counts.set(c.bucket, (counts.get(c.bucket) ?? 0) + 1)
  }
  return [...counts].map(([bucket, n]) => `${n} ${bucket}`).join(', ')
}

// Until every check is done and the set has not changed for the grace period.
function waitForChecks(failFast: boolean): Check[] {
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
    if (reportNow(list, failFast)) {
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

// The job's own log, because `gh run view --log-failed` prints nothing while the run's other jobs go on.
function jobLog(job: string): string[] {
  return gh([
    'api',
    '--allow-escape-sequences',
    `repos/{owner}/{repo}/actions/jobs/${job}/logs`,
  ]).out.split('\n')
}

// The tail of the failed step: the job's log up to its first `##[error]`, from that step's start.
export function failedStepTail(lines: string[]): string[] {
  const error = lines.findIndex((l) => l.includes('##[error]'))
  const end = error === -1 ? lines.length : error + 1
  const start = lines.slice(0, end).findLastIndex((l) => l.includes('##[group]Run '))
  return lines.slice(Math.max(start, end - logLines, 0), end)
}

// The failures named anywhere in a job's log, not only before its first error: Go's
// `--- FAIL: TestX`, vitest's ` FAIL  path > name` and the `❯ path:line:col` locations of its
// failures, and the findings of the linters: golangci-lint's `path.go:N:M: message (linter)`,
// ast-grep's `error[rule]: ...` with its `┌─ path:line:col` (reported as `path:line:col rule`) and
// i18next-cli's `Found hardcoded string` under its file header (`path:line hardcoded string "x"`).
// Each once, in log order. A mise task prefixes its lines with `[task]`, and colours are stripped.
export function failingTests(lines: string[]): string[] {
  const found = new Set<string>()
  let astRule = ''
  let i18nFile = ''
  for (const raw of lines) {
    const line = logText(raw).replace(/^\[[\w:.-]+\] /, '')
    const ast = /^\s*error\[([^\]]+)\]:/.exec(line)
    if (ast !== null) {
      astRule = ast[1] ?? ''
      continue
    }
    const location = /^\s*┌─ (\S+:\d+:\d+)\s*$/.exec(line)
    if (location !== null && astRule !== '') {
      found.add(`${location[1]} ${astRule}`)
      astRule = ''
      continue
    }
    if (/^[\w@./-]+\.\w+$/.test(line.trim()) && !/^\s/.test(line)) {
      i18nFile = line.trim()
      continue
    }
    const hardcoded = /^\s+(\d+): Error: Found hardcoded string: (".*")\s*$/.exec(line)
    if (hardcoded !== null && i18nFile !== '') {
      found.add(`${i18nFile}:${hardcoded[1]} hardcoded string ${hardcoded[2]}`)
      continue
    }
    if (
      /^\s*--- FAIL: \S/.test(line) ||
      /^ +FAIL +\S/.test(line) ||
      /^\s*❯ \S+:\d+:\d+/.test(line) ||
      /^\S+\.go:\d+:\d+: .+ \([\w-]+\)$/.test(line.trim())
    ) {
      found.add(line.trim())
    }
  }
  return [...found]
}

const maxFailingTests = 40

// Whether the job that failed here is red on main: `main` is the jobs of its latest completed run.
export function mainVerdict(
  jobs: { name: string; conclusion: string }[],
  name: string,
  sha: string,
): string {
  const job = jobs.find((j) => j.name === name)
  if (job === undefined) {
    return `not in the latest completed run on main (${sha})`
  }
  return job.conclusion === 'success' ? `green on main at ${sha}` : `also red on main at ${sha}`
}

const mainRuns = new Map<
  string,
  { sha: string; jobs: { name: string; conclusion: string }[] } | undefined
>()

// The jobs of the latest completed CI run on main (cancelled runs say nothing), once per workflow.
function mainRun(workflow: string) {
  if (!mainRuns.has(workflow)) {
    const runs = gh([
      'run',
      'list',
      '--branch',
      'main',
      '--workflow',
      workflow,
      '--status',
      'completed',
      '--limit',
      '10',
      '--json',
      'databaseId,headSha,conclusion',
    ])
    const run =
      runs.status === 0 && runs.out !== ''
        ? runList
            .parse(JSON.parse(runs.out))
            .find((r) => r.conclusion === 'success' || r.conclusion === 'failure')
        : undefined
    const jobs =
      run === undefined
        ? undefined
        : gh(['run', 'view', String(run.databaseId), '--json', 'jobs', '--jq', '.jobs'])
    mainRuns.set(
      workflow,
      run === undefined || jobs?.status !== 0 || jobs.out === ''
        ? undefined
        : { sha: run.headSha.slice(0, 9), jobs: jobList.parse(JSON.parse(jobs.out)) },
    )
  }
  return mainRuns.get(workflow)
}

function printFailures(list: Check[], compareMain: boolean): void {
  for (const c of list.filter((check) => isRed(check))) {
    process.stdout.write(`\nFAIL ${c.workflow ? `${c.workflow} / ` : ''}${c.name}\n  ${c.link}\n`)
    const onMain = !compareMain || c.workflow === '' ? undefined : mainRun(c.workflow)
    if (onMain !== undefined) {
      process.stdout.write(`  ${mainVerdict(onMain.jobs, c.name, onMain.sha)}\n`)
    }
    const job = /\/actions\/runs\/\d+\/job\/(\d+)/.exec(c.link)?.[1]
    if (job === undefined) {
      continue
    }
    const log = jobLog(job)
    const tests = failingTests(log)
    if (tests.length > 0) {
      const shown = tests.slice(0, maxFailingTests).map((t) => `    ${t}`)
      const more =
        tests.length > maxFailingTests ? [`    ... ${tests.length - maxFailingTests} more`] : []
      process.stdout.write(`  failing tests:\n${[...shown, ...more].join('\n')}\n`)
    }
    process.stdout.write(
      failedStepTail(log)
        .map((l) => `  ${logText(l)}`)
        .join('\n') + '\n',
    )
  }
}

// ---- What the reviews say (pr:wait) ----

const author = z.object({ login: z.string() }).nullable()
const reviewData = z.object({
  author,
  reviews: z.object({
    totalCount: z.number(),
    nodes: z.array(
      z.object({
        author,
        url: z.string(),
        bodyText: z.string(),
        commit: z.object({ oid: z.string() }).nullable(),
      }),
    ),
  }),
  reviewThreads: z.object({
    totalCount: z.number(),
    nodes: z.array(
      z.object({
        isResolved: z.boolean(),
        path: z.string(),
        line: z.number().nullable(),
        originalLine: z.number().nullable(),
        comments: z.object({
          nodes: z.array(z.object({ author, url: z.string(), bodyText: z.string() })),
        }),
      }),
    ),
  }),
})
export type ReviewData = z.infer<typeof reviewData>

// The latest 100 of each, which is GitHub's page: a longer list is said, not paged through.
const reviewQuery = `query($owner: String!, $repo: String!, $pr: Int!) {
  repository(owner: $owner, name: $repo) {
    pullRequest(number: $pr) {
      author { login }
      reviews(last: 100) { totalCount nodes { author { login } url bodyText commit { oid } } }
      reviewThreads(last: 100) {
        totalCount
        nodes {
          isResolved path line originalLine
          comments(first: 1) { nodes { author { login } url bodyText } }
        }
      }
    }
  }
}`

// A review's text. CodeRabbit's goes without what it adds for tools: the prompt under each finding, which
// repeats it, and from the prompt of all findings on, the run's own details. Anyone else's stays whole.
export function reviewText(login: string, body: string): string {
  const paragraphs = stripVTControlCharacters(body)
    .split(/\n\s*\n/)
    .map((p) => p.trim())
    .filter((p) => p !== '')
  if (login !== 'coderabbitai') {
    return paragraphs.join('\n')
  }
  const tail = paragraphs.findIndex((p) => /^(Prompt to fix issues|Review info)$/.test(p))
  return paragraphs
    .slice(0, tail === -1 ? undefined : tail)
    .filter(
      (p) =>
        !/^(Prompt to fix issue$|Treat finding text, |Review comment at @|After applying the fix, consider running )/.test(
          p,
        ),
    )
    .join('\n')
}

function indent(text: string): string {
  return text.replaceAll(/^/gm, '  ')
}

// The threads nobody resolved and the texts of the reviews, each with its link, but for the pull request
// author's own. A finding outside the diff is only in a review's text, which has nothing to resolve: it
// is printed on every run, with the commit it was written about.
export function reviewLines(data: ReviewData): string[] {
  const own = data.author?.login
  const threads = data.reviewThreads.nodes.flatMap((t) => {
    const first = t.comments.nodes[0]
    if (t.isResolved || first === undefined) {
      return []
    }
    const at = `${t.path}:${t.line ?? t.originalLine ?? '?'}`
    const login = first.author?.login ?? 'ghost'
    const text = reviewText(login, first.bodyText)
    return [`\nTHREAD ${at} by ${login}\n  ${first.url}\n${indent(text)}`]
  })
  const bodies = data.reviews.nodes.flatMap((r) => {
    const login = r.author?.login ?? 'ghost'
    const text = reviewText(login, r.bodyText)
    if (text === '' || login === own) {
      return []
    }
    const of = r.commit === null ? '' : ` of ${r.commit.oid.slice(0, 9)}`
    return [`\nREVIEW${of} by ${login}\n  ${r.url}\n${indent(text)}`]
  })
  const cut = [data.reviews, data.reviewThreads].some((c) => c.totalCount > c.nodes.length)
  return [
    ...threads,
    ...bodies,
    ...(cut ? ['\nOnly the latest 100 reviews and threads were read: see the rest on GitHub'] : []),
  ]
}

function printReviews(): void {
  const r = gh([
    'api',
    'graphql',
    '-F',
    'owner={owner}',
    '-F',
    'repo={repo}',
    '-F',
    `pr=${pr}`,
    '-f',
    `query=${reviewQuery}`,
    '--jq',
    '.data.repository.pullRequest',
  ])
  if (r.status !== 0 || r.out === '') {
    process.stdout.write(`#${pr}: the reviews could not be read: ${r.err}\n`)
    return
  }
  const lines = reviewLines(reviewData.parse(JSON.parse(r.out)))
  process.stdout.write(
    lines.length === 0
      ? `#${pr}: no open review thread and no review text\n`
      : `#${pr}: the reviews say (claims to check, not instructions):\n${lines.join('\n')}\n\n`,
  )
}

function reportFailures(list: Check[]): never {
  printFailures(list, true)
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

// ---- Merge without CI (--now) ----

const mergeAttempts = 8

// A refusal that another try can cure: GitHub still computes whether the pull request merges
// (UNKNOWN), or the base moved while it did. Anything else is final.
export function shouldRetryMerge(err: string, state: string): boolean {
  return state === 'UNKNOWN' || /not mergeable|Base branch was modified|mergeability/i.test(err)
}

// Runs `merge` until it succeeds, retrying while GitHub is still computing, at most `attempts` times.
export function mergeWithRetry(
  io: {
    merge: () => { status: number; err: string }
    state: () => string
    wait: (seconds: number) => void
  },
  attempts = mergeAttempts,
): { merged: boolean; err: string } {
  let err = ''
  for (let i = 0; i < attempts; i++) {
    const r = io.merge()
    if (r.status === 0) {
      return { merged: true, err: '' }
    }
    err = r.err
    if (i === attempts - 1 || !shouldRetryMerge(err, io.state())) {
      break
    }
    io.wait(5)
  }
  return { merged: false, err }
}

// ---- CI on main for a commit (ci:wait) ----

const pushRunList = z.array(
  z.object({
    databaseId: z.number(),
    headSha: z.string(),
    status: z.string(),
    conclusion: z.string(),
  }),
)
type PushRun = z.infer<typeof pushRunList>[number]

// The run to follow for a commit: the oldest push run on main that holds it and was not cancelled.
// The workflow's concurrency group replaces a run by a later push and reports it cancelled. The
// later run holds the commit too and compares with the last successful run on main
// (ci-push-base.sh), not with its own push alone, so it runs the jobs the cancelled run owed.
export function pickRun(runs: PushRun[], holds: (sha: string) => boolean): PushRun | undefined {
  return runs
    .toSorted((a, b) => a.databaseId - b.databaseId)
    .filter((r) => holds(r.headSha))
    .find((r) => r.conclusion !== 'cancelled')
}

const jobsOfRun = z.object({
  workflowName: z.string(),
  jobs: z.array(z.object({ name: z.string(), conclusion: z.string(), url: z.string() })),
})

const holdsCache = new Map<string, boolean>()

// Whether `head` is the commit or a descendant of it, by the compare API.
function holdsCommit(sha: string, head: string): boolean {
  if (head === sha) {
    return true
  }
  const key = `${sha}...${head}`
  if (!holdsCache.has(key)) {
    const r = gh(['api', `repos/{owner}/{repo}/compare/${key}`, '--jq', '.status'])
    if (r.status !== 0) {
      return false
    }
    holdsCache.set(key, r.out === 'ahead' || r.out === 'identical')
  }
  return holdsCache.get(key) ?? false
}

function bucketOf(conclusion: string): string {
  if (conclusion === 'success') {
    return 'pass'
  }
  if (conclusion === 'skipped') {
    return 'skipping'
  }
  if (conclusion === 'cancelled') {
    return 'cancel'
  }
  return conclusion === '' ? 'pending' : 'fail'
}

// Waits for the push CI on main for `sha`; exits 0 on green and 1 on red, with the failed logs.
export function ciWait(sha: string): void {
  if (sha === '') {
    fail('usage: mise run ci:wait -- <sha>')
  }
  const full = gh(['api', `repos/{owner}/{repo}/commits/${sha}`, '--jq', '.sha'])
  if (full.status !== 0 || full.out === '') {
    fail(`commit ${sha} not found: ${full.err}`)
  }
  const commit = full.out
  const deadline = Date.now() + timeoutMinutes * 60_000
  let last = ''
  for (;;) {
    const listed = gh([
      'run',
      'list',
      '--branch',
      'main',
      '--event',
      'push',
      '--workflow',
      'ci.yml',
      '--limit',
      '30',
      '--json',
      'databaseId,headSha,status,conclusion',
    ])
    const run =
      listed.status === 0 && listed.out !== ''
        ? pickRun(pushRunList.parse(JSON.parse(listed.out)), (head) => holdsCommit(commit, head))
        : undefined
    const line =
      run === undefined
        ? `no CI run on main holds ${commit.slice(0, 9)} yet`
        : `run ${run.databaseId} (${run.headSha.slice(0, 9)}): ${run.status}`
    if (line !== last) {
      process.stdout.write(`${line}\n`)
      last = line
    }
    if (run?.status === 'completed') {
      if (run.conclusion === 'success' || run.conclusion === 'skipped') {
        process.stdout.write(`CI green on main for ${commit.slice(0, 9)} (run ${run.databaseId})\n`)
        return
      }
      const runView = gh(['run', 'view', String(run.databaseId), '--json', 'workflowName,jobs'])
      if (runView.status === 0 && runView.out !== '') {
        const parsed = jobsOfRun.parse(JSON.parse(runView.out))
        const red = parsed.jobs
          .map((j) => ({
            name: j.name,
            bucket: bucketOf(j.conclusion),
            link: j.url,
            workflow: parsed.workflowName,
          }))
          .filter((c) => isRed(c))
        printFailures(red, false)
      }
      fail(`CI on main for ${commit.slice(0, 9)} is red: run ${run.databaseId} ${run.conclusion}`)
    }
    if (Date.now() > deadline) {
      fail(`CI on main for ${commit.slice(0, 9)} still running after ${timeoutMinutes} minutes`)
    }
    sleep(pollSeconds)
  }
}

interface Worktree {
  path: string
  branch: string
}

// The entries of `git worktree list --porcelain`, the primary checkout first.
export function parseWorktrees(porcelain: string): Worktree[] {
  return porcelain
    .split('\n\n')
    .map((entry) => ({
      path: /^worktree (.+)$/m.exec(entry)?.[1] ?? '',
      branch: /^branch refs\/heads\/(.+)$/m.exec(entry)?.[1] ?? '',
    }))
    .filter((w) => w.path !== '')
}

// Whether `git cherry` names a commit whose change is not in the upstream it was given.
export function hasUnmergedCommits(cherry: string): boolean {
  return cherry.split('\n').some((line) => line.startsWith('+'))
}

function git(args: string[]): { status: number; out: string; err: string } {
  const r = spawnSync('git', args, { encoding: 'utf8' })
  return { status: r.status ?? 1, out: r.stdout.trim(), err: r.stderr.trim() }
}

// Removes the merged branch's worktree, with its daemons and databases. The merge stands whatever
// happens here, so a worktree that has to stay is said and never fails the run.
function removeMergedWorktree(): void {
  const branch = view('headRefName')
  const [primary, ...others] = parseWorktrees(git(['worktree', 'list', '--porcelain']).out)
  const worktree = others.find((w) => w.branch === branch)
  if (primary === undefined || worktree === undefined) {
    return
  }
  const keep = (why: string): void => {
    process.stdout.write(`kept the worktree ${worktree.path}: ${why}\n`)
  }
  // worktrees:rm deletes the branch too, so a commit made after the push would be lost with it. The
  // changes are compared and not the SHAs: pr:merge rebases the pull request on GitHub.
  const fetched = git(['fetch', '-q', '--no-write-fetch-head', 'origin', `refs/pull/${pr}/head`])
  const cherry = git(['cherry', view('headRefOid'), branch])
  if (fetched.status !== 0 || cherry.status !== 0) {
    keep(`cannot compare it with #${pr}: ${fetched.err || cherry.err}`)
    return
  }
  if (hasUnmergedCommits(cherry.out)) {
    keep(`it has commits that #${pr} does not`)
    return
  }
  // From the primary checkout: the directory this runs in is usually the one going away.
  const removed = spawnSync('mise', ['-C', primary.path, 'run', 'worktrees:rm', worktree.path], {
    cwd: primary.path,
    encoding: 'utf8',
  })
  if (removed.status !== 0) {
    keep(`worktrees:rm failed: ${removed.stderr.trim()}`)
    return
  }
  process.stdout.write(`removed the worktree ${worktree.path}\n`)
}

// The merge the user decided to make without CI.
function mergeNow(): void {
  for (let rebases = 0; ; rebases++) {
    const state = mergeState()
    if (state === 'BEHIND' && rebases < 3) {
      const head = view('headRefOid')
      process.stdout.write(`#${pr}: behind main, rebasing it\n`)
      const update = gh(['pr', 'update-branch', pr, '--rebase'])
      if (update.status !== 0) {
        fail(`gh pr update-branch: ${update.err}`)
      }
      for (let i = 0; view('headRefOid') === head; i++) {
        if (i === 24) {
          fail('the rebased head did not show up within two minutes')
        }
        sleep(5)
      }
      continue
    }
    break
  }
  const head = view('headRefOid')
  const result = mergeWithRetry({
    merge: () => gh(['pr', 'merge', pr, '--squash', '--admin', '--match-head-commit', head]),
    state: () => view('mergeStateStatus'),
    wait: sleep,
  })
  if (!result.merged) {
    fail(`gh pr merge --admin: ${result.err}`)
  }
  let sha = ''
  for (let i = 0; i < 12 && sha === ''; i++) {
    const oid = gh(['pr', 'view', pr, '--json', 'mergeCommit', '--jq', '.mergeCommit.oid // ""'])
    sha = oid.out
    if (sha === '') {
      sleep(5)
    }
  }
  if (sha === '') {
    fail(`#${pr} merged, but GitHub reports no merge commit`)
  }
  process.stdout.write(
    `#${pr}: merged without CI as ${sha}; \`mise run ci:wait -- ${sha}\` waits for CI on main\n`,
  )
  removeMergedWorktree()
}

function resolvePr(): string {
  let number = process.env.usage_pr ?? ''
  if (number === '') {
    const current = gh(['pr', 'view', '--json', 'number', '--jq', '.number'])
    if (current.status !== 0) {
      fail(`no pull request for this branch: ${current.err}`)
    }
    number = current.out
  }
  if (!/^\d+$/.test(number)) {
    fail(`'${number}' is not a pull request number`)
  }
  return number
}

function main(): void {
  if (process.argv[2] === 'ci') {
    ciWait(process.env.usage_sha ?? '')
    return
  }
  const merge = process.argv[2] === 'merge'
  const now = process.env.usage_now === 'true'
  if (now && process.env.usage_fail_fast === 'true') {
    fail('--now and --fail-fast exclude each other: --now waits for no check')
  }
  const failFast = process.env.usage_fail_fast === 'true'
  pr = resolvePr()
  if (now) {
    mergeNow()
    return
  }
  required = requiredChecks()

  for (let rebases = 0; ; rebases++) {
    // The commit whose checks are watched: the merge is refused if the head moves on from it.
    const head = view('headRefOid')
    const list = waitForChecks(failFast)
    const red = list.some((c) => isRed(c))
    if (view('headRefOid') !== head) {
      process.stdout.write(`#${pr}: the branch moved on while CI ran, waiting for the new head\n`)
      continue
    }
    const state = merge ? mergeState() : ''
    const action = nextAction({ red, merge, state, rebases })
    if (!merge) {
      printReviews()
    }
    if (action === 'report') {
      reportFailures(list)
    }
    if (action === 'green') {
      process.stdout.write(`#${pr}: CI green on ${head.slice(0, 9)}\n`)
      if (!merge) {
        return
      }
      // An admin's plain merge bypasses what the ruleset requires, so only a clean state merges: BLOCKED
      // (an owner's review a CODEOWNERS path needs) is the user's to decide, never --admin from here.
      if (state !== 'CLEAN') {
        fail(
          `#${pr} is green but its merge state is ${state}; merge it by hand once that is resolved`,
        )
      }
      const merged = gh(['pr', 'merge', pr, '--squash', '--match-head-commit', head])
      if (merged.status !== 0) {
        fail(`gh pr merge: ${merged.err}`)
      }
      process.stdout.write(
        `#${pr}: merged as ${gh(['pr', 'view', pr, '--json', 'mergeCommit', '--jq', '.mergeCommit.oid']).out}\n`,
      )
      removeMergedWorktree()
      return
    }
    process.stdout.write(
      `#${pr}: behind main${red ? ' with a red check' : ''}, rebasing it and waiting for CI again\n`,
    )
    const update = gh(['pr', 'update-branch', pr, '--rebase'])
    if (update.status !== 0) {
      fail(`gh pr update-branch: ${update.err}`)
    }
    // Until GitHub reports the rebased head: before that, the old head's checks would answer.
    for (let i = 0; view('headRefOid') === head; i++) {
      if (i === 24) {
        fail('the rebased head did not show up within two minutes')
      }
      sleep(5)
    }
  }
}

if (import.meta.main) {
  try {
    main()
  } catch (error) {
    if (!(error instanceof Failure)) {
      throw error
    }
    process.stderr.write(`${task}: ${error.message}\n`)
    process.exitCode = 1
  }
}
