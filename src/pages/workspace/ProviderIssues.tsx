import { HoverCard, Modal, Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { CodeBlock } from '../../components/CodeBlock.tsx'
import { CopyTextButton } from '../../components/CopyTextButton.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { senderUseSchema } from '../../components/sending-setup/providerSetup.ts'
import { senderPageLink } from '../../components/sending-setup/senderLink.ts'
import {
  accountCallbackOf,
  deliveryFeedback,
  verifyTokenOf,
} from '../../components/sending-setup/senderSetup.ts'
import { useProviderCatalogEntry } from '../../components/sending-setup/useProviderName.ts'
import { StatusIndicator, StatusTrigger } from '../../components/StatusIndicator.tsx'
import { parseSchema } from '../../forms/schemaForm.ts'
import type { SenderWarning, SiteIntegrationResource } from '../../generated/site-orval/models.ts'
import { holdExplanation } from '../../utils/hold.ts'

// The sender's Channel selects the schema that titles the warned property.
function propertyTitle(schema: string, property: string): string {
  try {
    const field = parseSchema(schema).properties?.[property]
    return (typeof field === 'object' ? field.title : undefined) || property
  } catch {
    return property
  }
}

interface Issue {
  title: string
  body: string
  hookUrl?: string
  // The token to paste beside the address.
  verifyToken?: string
  // The words of the link to where the sender's Connection is looked after, when the issue has one.
  link?: string
  type: 'error' | 'warning'
}

// List the delivery blocker first, then warnings about provider settings and feedback. A limit is the Connection's (ADR 0327).
function useProviderIssues(workspaceId: string, record: SiteIntegrationResource) {
  const { t } = useTranslation()
  const entry = useProviderCatalogEntry(workspaceId, record.provider)
  const provider = entry?.displayName ?? record.provider
  const issues: Issue[] = []
  // What the provider says of the account is the Connection's (ADR 0327): the sender says only that
  // the Connection holds it, and links there.
  if (record.connectionHold !== null) {
    const noConnection = record.connectionHold === 'no_connection'
    issues.push({
      title: noConnection
        ? t(($) => $.settings.integrations.connectionHeld.noConnectionTitle)
        : t(($) => $.settings.integrations.connectionHeld.title),
      body: holdExplanation(t, record.connectionHold),
      link: noConnection
        ? t(($) => $.settings.integrations.connectionHeld.openProvider)
        : t(($) => $.settings.integrations.connectionHeld.open),
      type: 'error',
    })
  }
  // The provider refused this sender alone (ADR 0403): saving it lifts the hold.
  if (record.senderHold !== null) {
    issues.push({
      title: t(($) => $.settings.integrations.senderHeld.title),
      body: t(($) => $.settings.integrations.senderHeld.body, { provider }),
      type: 'error',
    })
  }
  // The words of each code of the closed set; a new code is a new case here.
  for (const warning of record.warnings) {
    const field = propertyTitle(
      entry ? senderUseSchema(entry, record.channel) : '',
      warning.property,
    )
    const words: Record<SenderWarning['code'], Omit<Issue, 'hookUrl' | 'verifyToken' | 'link'>> = {
      settingsOutdated: {
        title: t(($) => $.settings.integrations.warnings.settingsOutdated.title),
        body: t(($) => $.settings.integrations.warnings.settingsOutdated.body),
        type: 'error',
      },
      settingNotFound: {
        type: 'warning',
        title: t(($) => $.settings.integrations.warnings.settingNotFound.title, { field }),
        body: t(($) => $.settings.integrations.warnings.settingNotFound.body, { field }),
      },
    }
    issues.push(words[warning.code])
  }
  const feedback = deliveryFeedback(record)
  if (feedback?.warning === 'smsCallbacks') {
    issues.push({
      title: t(($) => $.settings.integrations.smsCallbacks.title),
      body: verifyTokenOf(record)
        ? t(($) => $.settings.integrations.smsCallbacks.verifyBody, { provider })
        : t(($) => $.settings.integrations.smsCallbacks.body, { provider }),
      hookUrl: record.hookUrl,
      type: 'warning',
    })
  } else if (feedback) {
    issues.push({
      title: t(($) => $.settings.integrations.feedback.missing),
      body:
        feedback.warning === 'missing'
          ? t(($) => $.settings.integrations.feedback.missingBody)
          : t(($) => $.settings.integrations.feedback.noAdapterBody),
      type: 'warning',
    })
  }
  const account = accountCallbackOf(record)
  if (account?.setup === 'manual') {
    issues.push({
      title: t(($) => $.settings.integrations.smsCallbacks.accountTitle),
      body: t(($) => $.settings.integrations.smsCallbacks.accountBody, { provider }),
      ...(account.url && { hookUrl: account.url }),
      ...(account.verifyToken && { verifyToken: account.verifyToken }),
      type: 'warning',
    })
  }
  return issues
}

// The sender's one status: the first thing wrong with it, which opens the list of what is, or
// whether it is on.
export function ProviderIssueStatus({
  workspaceId,
  record,
  onOpen,
}: {
  workspaceId: string
  record: SiteIntegrationResource
  onOpen: () => void
}) {
  const { t } = useTranslation()
  const [first] = useProviderIssues(workspaceId, record)
  if (!first) {
    return (
      <StatusIndicator type={record.enabled ? 'success' : 'stopped'}>
        {record.enabled
          ? t(($) => $.settings.integrations.senderStatus.enabled)
          : t(($) => $.settings.integrations.senderStatus.disabled)}
      </StatusIndicator>
    )
  }
  return (
    <StatusIndicator type={first.type}>
      <HoverCard
        role="tooltip"
        position="bottom-start"
        width="min(22rem, calc(100vw - 2rem))"
        interactive
      >
        <HoverCard.Target>
          <StatusTrigger type="button" aria-haspopup="dialog" onClick={onOpen}>
            {first.title}
          </StatusTrigger>
        </HoverCard.Target>
        <HoverCard.Dropdown>
          <Text size="sm">{first.body}</Text>
        </HoverCard.Dropdown>
      </HoverCard>
    </StatusIndicator>
  )
}

export function ProviderIssuesModal({
  workspaceId,
  record,
  onClose,
  canManage,
}: {
  workspaceId: string
  record: SiteIntegrationResource
  onClose: () => void
  canManage: boolean
}) {
  const { t } = useTranslation()
  const issues = useProviderIssues(workspaceId, record)
  return (
    <Modal
      opened={issues.length > 0}
      onClose={onClose}
      title={t(($) => $.settings.integrations.issuesTitle, { name: record.name })}
    >
      <Stack>
        {issues.map(({ title, body, hookUrl, verifyToken, link }) => (
          <Stack key={title} gap={4}>
            <Text variant="strong">{title}</Text>
            <Text size="sm">{body}</Text>
            {link && (
              <AnchorLink {...senderPageLink(workspaceId, record)} size="sm">
                {link}
              </AnchorLink>
            )}
            {canManage && hookUrl && (
              <Stack gap="xs" align="flex-start">
                <CodeBlock maw="100%">{hookUrl}</CodeBlock>
                <CopyTextButton value={hookUrl} size="compact-sm" />
                {verifyToken && (
                  <>
                    <CodeBlock maw="100%">{verifyToken}</CodeBlock>
                    <CopyTextButton value={verifyToken} size="compact-sm" />
                  </>
                )}
              </Stack>
            )}
          </Stack>
        ))}
      </Stack>
    </Modal>
  )
}
