import { Anchor, Button, Code, Group, Modal, Stack, Tabs, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import type {
  MailFromStatus,
  MxFailureBehavior,
  SendingDomainEnvelope,
  SendingDomainResource,
} from '../../generated/site-orval/models.ts'
import { getSiteSendingDomainsGetSuspenseQueryOptions } from '../../generated/site-orval/site-sending-domains/site-sending-domains.ts'
import { useVerifySendingDomain } from '../../hooks/useVerifySendingDomain.ts'
import { docsLink } from '../../utils/docs.ts'
import { HighlightedCode } from '../HighlightedCode.tsx'
import { QueryBoundary } from '../QueryBoundary.tsx'
import { BlockSkeleton } from '../Skeletons.tsx'
import { StatusIndicator } from '../StatusIndicator.tsx'
import type { StatusType } from '../StatusIndicator.tsx'
import { SendingDomainStatus } from './SendingDomainStatus.tsx'

// ReadOnlyValue is a value to copy, in HighlightedCode: selectable, with its copy button
// inside the block, named apart from the buttons of the other blocks. CodeHighlight keeps each
// line on one line and scrolls sideways, but a DKIM key has no spaces and the agent prompt is
// prose, so its code wraps instead, anywhere if it must: the one style it takes no prop for.
export function ReadOnlyValue({ value, copyLabel }: { value: string; copyLabel: string }) {
  return (
    <HighlightedCode
      code={value}
      copyLabel={copyLabel}
      styles={{ code: { whiteSpace: 'pre-wrap', overflowWrap: 'anywhere' } }}
    />
  )
}

// DnsRecord shows one DNS record as a block, type and host above the value, so nothing scrolls
// sideways; the value wraps and has a copy button, what the user pastes into their DNS provider.
function DnsRecord({
  label,
  record,
  hint,
  guide,
  status,
}: {
  label: string
  record: { type: string; host: string; value: string }
  hint?: string
  guide?: ReactNode
  status?: ReactNode
}) {
  const { t } = useTranslation()
  return (
    <Stack gap={6}>
      <div>
        <Group gap="xs">
          <Text fw={600} size="sm">
            {label}
          </Text>
          {status}
        </Group>
        {hint ? (
          <Text variant="description" c="dimmed" size="xs">
            {hint}
          </Text>
        ) : null}
        {guide}
      </div>
      <Group gap="xs" wrap="wrap">
        <Text c="dimmed" size="xs">
          {t(($) => $.settings.sendingDomains.recordType)}
        </Text>
        <Code>{record.type}</Code>
        <Text c="dimmed" size="xs">
          {t(($) => $.settings.sendingDomains.recordHost)}
        </Text>
        <Code>{record.host}</Code>
      </Group>
      <ReadOnlyValue
        value={record.value}
        copyLabel={t(($) => $.settings.copyValue, {
          value: `${label}: ${t(($) => $.settings.sendingDomains.recordValue)}`,
        })}
      />
    </Stack>
  )
}

// BulkReady says whether the last DMARC lookup found the domain's record (ADR 0012), for a verified
// domain a lookup answered for: the rule of the overview's notice. An unverified domain does not
// send, and one no lookup answered for is not known, so it says nothing of those.
function BulkReady({ record }: { record: SendingDomainResource }) {
  const { t } = useTranslation()
  if (!record.verified || !record.dmarcCheckedAt) {
    return null
  }
  return record.dmarcFoundAt ? (
    <StatusIndicator type="success">
      {t(($) => $.settings.sendingDomains.bulkReady)}
    </StatusIndicator>
  ) : (
    <StatusIndicator type="warning">
      {t(($) => $.settings.sendingDomains.notBulkReady)}
    </StatusIndicator>
  )
}

// The Provider's custom MAIL FROM status as a status of ours.
const MAIL_FROM_TYPES: Record<MailFromStatus, StatusType> = {
  pending: 'pending',
  success: 'success',
  failed: 'error',
  temporary_failure: 'warning',
}

// EnvelopeDetail shows where the Integration's envelope is configured and its Provider status.
function EnvelopeDetail({ envelope }: { envelope: SendingDomainEnvelope }) {
  const { t } = useTranslation()
  const mailFrom = envelope.mailFrom
  if (envelope.state === 'set_at_provider') {
    return <Text size="sm">{t(($) => $.settings.sendingDomains.envelopeSetAtProvider)}</Text>
  }
  if (envelope.state === 'unknown') {
    return (
      <Text variant="description" size="sm">
        {envelope.permissionNeeded
          ? t(($) => $.settings.sendingDomains.envelopeUnknownPermission, {
              permission: envelope.permissionNeeded,
            })
          : t(($) => $.settings.sendingDomains.envelopeUnknown)}
      </Text>
    )
  }
  if (envelope.state === 'provider_default') {
    const recommendation = envelope.records[0]
    return (
      <Stack gap={4}>
        <Text size="sm">{t(($) => $.settings.sendingDomains.envelopeProviderDefault)}</Text>
        {recommendation && (
          <Text variant="description" size="sm">
            {t(($) => $.settings.sendingDomains.envelopeRecommended, {
              domain: recommendation.host,
            })}
          </Text>
        )}
      </Stack>
    )
  }
  if (!mailFrom) {
    return null
  }
  const status: Record<MailFromStatus, string> = {
    pending: t(($) => $.settings.sendingDomains.mailFromPending),
    success: t(($) => $.settings.sendingDomains.mailFromSuccess),
    failed: t(($) => $.settings.sendingDomains.mailFromFailed),
    temporary_failure: t(($) => $.settings.sendingDomains.mailFromTemporaryFailure),
  }
  const onMxFailure: Record<MxFailureBehavior, string> = {
    fall_back: t(($) => $.settings.sendingDomains.onMxFailureFallBack),
    reject: t(($) => $.settings.sendingDomains.onMxFailureReject),
  }
  return (
    <Stack gap={4}>
      <Group gap="xs">
        <Text size="sm">
          {t(($) => $.settings.sendingDomains.envelopeCustom, { domain: mailFrom.domain })}
        </Text>
        <StatusIndicator type={MAIL_FROM_TYPES[mailFrom.status]}>
          {status[mailFrom.status]}
        </StatusIndicator>
      </Group>
      <Text variant="description" c="dimmed" size="xs">
        {onMxFailure[mailFrom.onMxFailure]}
      </Text>
    </Stack>
  )
}

// Envelopes lists, per email Integration of the Workspace, the envelope SPF is checked on for this
// domain's mail: the domain has no SPF record of its own (ADR 0184).
function Envelopes({ envelopes }: { envelopes: SendingDomainEnvelope[] }) {
  const { t } = useTranslation()
  function recordStatus(found: boolean | null) {
    if (found === null) {
      return t(($) => $.settings.sendingDomains.recordLookupUnknown)
    }
    return found
      ? t(($) => $.settings.sendingDomains.recordFound)
      : t(($) => $.settings.sendingDomains.recordMissing)
  }
  return (
    <Stack gap={6}>
      <div>
        <Text fw={600} size="sm">
          {t(($) => $.settings.sendingDomains.envelopes)}
        </Text>
        <Text variant="description" c="dimmed" size="xs">
          {t(($) => $.settings.sendingDomains.envelopesHint)}
        </Text>
      </div>
      {envelopes.length === 0 ? (
        <Text size="sm">{t(($) => $.settings.sendingDomains.envelopesNone)}</Text>
      ) : (
        envelopes.map((envelope) => (
          <Stack key={envelope.integrationId} gap={2}>
            <Text fw={500} size="sm">
              {envelope.integrationName}
            </Text>
            <EnvelopeDetail envelope={envelope} />
            {envelope.records.map((record) => (
              <DnsRecord
                key={record.type}
                label={record.type}
                record={record}
                status={<Text size="xs">{recordStatus(record.found)}</Text>}
              />
            ))}
          </Stack>
        ))
      )}
    </Stack>
  )
}

export function SendingDomainRecords({ record }: { record: SendingDomainResource }) {
  const { t } = useTranslation()
  return (
    <Stack gap="md">
      <Text variant="description" size="sm">
        {t(($) => $.settings.sendingDomains.recordsHint)}
      </Text>
      <DnsRecord
        label={t(($) => $.settings.sendingDomains.dkim)}
        hint={t(($) => $.settings.sendingDomains.dkimHint)}
        record={record.dkimRecord}
      />
      <DnsRecord
        label={t(($) => $.settings.sendingDomains.dmarc)}
        hint={t(($) => $.settings.sendingDomains.dmarcHint)}
        guide={
          <Anchor
            href={docsLink('guide-deliverability')}
            target="_blank"
            rel="noreferrer"
            size="xs"
          >
            {t(($) => $.settings.sendingDomains.dmarcGuideLink)}
          </Anchor>
        }
        record={record.dmarcRecord}
        status={<BulkReady record={record} />}
      />
      <Envelopes envelopes={record.envelopes} />
    </Stack>
  )
}

function recordLine(r: { type: string; host: string; value: string }): string {
  return `- ${r.type} ${r.host} -> ${r.value}`
}

// agentPrompt is the text a person pastes into an agent connected to this workspace: the domain,
// the records to publish and the order of the steps. The record values are repeated so an agent
// without an API token that may write Sending domains can still publish them.
function agentPrompt(record: SendingDomainResource): string {
  const envelopes = record.envelopes.flatMap((envelope) => {
    const first = envelope.records[0]
    if (!first) {
      return []
    }
    const instruction =
      envelope.state === 'provider_default'
        ? `If the sender chooses a custom MAIL FROM, ask them to set ${first.host} at the provider and publish these records for it.`
        : 'Check the DNS records for the custom MAIL FROM configured at the provider.'
    return [
      '',
      `${envelope.integrationName}: ${instruction}`,
      ...envelope.records.map((r) => recordLine(r)),
    ]
  })
  return [
    `Set up the Sending domain ${record.domain} (id ${record.id}) in sphericon.`,
    '',
    'The DMARC record below collects no reports as it is. If the domain has no DMARC record yet, first ask the sender for the address their DMARC report service gives. Add rua=mailto: with that address only when they give one; otherwise publish the record as shown. Never invent an address.',
    '',
    'Publish these DNS records at the DNS provider of the domain (create the ones that are missing, leave the others alone):',
    ...[record.dkimRecord, record.dmarcRecord].map((r) => recordLine(r)),
    ...envelopes,
    '',
    'The DKIM record is required; DMARC is recommended. Publish no SPF record for the domain: SPF is checked on the envelope of each email integration, which sending_domains_list returns as envelopes.',
    `Then call sending_domains_verify for id ${record.id}, wait a minute, and read the domain again with sending_domains_list: it is done when "verified" is true. DNS can take a while to propagate: if it is not, say what is still missing.`,
  ].join('\n')
}

// SendingDomainRecordsModal opens the domain detail for every member.
export function SendingDomainRecordsModal({
  workspaceId,
  record,
  onClose,
  canVerify,
}: {
  workspaceId: string
  record: SendingDomainResource | null
  onClose: () => void
  canVerify: boolean
}) {
  const { t } = useTranslation()
  return (
    <Modal opened={record !== null} onClose={onClose} size="xl" title={record?.domain ?? ''}>
      {record ? (
        <QueryBoundary
          fallback={<BlockSkeleton />}
          errorTitle={t(($) => $.settings.sendingDomains.detailLoadError)}
        >
          <SendingDomainDetail workspaceId={workspaceId} id={record.id} canVerify={canVerify} />
        </QueryBoundary>
      ) : null}
    </Modal>
  )
}

function SendingDomainDetail({
  workspaceId,
  id,
  canVerify,
}: {
  workspaceId: string
  id: string
  canVerify: boolean
}) {
  const { t } = useTranslation()

  const { data: record } = useSuspenseQuery(
    getSiteSendingDomainsGetSuspenseQueryOptions(workspaceId, id),
  )
  const verifyMutation = useVerifySendingDomain()

  return (
    <Stack>
      <Group gap="xs">
        <SendingDomainStatus record={record} />
      </Group>
      {record.recommendSeparateMarketingDomain ? (
        <Stack gap={4}>
          <Text fw={500}>{t(($) => $.settings.sendingDomains.separateMarketingDomain)}</Text>
          <Text size="sm">
            {t(($) => $.settings.sendingDomains.separateMarketingDomainDescription)}
          </Text>
        </Stack>
      ) : null}
      <Tabs defaultValue="records">
        <Tabs.List>
          <Tabs.Tab value="records">{t(($) => $.settings.sendingDomains.showRecords)}</Tabs.Tab>
          <Tabs.Tab value="agent">{t(($) => $.settings.sendingDomains.agentTab)}</Tabs.Tab>
        </Tabs.List>
        <Tabs.Panel value="records" p="md">
          <SendingDomainRecords record={record} />
        </Tabs.Panel>
        <Tabs.Panel value="agent">
          <Stack p="md" gap="xs">
            <Text variant="description" size="sm">
              {t(($) => $.settings.sendingDomains.agentHint)}
            </Text>
            <ReadOnlyValue
              value={agentPrompt(record)}
              copyLabel={t(($) => $.settings.sendingDomains.copyAgentPrompt)}
            />
          </Stack>
        </Tabs.Panel>
      </Tabs>
      {canVerify ? (
        <Group justify="flex-end">
          <Button
            loading={verifyMutation.isPending}
            onClick={() => verifyMutation.mutate({ workspaceId, sendingDomainId: id })}
          >
            {t(($) => $.settings.sendingDomains.verifyNow)}
          </Button>
        </Group>
      ) : null}
    </Stack>
  )
}
