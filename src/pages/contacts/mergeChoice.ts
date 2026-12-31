import type { ContactImportKey, SiteContactMergeChoice } from '../../generated/site-orval/models.ts'

type Selected = Record<ContactImportKey, string>

// Selections name Contacts, whereas the wire choice is relative to the survivor.
export function mergeChoice(
  [first, second]: [string, string],
  survivor: string,
  selected: Selected,
): SiteContactMergeChoice {
  const otherId = survivor === first ? second : first
  return {
    otherId,
    takeEmail: selected.email === otherId,
    takePhone: selected.phone === otherId,
    takeSubjectId: selected.subjectId === otherId,
  }
}
