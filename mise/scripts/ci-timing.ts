// Where CI's time goes: the median and the maximum of each job of the CI workflow over its last
// successful pull request runs, and the three longest steps of each job, as a Markdown table; then
// the job minutes of the last 24 hours by kind of run (pull requests, pushes to main, the release
// pull request) and by outcome, so a kind of run that repeats work shows. The nightly workflow
// writes it to its job summary, so a job or a step that grows shows there.
//
//   mise run ci:timing -- [<runs>]   (default 20)
import { execFile } from 'node:child_process'

import { limitAsync } from 'es-toolkit'
import { z } from 'zod'

const runs = Number(process.argv[2] ?? '20')

async function gh(args: string[]): Promise<unknown> {
  return new Promise((resolve, reject) => {
    execFile('gh', args, { maxBuffer: 64 * 1024 * 1024 }, (error, stdout) => {
      if (error) {
        reject(new Error(`gh ${args.join(' ')} failed`, { cause: error }))
        return
      }
      resolve(JSON.parse(stdout))
    })
  })
}

// The report asks for the jobs of every run of a day, hundreds of requests: one at a time they
// outlast the nightly job's timeout, and all at once they meet GitHub's secondary rate limit.
const api = limitAsync(async (path: string) => gh(['api', path]), 10)

const timed = z.object({
  name: z.string(),
  conclusion: z.string().nullable(),
  started_at: z.string().nullable(),
  completed_at: z.string().nullable(),
})
const runList = z.object({
  workflow_runs: z.array(
    z.object({
      id: z.number(),
      created_at: z.string(),
      updated_at: z.string(),
      event: z.string(),
      head_branch: z.string().nullable(),
      conclusion: z.string().nullable(),
    }),
  ),
})
const jobList = z.object({ jobs: z.array(timed.extend({ steps: z.array(timed).default([]) })) })

function seconds(t: z.infer<typeof timed>): number | undefined {
  if (t.conclusion !== 'success' || !t.started_at || !t.completed_at) {
    return undefined
  }
  return (Date.parse(t.completed_at) - Date.parse(t.started_at)) / 1000
}

function median(xs: number[]): number {
  const s = xs.toSorted((a, b) => a - b)
  const m = Math.floor(s.length / 2)
  const hi = s[m] ?? 0
  return s.length % 2 ? hi : ((s[m - 1] ?? hi) + hi) / 2
}

async function jobsOf(run: { id: number }) {
  return jobList.parse(await api(`repos/{owner}/{repo}/actions/runs/${run.id}/jobs?per_page=100`))
    .jobs
}

const { workflow_runs } = runList.parse(
  await api(
    `repos/{owner}/{repo}/actions/workflows/ci.yml/runs?event=pull_request&status=success&per_page=${runs}`,
  ),
)

const walls: number[] = []
const jobTimes = new Map<string, number[]>()
const stepTimes = new Map<string, Map<string, number[]>>()
for (const run of workflow_runs) {
  walls.push((Date.parse(run.updated_at) - Date.parse(run.created_at)) / 1000)
}
for (const jobs of await Promise.all(workflow_runs.map(async (run) => jobsOf(run)))) {
  for (const job of jobs) {
    const s = seconds(job)
    if (s === undefined) {
      continue
    }
    jobTimes.set(job.name, [...(jobTimes.get(job.name) ?? []), s])
    const steps = stepTimes.get(job.name) ?? new Map<string, number[]>()
    for (const step of job.steps) {
      const t = seconds(step)
      if (t !== undefined) {
        steps.set(step.name, [...(steps.get(step.name) ?? []), t])
      }
    }
    stepTimes.set(job.name, steps)
  }
}

const fmt = (s: number) => `${Math.round(s)} s`
const lines = [
  `### CI time over the last ${workflow_runs.length} successful pull request runs`,
  '',
  `Run, from its creation to its last update: median ${fmt(median(walls))}, max ${fmt(Math.max(...walls))}.`,
  '',
  '| Job | Runs | Median | Max | Longest steps (median) |',
  '| --- | ---: | ---: | ---: | --- |',
]
for (const [name, times] of [...jobTimes].toSorted((a, b) => median(b[1]) - median(a[1]))) {
  const steps = [...(stepTimes.get(name) ?? [])]
    .map(([step, ts]) => [step, median(ts)] as const)
    .toSorted((a, b) => b[1] - a[1])
    .slice(0, 3)
    .map(([step, t]) => `${step} ${fmt(t)}`)
    .join('; ')
  lines.push(
    `| ${name} | ${times.length} | ${fmt(median(times))} | ${fmt(Math.max(...times))} | ${steps} |`,
  )
}

// Every run of the last 24 hours, whatever its outcome: a cancelled or failed run spent its minutes
// too. A job's minutes run from its start to its end; a skipped job has neither.
const since = new Date(Date.now() - 24 * 3600 * 1000).toISOString()
// --slurp answers with an array of the pages.
const recent = z
  .array(runList)
  .parse(
    await gh([
      'api',
      '--paginate',
      '--slurp',
      `repos/{owner}/{repo}/actions/workflows/ci.yml/runs?created=>=${since}&per_page=100`,
    ]),
  )
  .flatMap((page) => page.workflow_runs)
function kindOf(run: (typeof recent)[number]): string {
  if (run.head_branch === 'release-please--branches--main') {
    return 'release pull request'
  }
  return run.event === 'push' ? 'push to main' : 'pull request'
}
const outcomes = ['success', 'failure', 'cancelled'] as const
const byKind = new Map<string, { runs: number; total: number; minutes: Record<string, number> }>()
let total = 0
const recentJobs = await Promise.all(recent.map(async (run) => ({ run, jobs: await jobsOf(run) })))
for (const { run, jobs } of recentJobs) {
  const kind = byKind.get(kindOf(run)) ?? { runs: 0, total: 0, minutes: {} }
  kind.runs++
  let spent = 0
  for (const job of jobs) {
    if (job.started_at && job.completed_at) {
      spent += (Date.parse(job.completed_at) - Date.parse(job.started_at)) / 60000
    }
  }
  const outcome = run.conclusion ?? 'running'
  kind.minutes[outcome] = (kind.minutes[outcome] ?? 0) + spent
  kind.total += spent
  total += spent
  byKind.set(kindOf(run), kind)
}
lines.push(
  '',
  `### CI job minutes over the last 24 hours: ${Math.round(total)}`,
  '',
  '| Kind of run | Runs | Job minutes | Passed | Failed | Cancelled |',
  '| --- | ---: | ---: | ---: | ---: | ---: |',
)
for (const [kind, k] of [...byKind].toSorted((a, b) => a[0].localeCompare(b[0]))) {
  const cells = outcomes.map((o) => Math.round(k.minutes[o] ?? 0)).join(' | ')
  lines.push(`| ${kind} | ${k.runs} | ${Math.round(k.total)} | ${cells} |`)
}
process.stdout.write(`${lines.join('\n')}\n`)
