export type FormPreview = { token: string } | { liveID: string }

const draftSuffix = /(?:^|&)sph_form_preview=([^&]*)$/

export function forcedLiveFormID(): string | null {
  return new URLSearchParams(location.search).get('sph_form')
}

export function takeFormPreview(): FormPreview | undefined {
  const fragment = location.hash.slice(1)
  const draft = draftSuffix.exec(fragment)
  if (draft) {
    // A fragment does not travel in HTTP requests or referrers. Remove the token before any
    // content, analytics or navigation starts, and keep the customer's own fragment intact.
    const original = fragment.slice(0, draft.index)
    history.replaceState(
      history.state,
      '',
      location.pathname + location.search + (original ? '#' + original : ''),
    )
    return { token: draft[1] ?? '' }
  }
  const liveID = forcedLiveFormID()
  return liveID ? { liveID } : undefined
}
