// Refresh mise/ci-go-test-times.json, the times go-test-shard.ts splits the CI Go suite by: each
// package's test time from the `ok` lines of the test jobs of the last successful CI runs, the
// newest that ran it (a cached result says nothing of its time). The package all shards share takes
// the sum of its parts, from a run that ran all parts. A package no run ran keeps its time; one `go list` no longer lists is dropped.
//
//   mise run ci:go-test-times -- [<runs>]   (default 10)
import { execFileSync, spawnSync } from 'node:child_process'
import { readFileSync, writeFileSync } from 'node:fs'

import { z } from 'zod'

import { split } from './go-test-parts.ts'

const file = 'mise/ci-go-test-times.json'
const runs = Number(process.argv[2] ?? '10')

function gh(args: string[]): string {
  const r = spawnSync('gh', args, { encoding: 'utf8', maxBuffer: 256 * 1024 * 1024 })
  if (r.status !== 0) {
    process.stderr.write(`error: gh ${args.join(' ')}: ${r.stderr}`)
    process.exit(1)
  }
  return r.stdout
}

const runList = z.object({ workflow_runs: z.array(z.object({ id: z.number() })) })
const jobList = z.object({
  jobs: z.array(z.object({ id: z.number(), name: z.string(), conclusion: z.string().nullable() })),
})

const old = z.record(z.string(), z.number()).parse(JSON.parse(readFileSync(file, 'utf8')))
const packages = execFileSync('go', ['list', './...'], { encoding: 'utf8' }).trim().split('\n')
const fresh = new Map<string, number>()
// `ok  \t<package>\t12.345s`, after mise's task prefix; a cached result reads `(cached)`, no time.
const okLine = /\bok\s+(\S+)\s+(?:(\d+(?:\.\d+)?)s\b|\(cached\))/

const { workflow_runs } = runList.parse(
  JSON.parse(
    gh([
      'api',
      `repos/{owner}/{repo}/actions/workflows/ci.yml/runs?status=success&per_page=${runs}`,
    ]),
  ),
)
for (const run of workflow_runs) {
  const { jobs } = jobList.parse(
    JSON.parse(gh(['api', `repos/{owner}/{repo}/actions/runs/${run.id}/jobs?per_page=100`])),
  )
  const parts: number[] = []
  for (const job of jobs) {
    if (!job.name.startsWith('test (') || job.conclusion !== 'success') {
      continue
    }
    const log = gh([
      'api',
      '--allow-escape-sequences',
      `repos/{owner}/{repo}/actions/jobs/${job.id}/logs`,
    ])
    const results = log.split('\n').flatMap((line) => {
      const m = okLine.exec(line)
      return m?.[1] ? [{ pkg: m[1], time: m[2] === undefined ? undefined : Number(m[2]) }] : []
    })
    // Only the job's first line of the split package is its part: the proof of an installed Provider
    // runs one test of that package again, after the suite.
    const part = results.find((r) => r.pkg === split.pkg)
    if (part?.time !== undefined) {
      parts.push(part.time)
    }
    for (const { pkg, time } of results) {
      if (pkg !== split.pkg && time !== undefined && !fresh.has(pkg)) {
        fresh.set(pkg, time)
      }
    }
  }
  if (parts.length === split.parts.length && !fresh.has(split.pkg)) {
    fresh.set(
      split.pkg,
      parts.reduce((sum, t) => sum + t, 0),
    )
  }
}

const times: Record<string, number> = {}
for (const pkg of packages.toSorted()) {
  const t = fresh.get(pkg) ?? old[pkg]
  if (t !== undefined) {
    times[pkg] = Math.round(t * 10) / 10
  }
}
writeFileSync(file, `${JSON.stringify(times, null, 2)}\n`)
process.stdout.write(
  `${file}: ${fresh.size} packages timed by the last ${workflow_runs.length} runs, ${Object.keys(times).length} kept\n`,
)
