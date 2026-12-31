// The site tests run serially within a process. Give each CI runner a separate process.
// Keep the two prefixes disjoint. The last shard skips their union so new names are covered.
const first = '^Test[A-I]'
const second = '^TestSite[A-S]'

export const split = {
  pkg: 'github.com/getsphericon/sphericon/internal/api/site',
  parts: [
    { flag: 'run', pattern: first },
    { flag: 'run', pattern: second },
    { flag: 'skip', pattern: `${first}|${second}` },
  ],
} as const
