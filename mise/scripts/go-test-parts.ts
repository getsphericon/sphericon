// The site tests run serially within a process. Give each CI runner a separate process.
// The bounds even out the parts' time, not their number of tests: to move them, sum the times of
// `go test -json` by prefix. Keep the two prefixes disjoint. The last shard skips their union so new
// names are covered.
const first = '^TestSite[A-C]'
const second = '^Test(Site[D-Z]|[O-R])'

export const split = {
  pkg: 'github.com/getsphericon/sphericon/internal/api/site',
  parts: [
    { flag: 'run', pattern: first },
    { flag: 'run', pattern: second },
    { flag: 'skip', pattern: `${first}|${second}` },
  ],
} as const
