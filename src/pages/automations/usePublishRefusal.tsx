import type { LinkOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { useLinkedRefusal } from '../../hooks/useLinkedRefusal.tsx'
import { Route as settingsRoute } from '../../routes/workspaces/$workspaceId/settings/_general/index.tsx'
import { Route as domainsRoute } from '../../routes/workspaces/$workspaceId/settings/domains.tsx'
import { Route as privacyRoute } from '../../routes/workspaces/$workspaceId/settings/privacy.tsx'
import {
  isConsentStatementRequiredError,
  isPostalAddressRequiredError,
  isUnverifiedFromError,
} from '../../utils/apiErrors.ts'

// usePublishRefusal is the handleError of every Publish of an Automation: a Publish refused for the
// missing postal address (ADR 0156), for the missing Consent statement (ADR 0268) or for a From on no verified Sending domain (ADR 0233) shows the
// API's message with a link to the setting that fixes it, and any other refusal is left to the
// default toast.
export function usePublishRefusal(workspaceId: string) {
  const { t } = useTranslation()
  const linked = useLinkedRefusal()

  const refuse = (error: unknown, link: string, to: LinkOptions) => {
    linked(error, { title: t(($) => $.alerts.automationStatusErrorTitle), link, to })
    return true
  }

  return (error: unknown): boolean => {
    if (isPostalAddressRequiredError(error)) {
      return refuse(
        error,
        t(($) => $.postalAddressNotice.link),
        { to: settingsRoute.to, params: { workspaceId } },
      )
    }
    if (isConsentStatementRequiredError(error)) {
      return refuse(
        error,
        t(($) => $.consentStatementNotice.link),
        { to: privacyRoute.to, params: { workspaceId } },
      )
    }
    if (isUnverifiedFromError(error)) {
      return refuse(
        error,
        t(($) => $.attention.actions.domains),
        { to: domainsRoute.to, params: { workspaceId } },
      )
    }
    return false
  }
}
