import { Alert, Group, Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { SettingItem } from '../../../components/Setting.tsx'
import type {
  ConnectionCheck,
  ConnectionSenderCheck,
  ConnectionCheckState,
  ConnectionHookState,
  ProviderCapability,
  SiteDataSourceDefinition,
} from '../../../generated/site-orval/models.ts'
import { useFormat } from '../../../hooks/useFormat.ts'
import { numberFormat } from '../../../utils/intlFormats.ts'
import { ACCOUNT_BALANCE_READ_PERMISSION } from '../../../utils/providerIds.ts'
import { useCheckIssueLabels } from './useCheckIssueLabels.ts'

function useCheckWords(report: ConnectionCheck) {
  const { t } = useTranslation()
  const { locale } = useFormat()
  const states: Record<ConnectionCheckState, string> = {
    available: t(($) => $.settings.connectionCheck.available),
    unavailable: t(($) => $.settings.connectionCheck.unavailable),
    unknown: t(($) => $.settings.connectionCheck.unknown),
  }
  const issues = useCheckIssueLabels()
  // Capabilities an account check reports have labels.
  const capabilities: Record<ProviderCapability, string | null> = {
    smsSend: t(($) => $.settings.providerCatalog.smsSend),
    telegramBot: t(($) => $.settings.integrations.providers.telegram),
    emailSend: t(($) => $.settings.providerCatalog.emailSend),
    whatsappSend: t(($) => $.settings.providerCatalog.whatsappSend),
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
  // The limits the check read for one sender, as one line.
  const senderLimits = ({ perSecond, perDay }: ConnectionSenderCheck) =>
    [
      perSecond === null
        ? undefined
        : t(($) => $.settings.integrations.throughput.perSecond, { count: perSecond }),
      perDay === null
        ? undefined
        : t(($) => $.settings.connectionCheck.recipientsPerDay, { count: perDay }),
    ]
      .filter((part) => part !== undefined)
      .join(', ')
  return { t, states, issues, capabilities, hooks, balance, permission, senderLimits }
}

export function ConnectionCheckReport({
  report,
  source,
}: {
  report: ConnectionCheck
  source?: SiteDataSourceDefinition | undefined
}) {
  const { t, states, issues, capabilities, hooks, balance, permission, senderLimits } =
    useCheckWords(report)
  // A finding for each of the Data source's streams or topics the check reports on.
  const sourceFindings = (
    definitions: { id: string; displayName: string }[] | undefined,
    found: ConnectionCheck['importStreams'],
  ) =>
    definitions?.map(({ id, displayName }) => {
      const access = found?.find((entry) => entry.id === id)
      return (
        access && (
          <Finding
            key={id}
            label={displayName}
            value={states[access.availability]}
            problem={access.issue ? issues[access.issue] : undefined}
          />
        )
      )
    })
  return (
    <Stack gap="sm" aria-live="polite">
      <Group justify="space-between">
        <Text>{t(($) => $.settings.connectionCheck.access)}</Text>
        <Text variant="strong">{states[report.access]}</Text>
      </Group>
      {report.issue && (
        <Alert color="yellow">
          {report.issue === 'setupRequired'
            ? t(($) => $.settings.connectionCheck.accountSetupRequired)
            : issues[report.issue]}
        </Alert>
      )}
      {report.permissions.map((entry) => (
        <Group key={entry.permission} justify="space-between">
          <Text>{permission(entry.permission)}</Text>
          <Text variant="strong">{states[entry.availability]}</Text>
        </Group>
      ))}
      {balance && (
        <Group justify="space-between">
          <Text>{t(($) => $.settings.connectionCheck.balance)}</Text>
          <Text variant="strong">{balance}</Text>
        </Group>
      )}
      {report.senders?.map((sender) => (
        <Stack key={sender.integrationId} gap={4}>
          <Group justify="space-between">
            <Text>{sender.name}</Text>
            <Text variant="strong">{states[sender.availability]}</Text>
          </Group>
          {sender.issue && <Text size="sm">{issues[sender.issue]}</Text>}
          <Text size="sm">{senderLimits(sender)}</Text>
        </Stack>
      ))}
      {sourceFindings(source?.importStreams, report.importStreams)}
      {sourceFindings(source?.subscriptionTopics, report.subscriptionTopics)}
      {report.features.map(
        (feature) =>
          capabilities[feature.capability] && (
            <Stack key={feature.capability} gap={4}>
              <Group justify="space-between">
                <Text>{capabilities[feature.capability]}</Text>
                <Text variant="strong">{states[feature.availability]}</Text>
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
  const { t, states, issues, capabilities, hooks, balance, permission, senderLimits } =
    useCheckWords(report)
  return (
    <>
      <Finding
        label={t(($) => $.settings.connectionCheck.access)}
        value={states[report.access]}
        problem={report.issue ? issues[report.issue] : undefined}
      />
      {report.permissions.map((entry) => (
        <Finding
          key={entry.permission}
          label={permission(entry.permission)}
          value={states[entry.availability]}
        />
      ))}
      {balance && <Finding label={t(($) => $.settings.connectionCheck.balance)} value={balance} />}
      {report.senders?.map((sender) => (
        <Finding
          key={sender.integrationId}
          label={sender.name}
          value={states[sender.availability]}
          problem={sender.issue ? issues[sender.issue] : senderLimits(sender)}
        />
      ))}
      {report.features.map((feature) => {
        const label = capabilities[feature.capability]
        return label ? (
          <Finding
            key={feature.capability}
            label={label}
            value={states[feature.availability]}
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
