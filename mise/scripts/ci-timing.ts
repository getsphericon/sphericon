// Where CI's time goes: the median and the maximum of each job of the CI workflow over its last
// successful pull request runs, and the three longest steps of each job, as a Markdown table. The
// nightly workflow writes it to its job summary, so a job or a step that grows shows there.
//
//   mise run ci:timing -- [<runs>]   (default 20)
import { spawnSync } from 'node:child_process'

import { z } from 'zod'

const runs = Number(process.argv[2] ?? '20')

function api(path: string): unknown {
  const r = spawnSync('gh', ['api', path], { encoding: 'utf8', maxBuffer: 64 * 1024 * 1024 })
  if (r.status !== 0) {
    process.stderr.write(`error: gh api ${path}: ${r.stderr}`)
    process.exit(1)
  }
  return JSON.parse(r.stdout)
}

const timed = z.object({
  name: z.string(),
  conclusion: z.string().nullable(),
  started_at: z.string().nullable(),
  completed_at: z.string().nullable(),
})
const runList = z.object({
  workflow_runs: z.array(
    z.object({ id: z.number(), created_at: z.string(), updated_at: z.string() }),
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

const { workflow_runs } = runList.parse(
  api(
    `repos/{owner}/{repo}/actions/workflows/ci.yml/runs?event=pull_request&status=success&per_page=${runs}`,
  ),
)

const walls: number[] = []
const jobTimes = new Map<string, number[]>()
const stepTimes = new Map<string, Map<string, number[]>>()
for (const run of workflow_runs) {
  walls.push((Date.parse(run.updated_at) - Date.parse(run.created_at)) / 1000)
  const { jobs } = jobList.parse(
    api(`repos/{owner}/{repo}/actions/runs/${run.id}/jobs?per_page=100`),
  )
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
process.stdout.write(`${lines.join('\n')}\n`)
