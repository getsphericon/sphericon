import { Badge, HoverCard, Modal, Stack, Text } from '@mantine/core'
import { IconInfoCircle } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import { CodeBlock } from '../../components/CodeBlock.tsx'
import { CopyTextButton } from '../../components/CopyTextButton.tsx'
import type {
  ProviderLimitWarning,
  SiteIntegrationResource,
} from '../../generated/site/types.gen.ts'
import { isSes, isTwilio } from './configKinds.ts'

interface Issue {
  title: string
  body: string
  hookUrl?: string
  color: 'red' | 'yellow'
}

// In the order a person needs to act: a stopped account or a missing configuration set
// prevents delivery, while the remaining issues affect callbacks, reach or pacing.
function useProviderIssues(record: SiteIntegrationResource) {
  const { t } = useTranslation()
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
  const { config } = record
  if ((isSes(config) || config.kind === 'connectedSes') && config.configurationSetMissing) {
    issues.push({
      title: t(($) => $.settings.integrations.configurationSetMissing.title),
      body: t(($) => $.settings.integrations.configurationSetMissing.body, {
        set: config.configurationSet,
      }),
      color: 'red',
    })
  }
  if (
    (isTwilio(config) || (config.kind === 'connectedSms' && record.provider === 'twilio')) &&
    !config.callbacksSet
  ) {
    issues.push({
      title: t(($) => $.settings.integrations.twilioCallbacks.title),
      body: t(($) => $.settings.integrations.twilioCallbacks.body),
      hookUrl: record.hookUrl,
      color: 'yellow',
    })
  }
  if (isTwilio(config)) {
    issues.push({
      title: t(($) => $.settings.integrations.twilioUpgrade.title),
      body: t(($) => $.settings.integrations.twilioUpgrade.body),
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
  record,
  onOpen,
}: {
  record: SiteIntegrationResource
  onOpen: () => void
}) {
  const [first] = useProviderIssues(record)
  if (!first) {
    return null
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
  record,
  onClose,
}: {
  record: SiteIntegrationResource
  onClose: () => void
}) {
  const { t } = useTranslation()
  const issues = useProviderIssues(record)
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
            {hookUrl && (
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
