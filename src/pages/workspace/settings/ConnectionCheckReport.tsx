import { DataList, Stack, Text } from '@mantine/core'
import type { ReactNode } from 'react'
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

  const issue = (value: ConnectionCheckIssue | undefined) =>
    value && (
      <Text size="sm" c="dimmed">
        {issues[value]}
      </Text>
    )

  return (
    <DataList aria-live="polite">
      <ReportRow
        label={t(($) => $.settings.connectionCheck.access)}
        value={state(report.access)}
        below={issue(report.issue)}
      />
      {report.permissions.map((permission) => (
        <ReportRow
          key={permission.permission}
          label={
            permission.permission === ACCOUNT_BALANCE_READ_PERMISSION
              ? t(($) => $.settings.connectionCheck.balancePermission)
              : permission.permission
          }
          value={state(permission.availability)}
        />
      ))}
      {balance && (
        <ReportRow label={t(($) => $.settings.connectionCheck.balance)} value={balance} />
      )}
      {report.features.map((feature) => {
        const label = capabilities[feature.capability]
        if (!label) {
          return null
        }
        const hook =
          feature.hookState && !(separateWebhook && feature.capability === 'telegramBot') ? (
            <Text size="sm" c="dimmed">
              {hooks[feature.hookState]}
            </Text>
          ) : null
        return (
          <ReportRow
            key={feature.capability}
            label={label}
            value={state(feature.availability)}
            below={
              <>
                {hook}
                {issue(feature.issue)}
              </>
            }
          />
        )
      })}
    </DataList>
  )
}

// ReportRow is one checked thing of the report, as a row of the settings' DataList; what the check
// found wrong with it is a line under its value, not an alert.
function ReportRow({ label, value, below }: { label: string; value: string; below?: ReactNode }) {
  return (
    <DataList.Item>
      <DataList.ItemLabel>{label}</DataList.ItemLabel>
      <DataList.ItemValue>
        <Stack gap={2}>
          <Text size="sm">{value}</Text>
          {below}
        </Stack>
      </DataList.ItemValue>
    </DataList.Item>
  )
}
