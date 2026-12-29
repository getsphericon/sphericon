import { useTranslation } from 'react-i18next'

import type { SyncRunErrorCode } from '../../../../generated/site-orval/models.ts'

/** Why a load of a Warehouse feed failed and what mends it, in the words of the customer's database. */
export function useWarehouseFeedErrors(): Record<SyncRunErrorCode, string> {
  const { t } = useTranslation()
  return {
    authorization_rejected: t(($) => $.settings.warehouseFeed.errors.authorizationRejected),
    permission_denied: t(($) => $.settings.warehouseFeed.errors.permissionDenied),
    setup_required: t(($) => $.settings.warehouseFeed.errors.setupRequired),
    settings_rejected: t(($) => $.settings.warehouseFeed.errors.settingsRejected),
    records_rejected: t(($) => $.settings.warehouseFeed.errors.recordsRejected),
    stream_unsupported: t(($) => $.settings.warehouseFeed.errors.unsupported),
    service_unavailable: t(($) => $.settings.warehouseFeed.errors.unavailable),
    request_refused: t(($) => $.settings.warehouseFeed.errors.requestRefused),
  }
}
