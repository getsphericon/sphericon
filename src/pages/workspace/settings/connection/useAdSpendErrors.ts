import { useTranslation } from 'react-i18next'

import type { SyncRunErrorCode } from '../../../../generated/site-orval/models.ts'

/**
 * Why a read of ad spend failed, and what mends it. `permission` is the right the account needs, as the platform's
 * own console names it, undefined when the catalog no longer lists the platform.
 */
export function useAdSpendErrors(
  permission: string | undefined,
): Record<SyncRunErrorCode, { reason: string; action?: string }> {
  const { t } = useTranslation()
  const refused = {
    reason: t(($) => $.settings.adSpendReading.errors.requestRefused),
    action: t(($) => $.settings.adSpendReading.errorActions.tryAgain),
  }
  return {
    authorization_rejected: {
      reason: t(($) => $.settings.adSpendReading.errors.authorizationRejected),
      action: t(($) => $.settings.adSpendReading.errorActions.authorizationRejected),
    },
    permission_denied: {
      reason: t(($) => $.settings.adSpendReading.errors.permissionDenied),
      ...(permission && {
        action: t(($) => $.settings.adSpendReading.needsRight, { permission }),
      }),
    },
    setup_required: {
      reason: t(($) => $.settings.adSpendReading.errors.setupRequired),
      action: t(($) => $.settings.adSpendReading.errorActions.testConnection),
    },
    settings_rejected: {
      reason: t(($) => $.settings.adSpendReading.errors.settingsRejected),
      action: t(($) => $.settings.adSpendReading.errorActions.testConnection),
    },
    service_unavailable: {
      reason: t(($) => $.settings.adSpendReading.errors.unavailable),
    },
    records_rejected: {
      reason: t(($) => $.settings.adSpendReading.errors.recordsRejected),
      action: t(($) => $.settings.adSpendReading.errorActions.tryAgain),
    },
    stream_unsupported: { reason: t(($) => $.settings.adSpendReading.errors.unsupported) },
    // No table is written to an ad platform, so this one is never given.
    foreign_tables: refused,
    request_refused: refused,
  }
}
