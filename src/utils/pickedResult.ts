// pickedResult is the Result a report that shows one answers for: the one the URL names while the
// list holds it, else the preferred one, else the first of the list. Undefined while the list is
// empty.
export function pickedResult<R extends { id: string }>(
  results: readonly R[],
  chosen: string | undefined,
  preferred?: string,
): R | undefined {
  const byId = (id: string | undefined) => results.find((result) => result.id === id)
  return byId(chosen) ?? byId(preferred) ?? results[0]
}
