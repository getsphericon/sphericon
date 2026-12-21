import type { TFunction } from 'i18next'

import type { SitePublicationDecision } from '../generated/site-orval/models.ts'

export function offersPublication(decision: SitePublicationDecision): boolean {
  return decision === 'publish' || decision === 'resume'
}

export function publicationLabel(t: TFunction, decision: SitePublicationDecision): string {
  return decision === 'resume' ? t(($) => $.draft.resume) : t(($) => $.draft.publish)
}

export function publicationUnavailable(t: TFunction, decision: SitePublicationDecision) {
  if (decision === 'archived') {
    return t(($) => $.draft.archived)
  }
  if (decision === 'discarded') {
    return t(($) => $.draft.discarded)
  }
  return decision === 'nothingToPublish' ? t(($) => $.draft.nothingToPublish) : undefined
}
