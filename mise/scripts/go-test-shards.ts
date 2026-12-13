// Diagnostic: prints the Go packages of one shard, one per line.
// Usage: node mise/scripts/go-test-shards.ts <mode> <shard> <of>
//   mode oddeven: the packages alternate between the shards by their place in `go list` (today's split).
//   mode lpt: longest processing time first. Each package goes to the shard with the least time so far,
//   by the times in mise/ci-go-test-times.json; a package without a time weighs 1 s. The shard's packages
//   are printed slowest first, so go test starts the long ones early.
import { execFileSync } from 'node:child_process'
import { readFileSync } from 'node:fs'

const [mode, shardArg, ofArg] = process.argv.slice(2)
const shard = Number(shardArg)
const of = Number(ofArg)
const modulePath = 'github.com/getsphericon/sphericon'
const packages = execFileSync('go', ['list', './...'], { encoding: 'utf8' }).trim().split('\n')

let picked: string[]
if (mode === 'oddeven') {
  picked = packages.filter((_, i) => i % of === shard - 1)
} else if (mode === 'lpt') {
  const times: Record<string, number> = JSON.parse(
    readFileSync('mise/ci-go-test-times.json', 'utf8'),
  )
  const weight = (pkg: string) => times[pkg.replace(modulePath, '.')] ?? 1
  const shards = Array.from({ length: of }, () => ({ total: 0, packages: [] as string[] }))
  for (const pkg of packages.toSorted((a, b) => weight(b) - weight(a))) {
    let lightest = shards[0]
    for (const s of shards) {
      if (s.total < lightest.total) {
        lightest = s
      }
    }
    lightest.total += weight(pkg)
    lightest.packages.push(pkg)
  }
  process.stderr.write(`shard totals: ${shards.map((s) => Math.round(s.total)).join(', ')} s\n`)
  picked = shards[shard - 1].packages
} else {
  throw new Error(`unknown mode ${mode}`)
}
process.stdout.write(`${picked.join('\n')}\n`)
