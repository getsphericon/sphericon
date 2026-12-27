// How often a page that shows a Result being counted over the past reads it again.
const COUNTING_REFETCH_MS = 3000

// The refetchInterval of a query whose answer holds these Results' figures: none once every one of
// them is whole.
export function whileCounting(results: readonly { counting: number | null }[] | undefined) {
  return results?.some((result) => result.counting !== null) === true ? COUNTING_REFETCH_MS : false
}
