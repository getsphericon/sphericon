// The package too long for one CI test shard: its tests run one after another and take longer than
// everything else of a shard, so two shards run a part of it each. One part is the tests whose name
// matches the pattern (go test -run), the other every other test (-skip), so a new test is in
// exactly one of them. The pattern halves the package's time, not its tests: move the letter when
// the two shards' `ok` lines for it drift apart.
export const split = {
  pkg: 'github.com/getsphericon/sphericon/internal/api/site',
  pattern: '^Test[A-R]',
}
