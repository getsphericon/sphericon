// The search term a list's own search input sent to the route, while its navigation is on its way:
// `term` is undefined when the input was emptied. Null when the input sent nothing.
export type SentSearch = { term: string | undefined } | null

// What a list's search input shows once the route's term changed. A change that lands with the
// term the input sent is the input's own navigation: the input keeps what is typed meanwhile.
// Any other change (Back, a link, a Clear filter) comes from outside the input: it shows the
// route's term, so text pending in it is dropped and never applied, unless the input already
// shows that term (typing trims it before it is sent).
export function draftAfterNavigation(
  draft: string,
  term: string | undefined,
  sent: SentSearch,
): string {
  const own = sent !== null && sent.term === term
  const shown = term !== undefined && draft.trim() === term
  return own || shown ? draft : (term ?? '')
}
