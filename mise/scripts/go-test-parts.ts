// The site tests run serially within a process. Give each CI runner a separate process.
// The bounds even out the parts' time, not their number of tests: to move them, sum the times of
// `go test -json` by prefix. Keep the prefixes disjoint. The last shard skips their union so new
// names are covered.
const first = '^TestSiteC'
const second = '^Test(A|Site[AB])'
const third = '^Test(Site[D-Z]|[O-R])'

export const split = {
  pkg: 'github.com/getsphericon/sphericon/internal/api/site',
  parts: [
    { flag: 'run', pattern: first },
    { flag: 'run', pattern: second },
    { flag: 'run', pattern: third },
    { flag: 'skip', pattern: `${first}|${second}|${third}` },
  ],
} as const
