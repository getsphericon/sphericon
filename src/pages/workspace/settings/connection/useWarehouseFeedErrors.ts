import { useTranslation } from 'react-i18next'

import type { SyncRunErrorCode } from '../../../../generated/site-orval/models.ts'

/** Why a load of a Warehouse feed failed, in the words of the customer's database, and what mends it. */
export function useWarehouseFeedErrors(): Record<
  SyncRunErrorCode,
  { reason: string; action?: string }
> {
  const { t } = useTranslation()
  return {
    authorization_rejected: {
      reason: t(($) => $.settings.warehouseFeed.errors.authorizationRejected),
      action: t(($) => $.settings.warehouseFeed.errorActions.authorizationRejected),
    },
    permission_denied: {
      reason: t(($) => $.settings.warehouseFeed.errors.permissionDenied),
      action: t(($) => $.settings.warehouseFeed.errorActions.permissionDenied),
    },
    setup_required: {
      reason: t(($) => $.settings.warehouseFeed.errors.setupRequired),
      action: t(($) => $.settings.warehouseFeed.errorActions.setupRequired),
    },
    settings_rejected: {
      reason: t(($) => $.settings.warehouseFeed.errors.settingsRejected),
      action: t(($) => $.settings.warehouseFeed.errorActions.settingsRejected),
    },
    records_rejected: {
      reason: t(($) => $.settings.warehouseFeed.errors.recordsRejected),
      action: t(($) => $.settings.warehouseFeed.errorActions.recordsRejected),
    },
    service_unavailable: {
      reason: t(($) => $.settings.warehouseFeed.errors.unavailable),
      action: t(($) => $.settings.warehouseFeed.errorActions.unavailable),
    },
    stream_unsupported: { reason: t(($) => $.settings.warehouseFeed.errors.unsupported) },
    request_refused: { reason: t(($) => $.settings.warehouseFeed.errors.requestRefused) },
  }
}
