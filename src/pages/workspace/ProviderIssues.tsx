import { Badge, HoverCard, Modal, Stack, Text } from '@mantine/core'
import { IconInfoCircle } from '@tabler/icons-react'
import type { ReactElement } from 'react'
import { useTranslation } from 'react-i18next'

import { CodeBlock } from '../../components/CodeBlock.tsx'
import { CopyTextButton } from '../../components/CopyTextButton.tsx'
import { deliveryFeedback } from '../../components/sending-setup/senderSetup.ts'
import { useProviderCatalogEntry } from '../../components/sending-setup/useProviderName.ts'
import { parseSchema } from '../../forms/schemaForm.ts'
import type {
  ProviderLimitWarning,
  SenderWarning,
  SiteIntegrationResource,
} from '../../generated/site/types.gen.ts'

// The title the Provider's use schemas give a property, which the warning words name it by; the
// property itself stands in for one no schema titles.
function propertyTitle(useSchemas: Record<string, string> | undefined, property: string): string {
  for (const schema of Object.values(useSchemas ?? {})) {
    try {
      const field = parseSchema(schema).properties?.[property]
      if (typeof field === 'object' && field.title) {
        return field.title
      }
    } catch {
      // A schema the app cannot read titles nothing.
    }
  }
  return property
}

interface Issue {
  title: string
  body: string
  hookUrl?: string
  color: 'red' | 'yellow'
}

// List the delivery blocker first, then warnings about provider settings, feedback and limits.
function useProviderIssues(workspaceId: string, record: SiteIntegrationResource) {
  const { t } = useTranslation()
  const entry = useProviderCatalogEntry(workspaceId, record.provider)
  const provider = entry?.displayName ?? record.provider
  const issues: Issue[] = []
  const limits = record.providerLimit.warnings
  const addLimit = (warning: ProviderLimitWarning, title: string, body: string) => {
    if (limits.includes(warning)) {
      issues.push({ title, body, color: warning === 'providerStopped' ? 'red' : 'yellow' })
    }
  }
  addLimit(
    'providerStopped',
    t(($) => $.settings.integrations.providerLimit.badge.stopped),
    t(($) => $.settings.integrations.providerLimit.stoppedWarning),
  )
  if (record.authorizationRefused) {
    issues.push({
      title: t(($) => $.settings.sendingProviders.authorizationRefused),
      body: t(($) => $.holdReasons.provider_refused),
      color: 'red',
    })
  }
  // The words of each code of the closed set; a new code is a new case here.
  for (const warning of record.warnings) {
    const field = propertyTitle(entry?.useSchemas, warning.property)
    const words: Record<SenderWarning['code'], { title: string; body: string }> = {
      settingNotFound: {
        title: t(($) => $.settings.integrations.warnings.settingNotFound.title, { field }),
        body: t(($) => $.settings.integrations.warnings.settingNotFound.body, { field }),
      },
    }
    issues.push({ ...words[warning.code], color: 'yellow' })
  }
  const feedback = deliveryFeedback(record)
  if (feedback?.warning === 'smsCallbacks') {
    issues.push({
      title: t(($) => $.settings.integrations.smsCallbacks.title),
      body: t(($) => $.settings.integrations.smsCallbacks.body, { provider }),
      hookUrl: record.hookUrl,
      color: 'yellow',
    })
  }
  addLimit(
    'providerSandbox',
    t(($) => $.settings.integrations.providerLimit.badge.sandbox),
    t(($) => $.settings.integrations.providerLimit.sandboxWarning),
  )
  addLimit(
    'providerProbation',
    t(($) => $.settings.integrations.providerLimit.badge.probation),
    t(($) => $.settings.integrations.providerLimit.probationWarning),
  )
  if (feedback && feedback.warning !== 'smsCallbacks') {
    issues.push({
      title: t(($) => $.settings.integrations.feedback.missing),
      body:
        feedback.warning === 'missing'
          ? t(($) => $.settings.integrations.feedback.missingBody)
          : t(($) => $.settings.integrations.feedback.noAdapterBody),
      color: 'yellow',
    })
  }
  addLimit(
    'unlimited',
    t(($) => $.settings.integrations.providerLimit.badge.unlimited),
    t(($) => $.settings.integrations.providerLimit.unlimitedWarning),
  )
  addLimit(
    'providerQuotaUnavailable',
    t(($) => $.settings.integrations.providerLimit.badge.quotaUnavailable),
    t(($) => $.settings.integrations.providerLimit.quotaUnavailableWarning),
  )
  return issues
}

export function ProviderIssueBadge({
  workspaceId,
  record,
  onOpen,
  fallback,
}: {
  workspaceId: string
  record: SiteIntegrationResource
  onOpen: () => void
  fallback?: ReactElement | false
}) {
  const [first] = useProviderIssues(workspaceId, record)
  if (!first) {
    return fallback ?? null
  }
  return (
    <HoverCard
      role="tooltip"
      position="bottom-start"
      width="min(22rem, calc(100vw - 2rem))"
      interactive
    >
      <HoverCard.Target>
        <Badge
          component="button"
          type="button"
          color={first.color}
          variant="light"
          styles={{ root: { cursor: 'pointer' } }}
          aria-haspopup="dialog"
          onClick={onOpen}
          rightSection={<IconInfoCircle size={12} aria-hidden />}
        >
          {first.title}
        </Badge>
      </HoverCard.Target>
      <HoverCard.Dropdown>
        <Text size="sm">{first.body}</Text>
      </HoverCard.Dropdown>
    </HoverCard>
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
        {issues.map(({ title, body, hookUrl }) => (
          <Stack key={title} gap={4}>
            <Text fw={600}>{title}</Text>
            <Text size="sm">{body}</Text>
            {canManage && hookUrl && (
              <Stack gap="xs" align="flex-start">
                <CodeBlock maw="100%">{hookUrl}</CodeBlock>
                <CopyTextButton value={hookUrl} size="compact-sm" />
              </Stack>
            )}
          </Stack>
        ))}
      </Stack>
    </Modal>
  )
}
