// The share of a count over its base on a Broadcast's report: none over a base of zero, never a
// rate over nothing.
export function shareOf(count: number, base: number): number | null {
  return base === 0 ? null : count / base
}
