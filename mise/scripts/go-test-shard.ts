// Runs one CI test shard of the Go suite (`mise run test:shard`). The split is longest processing time
// first: each package, slowest first, goes to the shard with the least time so far, by the times of
// mise/ci-go-test-times.json (`mise run ci:go-test-times` refreshes them); a package without a time
// weighs a second. Every shard computes the same split from the same tree, so each package lands in
// exactly one, and the two parts of the package that two shards share (go-test-parts.ts) in two.
//
// A part needs a go test of its own, as -run and -skip hold for every package of the command. It is
// not picked with -exec or the environment: go test keeps no result of a run with -exec, and would
// answer one part with the other's cached result if only the environment told them apart. The two
// commands run side by side once what both compile is built, or each would compile it.
//
//   node mise/scripts/go-test-shard.ts <shard> <shards>

// Node's own modules only: the test job installs no node_modules.
import { execFileSync, spawn } from 'node:child_process'
import { readFileSync } from 'node:fs'

import { split } from './go-test-parts.ts'

const shard = Number(process.argv[2])
const shards = Number(process.argv[3])
if (
  !Number.isInteger(shards) ||
  shards < 1 ||
  !Number.isInteger(shard) ||
  shard < 1 ||
  shard > shards
) {
  process.stderr.write('usage: go-test-shard.ts <shard> <shards>\n')
  process.exit(2)
}

const times: unknown = JSON.parse(readFileSync('mise/ci-go-test-times.json', 'utf8'))
if (typeof times !== 'object' || times === null) {
  throw new Error('mise/ci-go-test-times.json: not an object')
}
const timeOf = new Map<string, number>()
for (const [pkg, t] of Object.entries(times)) {
  if (typeof t !== 'number') {
    throw new Error(`mise/ci-go-test-times.json: ${pkg} has no number`)
  }
  timeOf.set(pkg, t)
}
const packages = execFileSync('go', ['list', './...'], { encoding: 'utf8' }).trim().split('\n')
const weight = (pkg: string): number => timeOf.get(pkg) ?? 1

// What a shard is dealt: a package, or a part of the split one with the flag that picks its tests.
interface Unit {
  pkg: string
  weight: number
  flag?: 'run' | 'skip'
}
const units = packages.flatMap((pkg): Unit[] =>
  pkg === split.pkg && shards > 1
    ? [
        { pkg, weight: weight(pkg) / 2, flag: 'run' },
        { pkg, weight: weight(pkg) / 2, flag: 'skip' },
      ]
    : [{ pkg, weight: weight(pkg) }],
)

const bins = Array.from({ length: shards }, () => ({ total: 0, units: [] as Unit[] }))
// Ties keep `go list`'s order, so the split depends on nothing but the tree and the times.
for (const unit of units.toSorted((a, b) => b.weight - a.weight)) {
  let lightest: (typeof bins)[number] | undefined
  for (const bin of bins) {
    // go test runs a package once, so the two parts never meet in a shard.
    if (bin.units.some((u) => u.pkg === unit.pkg)) {
      continue
    }
    if (lightest === undefined || bin.total < lightest.total) {
      lightest = bin
    }
  }
  if (lightest === undefined) {
    throw new Error('no shard')
  }
  lightest.total += unit.weight
  lightest.units.push(unit)
}

process.stderr.write(`shard totals: ${bins.map((b) => `${Math.round(b.total)} s`).join(', ')}\n`)
const own = bins[shard - 1]?.units ?? []

/** Runs go with the shard's output as its own; the exit status. */
async function go(args: string[]): Promise<number> {
  return new Promise((resolve, reject) => {
    const child = spawn('go', args, { stdio: 'inherit' })
    child.on('error', reject)
    child.on('exit', (code) => {
      resolve(code ?? 1)
    })
  })
}

// go test's vet is off: lint-go runs govet with every analyzer over the same files, tests included.
const test = ['test', '-vet=off']
// Slowest first, so go test starts the long ones early.
const commands = [[...test, ...own.filter((u) => u.flag === undefined).map((u) => u.pkg)]]
const part = own.find((u) => u.flag !== undefined)
if (part?.flag !== undefined) {
  commands.unshift([...test, `-${part.flag}=${split.pattern}`, part.pkg])
  // The harness holds the whole program: what is left after it is each package's own tests. A build
  // that fails is reported by the tests that need it.
  await go(['build', './internal/testhelper', part.pkg])
}
const statuses = await Promise.all(commands.map(async (args) => go(args)))
process.exitCode = statuses.every((status) => status === 0) ? 0 : 1
