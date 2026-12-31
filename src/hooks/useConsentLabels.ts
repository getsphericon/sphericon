import { useTranslation } from 'react-i18next'

import type {
  ConfirmationProvenance,
  EmailVerifiedVia,
  EngagementTrackingProvenance,
  OptOutVia,
} from '../generated/site-orval/models.ts'

// The names of a consent fact's ways, one per value of the contract: a value it gains fails the type
// until it is named here. The Contact's page, its Consent history and a Contact's standing refusals
// read them alike.

// useOptOutVias names how a person stopped, on every Channel.
export function useOptOutVias(): Record<OptOutVia, string> {
  const { t } = useTranslation()
  return {
    link: t(($) => $.consentLabels.vias.link),
    one_click: t(($) => $.consentLabels.vias.one_click),
    manual: t(($) => $.consentLabels.vias.manual),
    api: t(($) => $.consentLabels.vias.api),
    imported: t(($) => $.consentLabels.vias.imported),
    merge: t(($) => $.contactMerge.provenance),
    address_change: t(($) => $.consentLabels.vias.address_change),
    keyword: t(($) => $.consentLabels.vias.keyword),
    button: t(($) => $.consentLabels.vias.button),
    block: t(($) => $.consentLabels.vias.block),
    refused_send: t(($) => $.consentLabels.vias.refused_send),
    action: t(($) => $.consentLabels.vias.action),
  }
}

// useConfirmationProvenances names how a Confirmation was given.
export function useConfirmationProvenances(): Record<ConfirmationProvenance, string> {
  const { t } = useTranslation()
  return {
    double_opt_in: t(($) => $.consentLabels.provenances.double_opt_in),
    keyword: t(($) => $.consentLabels.provenances.keyword),
    imported: t(($) => $.consentLabels.provenances.imported),
    grandfathered: t(($) => $.consentLabels.provenances.grandfathered),
    carried: t(($) => $.consentLabels.provenances.carried),
  }
}

// useEmailVerifiedVias names how an email address was verified, which is no consent (ADR 0428).
export function useEmailVerifiedVias(): Record<EmailVerifiedVia, string> {
  const { t } = useTranslation()
  return {
    person: t(($) => $.consentLabels.emailVerifiedVias.person),
    server: t(($) => $.consentLabels.emailVerifiedVias.server),
    import: t(($) => $.consentLabels.emailVerifiedVias.import),
    connection: t(($) => $.consentLabels.emailVerifiedVias.connection),
  }
}

// useTrackingProvenances names who recorded an Engagement tracking decision, and where.
export function useTrackingProvenances(): Record<EngagementTrackingProvenance, string> {
  const { t } = useTranslation()
  return {
    page: t(($) => $.consentLabels.trackingProvenances.page),
    manual: t(($) => $.consentLabels.trackingProvenances.manual),
    imported: t(($) => $.consentLabels.trackingProvenances.imported),
    merge: t(($) => $.contactMerge.provenance),
    onsite_form: t(($) => $.consentLabels.trackingProvenances.onsite_form),
  }
}
