import { Alert, Group, Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type {
  ConnectionCheck,
  ConnectionCheckIssue,
  ConnectionCheckState,
  ConnectionHookState,
  ProviderCapability,
} from '../../../generated/site/types.gen.ts'
import { useFormat } from '../../../hooks/useFormat.ts'
import { numberFormat } from '../../../utils/intlFormats.ts'
import { ACCOUNT_BALANCE_READ_PERMISSION } from '../../../utils/providerIds.ts'

export function ConnectionCheckReport({
  report,
  separateWebhook = false,
}: {
  report: ConnectionCheck
  separateWebhook?: boolean
}) {
  const { t } = useTranslation()
  const { locale } = useFormat()
  const states: Record<ConnectionCheckState, string> = {
    available: t(($) => $.settings.connectionCheck.available),
    unavailable: t(($) => $.settings.connectionCheck.unavailable),
    unknown: t(($) => $.settings.connectionCheck.unknown),
  }
  const state = (value: ConnectionCheckState) => states[value]
  const issues: Record<ConnectionCheckIssue, string> = {
    invalidCredentials: t(($) => $.settings.connectionCheck.invalidCredentials),
    permissionDenied: t(($) => $.settings.connectionCheck.permissionDenied),
    setupRequired: t(($) => $.settings.connectionCheck.setupRequired),
    temporarilyUnavailable: t(($) => $.settings.connections.checkError),
    unsupported: t(($) => $.settings.connectionCheck.unsupported),
  }
  // Each capability's label; null for an Event source, which is no feature an account check reports.
  const capabilities: Record<ProviderCapability, string | null> = {
    eventSource: null,
    commerceSync: t(($) => $.settings.connectionOAuth.commerceSync),
    businessEvents: t(($) => $.settings.connectionOAuth.businessEvents),
    smsSend: t(($) => $.settings.providerCatalog.smsSend),
    telegramBot: t(($) => $.settings.integrations.providers.telegram),
    emailSend: t(($) => $.settings.providerCatalog.emailSend),
    deliveryCallbacks: t(($) => $.settings.providerCatalog.deliveryCallbacks),
    smsCallbackSetup: null,
  }
  const hooks: Record<ConnectionHookState, string> = {
    configured: t(($) => $.settings.connectionCheck.hookConfigured),
    setupRequired: t(($) => $.settings.connectionCheck.hookSetupRequired),
    verified: t(($) => $.settings.connectionCheck.hookVerified),
  }
  const balance =
    report.accountBalance &&
    numberFormat(locale, { style: 'currency', currency: report.accountBalance.currency }).format(
      report.accountBalance.amount,
    )

  return (
    <Stack gap="sm" aria-live="polite">
      <Group justify="space-between">
        <Text>{t(($) => $.settings.connectionCheck.access)}</Text>
        <Text fw={500}>{state(report.access)}</Text>
      </Group>
      {report.issue && <Alert color="yellow">{issues[report.issue]}</Alert>}
      {report.permissions.map((permission) => (
        <Group key={permission.permission} justify="space-between">
          <Text>
            {permission.permission === ACCOUNT_BALANCE_READ_PERMISSION
              ? t(($) => $.settings.connectionCheck.balancePermission)
              : permission.permission}
          </Text>
          <Text fw={500}>{state(permission.availability)}</Text>
        </Group>
      ))}
      {balance && (
        <Group justify="space-between">
          <Text>{t(($) => $.settings.connectionCheck.balance)}</Text>
          <Text fw={500}>{balance}</Text>
        </Group>
      )}
      {report.features.map(
        (feature) =>
          capabilities[feature.capability] && (
            <Stack key={feature.capability} gap={4}>
              <Group justify="space-between">
                <Text>{capabilities[feature.capability]}</Text>
                <Text fw={500}>{state(feature.availability)}</Text>
              </Group>
              {feature.hookState && !(separateWebhook && feature.capability === 'telegramBot') && (
                <Text size="sm">{hooks[feature.hookState]}</Text>
              )}
              {feature.issue && <Text size="sm">{issues[feature.issue]}</Text>}
            </Stack>
          ),
      )}
    </Stack>
  )
}
