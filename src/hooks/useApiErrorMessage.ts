import { useTranslation } from 'react-i18next'

import {
  getApiErrorMessage,
  getRateLimitWait,
  getSiteError,
  getSoleOwnedOrganizations,
  getSoleOwnedWorkspaces,
  getUsedBy,
  isRateLimitedError,
} from '../utils/apiErrors.ts'

// The message to show for a failed API call: the users a refused removal names (ADR 0049); the
// Organizations and Workspaces a refused User deletion names (ADR 0050, ADR 0411); the
// localized "too many requests" text for a 429 (ADR 0025), with how long to wait when the
// throttle says so; the general refusal, any field reasons, then the fallback.
export function useApiErrorMessage() {
  const { t } = useTranslation()
  return (error: unknown, fallback: string) => {
    const usedBy = getUsedBy(error)
    if (usedBy) {
      const users = usedBy.map((user) => {
        if (user.kind === 'enrollment') {
          return t(($) => $.notifications.usedByEnrollments, {
            count: user.count ?? 1,
            name: user.name,
          })
        }
        const kind = user.kind
        return `${t(($) => $.usedByKind[kind])} "${user.name}"`
      })
      return t(($) => $.notifications.inUse, { users })
    }
    const soleOrganizations = getSoleOwnedOrganizations(error)
    const soleOwned = getSoleOwnedWorkspaces(error)
    if (soleOrganizations || soleOwned) {
      const sentences = [
        soleOrganizations &&
          t(($) => $.notifications.soleOrganizationOwner, {
            organizations: soleOrganizations.map((organization) => organization.name),
          }),
        soleOwned &&
          t(($) => $.notifications.soleOwner, {
            workspaces: soleOwned.map((workspace) => workspace.name),
          }),
      ]
      return sentences.filter(Boolean).join(' ')
    }
    const wait = getRateLimitWait(error)
    if (wait) {
      return wait.unit === 'minutes'
        ? t(($) => $.notifications.rateLimitedMinutes, { count: wait.count })
        : t(($) => $.notifications.rateLimitedSeconds, { count: wait.count })
    }
    const siteFields = Object.values(getSiteError(error)?.fields ?? {}).join(' ')
    return isRateLimitedError(error)
      ? t(($) => $.notifications.rateLimited)
      : getApiErrorMessage(error, siteFields || fallback)
  }
}
