import { Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { SettingItem } from '../../../../components/Setting.tsx'
import { propertyTitle } from '../../../../forms/schemaForm.ts'
import type {
  ConnectionCheck,
  ConnectionCheckState,
  ConnectionFeatureCheck,
  ConnectionHookState,
  ConnectionSenderCheck,
  ProviderCapability,
  SiteProviderCatalogEntry,
} from '../../../../generated/site-orval/models.ts'
import { useFormat } from '../../../../hooks/useFormat.ts'
import { numberFormat } from '../../../../utils/intlFormats.ts'
import {
  ACCOUNT_BALANCE_READ_PERMISSION,
  AD_SPEND_READ_PERMISSION,
  WON_DEALS_READ_PERMISSION,
} from '../../../../utils/providerIds.ts'
import { useCheckIssueLabels } from './useCheckIssueLabels.ts'

// What the check found, as the rows of a DataList (docs/standards/ui.md, "Settings"), in a dialog and
// on an account's page alike: each finding is a term with its state, and what else the check says of
// it are lines under that state. `provider` names the settings, and the Data source's streams and topics.
export function ConnectionCheckReport({
  report,
  provider,
}: {
  report: ConnectionCheck
  provider?: SiteProviderCatalogEntry | undefined
}) {
  const { t } = useTranslation()
  const { locale } = useFormat()
  const issues = useCheckIssueLabels()
  const source = provider?.dataSource
  const states: Record<ConnectionCheckState, string> = {
    available: t(($) => $.settings.connectionCheck.available),
    unavailable: t(($) => $.settings.connectionCheck.unavailable),
    unknown: t(($) => $.settings.connectionCheck.unknown),
  }
  // Capabilities an account check reports have labels.
  const capabilities: Record<ProviderCapability, string | null> = {
    smsSend: t(($) => $.settings.providerCatalog.smsSend),
    telegramBot: t(($) => $.settings.integrations.providers.telegram),
    emailSend: t(($) => $.settings.providerCatalog.emailSend),
    whatsappSend: t(($) => $.settings.providerCatalog.whatsappSend),
    deliveryCallbacks: t(($) => $.settings.providerCatalog.deliveryCallbacks),
    warehouseFeed: t(($) => $.settings.warehouseFeed.title),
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
  const permissions: Partial<Record<string, string>> = {
    [ACCOUNT_BALANCE_READ_PERMISSION]: t(($) => $.settings.connectionCheck.balancePermission),
    [AD_SPEND_READ_PERMISSION]: t(($) => $.settings.connectionCheck.adSpendPermission),
    [WON_DEALS_READ_PERMISSION]: t(($) => $.settings.connectionCheck.wonDealsPermission),
  }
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
  // What is wrong, by the name the check gave: a setting by its title on the account's form. A
  // service that answered and is not one the app works with is told apart from one that takes no check.
  const named = ({ issue, setting }: Pick<ConnectionCheck, 'issue' | 'setting'>, state: string) => {
    if (setting) {
      return t(($) => $.settings.connectionCheck.settingWrong, {
        setting: propertyTitle(provider?.accountSchema ?? '', setting),
      })
    }
    return issue === 'unsupported' && state === 'unavailable'
      ? t(($) => $.settings.connectionCheck.accountUnsupported)
      : undefined
  }
  // An account that needs setup has a sentence of its own.
  const accountIssue =
    named(report, report.access) ??
    (report.issue === 'setupRequired'
      ? t(($) => $.settings.connectionCheck.accountSetupRequired)
      : report.issue && issues[report.issue])
  const featureIssue = (feature: ConnectionFeatureCheck) => {
    if (feature.foreignTables) {
      return t(($) => $.settings.connectionCheck.foreignTables, { tables: feature.foreignTables })
    }
    if (feature.missingRights) {
      return t(($) => $.settings.connectionCheck.missingRights, { rights: feature.missingRights })
    }
    // The account works with the setting, and the feature does not.
    if (feature.setting && !report.setting) {
      const setting = propertyTitle(provider?.accountSchema ?? '', feature.setting)
      return feature.settingBlank
        ? t(($) => $.settings.connectionCheck.featureSettingBlank, { setting })
        : t(($) => $.settings.connectionCheck.featureSettingWrong, { setting })
    }
    const known = named(feature, feature.availability)
    if (known === undefined && feature.issue === 'setupRequired' && feature.hookState) {
      return t(($) => $.settings.connectionCheck.callbacksSetupRequired)
    }
    return known ?? (feature.issue && issues[feature.issue])
  }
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
            notes={[access.issue && issues[access.issue]]}
          />
        )
      )
    })
  return (
    <>
      <Finding
        label={t(($) => $.settings.connectionCheck.access)}
        value={states[report.access]}
        notes={[accountIssue]}
      />
      {report.permissions.map((entry) => (
        <Finding
          key={entry.permission}
          label={permissions[entry.permission] ?? entry.permission}
          value={states[entry.availability]}
          notes={[
            entry.permission === WON_DEALS_READ_PERMISSION && entry.availability === 'unavailable'
              ? t(($) => $.settings.connectionCheck.wonDealsForbidden)
              : undefined,
            entry.permission === AD_SPEND_READ_PERMISSION &&
            entry.availability === 'unavailable' &&
            provider?.adSpend
              ? t(($) => $.settings.adSpendReading.needsRight, {
                  permission: provider.adSpend.permission,
                })
              : undefined,
          ]}
        />
      ))}
      {balance && <Finding label={t(($) => $.settings.connectionCheck.balance)} value={balance} />}
      {report.senders?.map((sender) => (
        <Finding
          key={sender.integrationId}
          label={sender.name}
          value={states[sender.availability]}
          notes={[sender.issue && issues[sender.issue], senderLimits(sender)]}
        />
      ))}
      {sourceFindings(source?.importStreams, report.importStreams)}
      {sourceFindings(source?.subscriptionTopics, report.subscriptionTopics)}
      {report.features.map((feature) => {
        const label = capabilities[feature.capability]
        return label ? (
          <Finding
            key={feature.capability}
            label={label}
            value={states[feature.availability]}
            notes={[feature.hookState && hooks[feature.hookState], featureIssue(feature)]}
          />
        ) : null
      })}
    </>
  )
}

function Finding({
  label,
  value,
  notes,
}: {
  label: string
  value: string
  notes?: (string | undefined)[]
}) {
  return (
    <SettingItem label={label}>
      <Text size="sm">{value}</Text>
      {notes?.map(
        (note) =>
          note && (
            <Text key={note} size="sm" c="dimmed">
              {note}
            </Text>
          ),
      )}
    </SettingItem>
  )
}
