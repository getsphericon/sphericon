// The Go packages of one CI test shard, one per line, slowest first so go test starts the long ones
// early. The split is longest processing time first: each package, slowest first, goes to the shard
// with the least time so far, by the times of mise/ci-go-test-times.json (`mise run ci:go-test-times`
// refreshes them); a package without a time weighs a second. Every shard computes the same split
// from the same tree, so each package lands in exactly one.
//
//   node mise/scripts/go-test-shard.ts <shard> <shards>

// Node's own modules only: the test job installs no node_modules.
import { execFileSync } from 'node:child_process'
import { readFileSync } from 'node:fs'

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

const bins = Array.from({ length: shards }, () => ({ total: 0, packages: [] as string[] }))
// Ties keep `go list`'s order, so the split depends on nothing but the tree and the times.
for (const pkg of packages.toSorted((a, b) => weight(b) - weight(a))) {
  let lightest = bins[0]
  for (const bin of bins) {
    if (lightest === undefined || bin.total < lightest.total) {
      lightest = bin
    }
  }
  if (lightest === undefined) {
    throw new Error('no shard')
  }
  lightest.total += weight(pkg)
  lightest.packages.push(pkg)
}

process.stderr.write(`shard totals: ${bins.map((b) => `${Math.round(b.total)} s`).join(', ')}\n`)
process.stdout.write(`${bins[shard - 1]?.packages.join('\n') ?? ''}\n`)
