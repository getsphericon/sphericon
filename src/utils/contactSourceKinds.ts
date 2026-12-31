import type { TFunction } from 'i18next'

import type { ContactSourceKind, PresenceOperator } from '../generated/site-orval/models.ts'

// How the frontend names each kind of Source (GLOSSARY: Source): on a Contact's profile and in a
// Condition. A kind added to the contract fails to compile until it is named here.
export function contactSourceKindLabels(t: TFunction): Record<ContactSourceKind, string> {
  return {
    paid_search: t(($) => $.contacts.sources.kinds.paid_search),
    paid_social: t(($) => $.contacts.sources.kinds.paid_social),
    paid_other: t(($) => $.contacts.sources.kinds.otherAd),
    organic_search: t(($) => $.contacts.sources.kinds.organic_search),
    organic_social: t(($) => $.contacts.sources.kinds.organic_social),
    email: t(($) => $.contacts.sources.kinds.email),
    message: t(($) => $.contacts.sources.kinds.message),
    ai_assistant: t(($) => $.contacts.sources.kinds.ai_assistant),
    referral: t(($) => $.contacts.sources.kinds.referral),
    direct: t(($) => $.contacts.sources.kinds.direct),
  }
}

// A presence test of a Source's kind, in a Condition: an unknown Source is one the Contact's history
// says nothing of, which is not a direct one.
export function sourceKnownLabels(t: TFunction): Record<PresenceOperator, string> {
  return {
    set: t(($) => $.conditions.sourceKnownOperators.set),
    notSet: t(($) => $.conditions.sourceKnownOperators.notSet),
  }
}
