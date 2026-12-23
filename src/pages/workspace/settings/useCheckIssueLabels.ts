import { useTranslation } from 'react-i18next'

import type { ConnectionCheckIssue } from '../../../generated/site-orval/models.ts'

export function useCheckIssueLabels(): Record<ConnectionCheckIssue, string> {
  const { t } = useTranslation()
  return {
    invalidCredentials: t(($) => $.settings.connectionCheck.invalidCredentials),
    permissionDenied: t(($) => $.settings.connectionCheck.permissionDenied),
    setupRequired: t(($) => $.settings.connectionCheck.setupRequired),
    temporarilyUnavailable: t(($) => $.settings.connections.checkError),
    unsupported: t(($) => $.settings.connectionCheck.unsupported),
  }
}
