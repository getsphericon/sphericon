import { Anchor } from '@mantine/core'
import { useNavigate } from '@tanstack/react-router'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { useNotify } from '../../hooks/useNotify.ts'
import { Route as settingsRoute } from '../../routes/workspaces/$workspaceId/settings/_general/index.tsx'
import { Route as domainsRoute } from '../../routes/workspaces/$workspaceId/settings/domains.tsx'
import {
  getApiErrorMessage,
  isConsentStatementRequiredError,
  isPostalAddressRequiredError,
  isUnverifiedFromError,
} from '../../utils/apiErrors.ts'

// usePublishRefusal is the handleError of every Publish of an Automation: a Publish refused for the
// missing postal address (ADR 0156), for the missing Consent statement (ADR 0268) or for a From on no verified Sending domain (ADR 0233) shows the
// API's message with a link to the setting that fixes it, and any other refusal is left to the
// default toast. The toast is rendered outside the router, so the link runs the page's navigate
// rather than being a router link.
export function usePublishRefusal(workspaceId: string) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const notify = useNotify()

  const refuse = (error: unknown, link: string, open: () => void) => {
    const message: ReactNode = (
      <>
        {getApiErrorMessage(
          error,
          t(($) => $.notifications.errorMessage),
        )}{' '}
        <Anchor component="button" fz="inherit" onClick={open}>
          {link}
        </Anchor>
      </>
    )
    notify({ outcome: 'error', title: t(($) => $.alerts.automationStatusErrorTitle), message })
    return true
  }

  return (error: unknown): boolean => {
    // The postal address and the Consent statement are both set on the general settings page.
    if (isPostalAddressRequiredError(error) || isConsentStatementRequiredError(error)) {
      return refuse(
        error,
        isPostalAddressRequiredError(error)
          ? t(($) => $.postalAddressNotice.link)
          : t(($) => $.consentStatementNotice.link),
        () => void navigate({ to: settingsRoute.to, params: { workspaceId } }),
      )
    }
    if (isUnverifiedFromError(error)) {
      return refuse(
        error,
        t(($) => $.attention.actions.domains),
        () => void navigate({ to: domainsRoute.to, params: { workspaceId } }),
      )
    }
    return false
  }
}
