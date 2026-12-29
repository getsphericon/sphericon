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
      dns: t(($) => $.settings.webhooks.errorDns),
      connection_refused: t(($) => $.settings.webhooks.errorConnectionRefused),
      connection_reset: t(($) => $.settings.webhooks.errorConnectionReset),
      tls: t(($) => $.settings.webhooks.errorTls),
      protocol: t(($) => $.settings.webhooks.errorProtocol),
      network: t(($) => $.settings.webhooks.errorNetwork),
      expired: t(($) => $.settings.webhooks.errorExpired),
    })[kind]
}

// useDeliveryErrorCheck says what to check after a delivery of the kind failed. An answer with a
// status has none: the status says what the receiver refused.
export function useDeliveryErrorCheck() {
  const { t } = useTranslation()
  return (kind: WebhookErrorKind) =>
    ({
      timeout: t(($) => $.settings.webhooks.checkTimeout),
      blocked_address: t(($) => $.settings.webhooks.checkBlockedAddress),
      http_status: null,
      dns: t(($) => $.settings.webhooks.checkDns),
      connection_refused: t(($) => $.settings.webhooks.checkConnectionRefused),
      connection_reset: t(($) => $.settings.webhooks.checkConnectionReset),
      tls: t(($) => $.settings.webhooks.checkTls),
      protocol: t(($) => $.settings.webhooks.checkProtocol),
      network: t(($) => $.settings.webhooks.checkNetwork),
      expired: t(($) => $.settings.webhooks.checkExpired),
    })[kind]
}
