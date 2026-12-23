import { useTranslation } from 'react-i18next'

import type { WebhookErrorKind } from '../../generated/site-orval/models.ts'

// useDeliveryErrorText says why a delivery failed, from its kind and the status the receiver
// answered.
export function useDeliveryErrorText() {
  const { t } = useTranslation()
  return (kind: WebhookErrorKind, status: number | undefined) =>
    ({
      timeout: t(($) => $.settings.webhooks.errorTimeout),
      blocked_address: t(($) => $.settings.webhooks.errorBlockedAddress),
      http_status: t(($) => $.settings.webhooks.errorHttpStatus, { status: status ?? 0 }),
      network: t(($) => $.settings.webhooks.errorNetwork),
    })[kind]
}
