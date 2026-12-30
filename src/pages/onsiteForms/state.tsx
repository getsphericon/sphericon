import { useTranslation } from 'react-i18next'

import { AnchorLink } from '../../components/RouterLink.tsx'
import { StatusIndicator } from '../../components/StatusIndicator.tsx'
import type {
  SiteOnsiteFormFormat,
  SiteOnsiteFormPriority,
  SiteOnsiteFormPurpose,
  SiteOnsiteFormStatus,
} from '../../generated/site-orval/models.ts'
import { Route as formsRoute } from '../../routes/workspaces/$workspaceId/onsite-forms.tsx'

// The breadcrumb of a form's pages back to the list.
export function FormsTrail({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  return (
    <AnchorLink to={formsRoute.to} params={{ workspaceId }}>
      {t(($) => $.nav.onsite)}
    </AnchorLink>
  )
}

export function FormFormat({ format }: { format: SiteOnsiteFormFormat }) {
  const { t } = useTranslation()
  const labels = {
    popup: t(($) => $.onsiteForms.formatPopup),
    'slide-in': t(($) => $.onsiteForms.formatSlideIn),
    bar: t(($) => $.onsiteForms.formatBar),
    embedded: t(($) => $.onsiteForms.formatEmbedded),
  }
  return labels[format]
}

export function FormPurpose({ purpose }: { purpose: SiteOnsiteFormPurpose }) {
  const { t } = useTranslation()
  const labels = {
    capture: t(($) => $.onsiteForms.kindForm),
    notice: t(($) => $.onsiteForms.kindBanner),
  }
  return labels[purpose]
}

export function FormPriority({ priority }: { priority: SiteOnsiteFormPriority }) {
  const { t } = useTranslation()
  const labels = {
    high: t(($) => $.onsiteForms.display.high),
    normal: t(($) => $.onsiteForms.display.normal),
    low: t(($) => $.onsiteForms.display.low),
  }
  return labels[priority]
}

const STATUS_TYPES = {
  archived: 'stopped',
  draft: 'notStarted',
  active: 'success',
  inactive: 'stopped',
} as const

// The one status of a form (docs/standards/ui.md, "Status and its details"): Draft until it is first
// published, then Active or Inactive. Unpublished changes above the live version are not a status of
// their own: they open as its details.
export function FormStatus({ form }: { form: SiteOnsiteFormStatus }) {
  const { t } = useTranslation()
  const labels = {
    archived: t(($) => $.archive.archived),
    draft: t(($) => $.onsiteForms.draft),
    active: t(($) => $.onsiteForms.active),
    inactive: t(($) => $.onsiteForms.inactive),
  }
  const published = form.liveVersion === null ? 'draft' : form.activityState
  const status = form.archivedAt ? 'archived' : published
  const pending = form.liveVersion !== null && form.draftVersion !== null
  return (
    <StatusIndicator
      type={STATUS_TYPES[status]}
      details={pending ? [t(($) => $.onsiteForms.pendingDetails)] : []}
    >
      {labels[status]}
    </StatusIndicator>
  )
}
