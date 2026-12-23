import { Alert, Group, Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type {
  ConnectionCheck,
  ConnectionCheckIssue,
  ConnectionCheckState,
  ConnectionHookState,
  ProviderCapability,
  SiteDataSourceDefinition,
} from '../../../generated/site-orval/models.ts'
import { useFormat } from '../../../hooks/useFormat.ts'
import { numberFormat } from '../../../utils/intlFormats.ts'
import { ACCOUNT_BALANCE_READ_PERMISSION } from '../../../utils/providerIds.ts'
import { SettingItem } from './Setting.tsx'

function useCheckWords(report: ConnectionCheck) {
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
  // Capabilities an account check reports have labels.
  const capabilities: Record<ProviderCapability, string | null> = {
    smsSend: t(($) => $.settings.providerCatalog.smsSend),
    telegramBot: t(($) => $.settings.integrations.providers.telegram),
    emailSend: t(($) => $.settings.providerCatalog.emailSend),
    deliveryCallbacks: t(($) => $.settings.providerCatalog.deliveryCallbacks),
    hookSetup: null,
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
  const permission = (name: string) =>
    name === ACCOUNT_BALANCE_READ_PERMISSION
      ? t(($) => $.settings.connectionCheck.balancePermission)
      : name
  return { t, state, issues, capabilities, hooks, balance, permission }
}

export function ConnectionCheckReport({
  report,
  source,
}: {
  report: ConnectionCheck
  source?: SiteDataSourceDefinition | undefined
}) {
  const { t, state, issues, capabilities, hooks, balance, permission } = useCheckWords(report)
  return (
    <Stack gap="sm" aria-live="polite">
      <Group justify="space-between">
        <Text>{t(($) => $.settings.connectionCheck.access)}</Text>
        <Text variant="strong">{state(report.access)}</Text>
      </Group>
      {report.issue && <Alert color="yellow">{issues[report.issue]}</Alert>}
      {report.permissions.map((entry) => (
        <Group key={entry.permission} justify="space-between">
          <Text>{permission(entry.permission)}</Text>
          <Text variant="strong">{state(entry.availability)}</Text>
        </Group>
      ))}
      {balance && (
        <Group justify="space-between">
          <Text>{t(($) => $.settings.connectionCheck.balance)}</Text>
          <Text variant="strong">{balance}</Text>
        </Group>
      )}
      {source?.importStreams.map((stream) => {
        const access = report.importStreams?.find(({ id }) => id === stream.id)
        return (
          access && (
            <Finding
              key={stream.id}
              label={stream.displayName}
              value={state(access.availability)}
              problem={access.issue ? issues[access.issue] : undefined}
            />
          )
        )
      })}
      {source?.subscriptionTopics.map((topic) => {
        const access = report.subscriptionTopics?.find(({ id }) => id === topic.id)
        return (
          access && (
            <Finding
              key={topic.id}
              label={topic.displayName}
              value={state(access.availability)}
              problem={access.issue ? issues[access.issue] : undefined}
            />
          )
        )
      })}
      {report.features.map(
        (feature) =>
          capabilities[feature.capability] && (
            <Stack key={feature.capability} gap={4}>
              <Group justify="space-between">
                <Text>{capabilities[feature.capability]}</Text>
                <Text variant="strong">{state(feature.availability)}</Text>
              </Group>
              {feature.hookState && <Text size="sm">{hooks[feature.hookState]}</Text>}
              {feature.issue && <Text size="sm">{issues[feature.issue]}</Text>}
            </Stack>
          ),
      )}
    </Stack>
  )
}

// What the check found, as the rows of a section's DataList (docs/standards/ui.md, "Settings"): each
// finding is a term with its state, and a problem is a line under that state.
export function ConnectionCheckFindings({ report }: { report: ConnectionCheck }) {
  const { t, state, issues, capabilities, hooks, balance, permission } = useCheckWords(report)
  return (
    <>
      <Finding
        label={t(($) => $.settings.connectionCheck.access)}
        value={state(report.access)}
        problem={report.issue ? issues[report.issue] : undefined}
      />
      {report.permissions.map((entry) => (
        <Finding
          key={entry.permission}
          label={permission(entry.permission)}
          value={state(entry.availability)}
        />
      ))}
      {balance && <Finding label={t(($) => $.settings.connectionCheck.balance)} value={balance} />}
      {report.features.map((feature) => {
        const label = capabilities[feature.capability]
        return label ? (
          <Finding
            key={feature.capability}
            label={label}
            value={state(feature.availability)}
            problem={
              feature.issue ? issues[feature.issue] : feature.hookState && hooks[feature.hookState]
            }
          />
        ) : null
      })}
    </>
  )
}

function Finding({
  label,
  value,
  problem,
}: {
  label: string
  value: string
  problem?: string | undefined
}) {
  return (
    <SettingItem label={label}>
      <Text size="sm">{value}</Text>
      {problem && (
        <Text size="sm" c="dimmed">
          {problem}
        </Text>
      )}
    </SettingItem>
  )
}
