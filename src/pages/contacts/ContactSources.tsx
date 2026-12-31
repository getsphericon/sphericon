import { Divider, SimpleGrid, Stack, Text } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { AnchorLink } from '../../components/RouterLink.tsx'
import type {
  ContactSource as ContactSourceValue,
  ContactSourceKind,
  SiteContactResource,
} from '../../generated/site-orval/models.ts'
import { getSiteAutomationsGetQueryOptions } from '../../generated/site-orval/site-automations/site-automations.ts'
import { getSiteBroadcastsGetQueryOptions } from '../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as automationReportRoute } from '../../routes/workspaces/$workspaceId/automations_/$automationId/report.tsx'
import { broadcastRoutes } from '../../utils/broadcastRoutes.ts'
import { AttributeList } from './AttributeList.tsx'

interface Props {
  workspaceId: string
  contact: SiteContactResource
}

// What brought the Contact first and last (GLOSSARY: Source, ADR 0425). A Contact whose Events give none
// says that it is unknown, which is not a direct visit.
export function ContactSources({ workspaceId, contact }: Props) {
  const { t } = useTranslation()
  return (
    <SimpleGrid cols={{ base: 1, md: 2 }} spacing="xl">
      <ContactSource
        workspaceId={workspaceId}
        title={t(($) => $.contacts.sources.first)}
        source={contact.firstSource}
      />
      <ContactSource
        workspaceId={workspaceId}
        title={t(($) => $.contacts.sources.last)}
        source={contact.lastSource}
      />
    </SimpleGrid>
  )
}

function ContactSource({
  workspaceId,
  title,
  source,
}: {
  workspaceId: string
  title: string
  source: ContactSourceValue | null
}) {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  if (source === null) {
    return (
      <Stack gap="xs" component="section" aria-label={title}>
        <Divider label={title} labelPosition="left" />
        <Text size="sm">{t(($) => $.contacts.sources.unknown)}</Text>
        <Text size="sm" c="dimmed">
          {t(($) => $.contacts.sources.unknownDescription)}
        </Text>
      </Stack>
    )
  }
  const kinds: Record<ContactSourceKind, string> = {
    paid_search: t(($) => $.contacts.sources.kinds.paid_search),
    paid_social: t(($) => $.contacts.sources.kinds.paid_social),
    paid_other: t(($) => $.contacts.sources.kinds.otherAd),
    organic_search: t(($) => $.contacts.sources.kinds.organic_search),
    organic_social: t(($) => $.contacts.sources.kinds.organic_social),
    email: t(($) => $.contacts.sources.kinds.email),
    message: t(($) => $.contacts.sources.kinds.message),
    ai_assistant: t(($) => $.contacts.sources.kinds.ai_assistant),
    referral: t(($) => $.contacts.sources.kinds.referral),
    direct: t(($) => $.contacts.sources.kinds.direct),
  }
  const said = [
    { label: t(($) => $.contacts.sources.campaign), value: source.campaignName },
    { label: t(($) => $.contacts.sources.campaignId), value: source.campaignId },
    { label: t(($) => $.contacts.sources.utmSource), value: source.utmSource },
    { label: t(($) => $.contacts.sources.medium), value: source.utmMedium },
    { label: t(($) => $.contacts.sources.term), value: source.utmTerm },
    { label: t(($) => $.contacts.sources.content), value: source.utmContent },
    { label: t(($) => $.contacts.sources.referrer), value: source.referrer },
  ].flatMap(({ label, value }) => (value === null ? [] : [{ label, value }]))
  return (
    <Stack gap="xs" component="section" aria-label={title}>
      <Divider label={title} labelPosition="left" />
      <Text size="sm">
        {kinds[source.kind]}
        <SourceMessage workspaceId={workspaceId} source={source} />
      </Text>
      <AttributeList
        rows={[
          { label: t(($) => $.contacts.sources.when), value: formatDateTime(source.occurredAt) },
          ...said,
        ]}
      />
    </Stack>
  )
}

// The Broadcast or the Automation whose message brought the Contact, a link to its report. Its id
// stands in while the name loads.
function SourceMessage({
  workspaceId,
  source: { broadcastId, automationId },
}: {
  workspaceId: string
  source: ContactSourceValue
}) {
  if (broadcastId !== null) {
    return <SourceBroadcast workspaceId={workspaceId} broadcastId={broadcastId} />
  }
  if (automationId !== null) {
    return <SourceAutomation workspaceId={workspaceId} automationId={automationId} />
  }
  return null
}

function SourceBroadcast({
  workspaceId,
  broadcastId,
}: {
  workspaceId: string
  broadcastId: string
}) {
  const { data: broadcast } = useQuery(getSiteBroadcastsGetQueryOptions(workspaceId, broadcastId))
  return (
    <>
      {': '}
      {broadcast === undefined ? (
        broadcastId
      ) : (
        <AnchorLink
          to={broadcastRoutes[broadcast.channel].report}
          params={{ workspaceId, broadcastId }}
        >
          {broadcast.name}
        </AnchorLink>
      )}
    </>
  )
}

function SourceAutomation({
  workspaceId,
  automationId,
}: {
  workspaceId: string
  automationId: string
}) {
  const { data: automation } = useQuery(
    getSiteAutomationsGetQueryOptions(workspaceId, automationId),
  )
  return (
    <>
      {': '}
      <AnchorLink to={automationReportRoute.to} params={{ workspaceId, automationId }}>
        {automation?.name ?? automationId}
      </AnchorLink>
    </>
  )
}
