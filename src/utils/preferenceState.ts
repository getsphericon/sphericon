import type { SitePreferenceSource } from '../generated/site-orval/models.ts'

// What the Preference page says about a source. The full opt-out covers every other source, which the
// answer tells by the everything source's own state; `covered` in it is a Topic's Automation.
export function preferenceState(
  { source, state, covered }: Pick<SitePreferenceSource, 'source' | 'state' | 'covered'>,
  fullOptOutStands: boolean,
) {
  // A source the person left keeps saying so: it stays left after a return from the full opt-out.
  if (fullOptOutStands && source.kind !== 'everything' && (covered || state === 'receiving')) {
    return 'coveredByMarketing'
  }
  return covered ? 'covered' : state
}
