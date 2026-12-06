import { Card, Flex, Group, Stack, Text, ThemeIcon } from '@mantine/core'
import { IconAlertCircle } from '@tabler/icons-react'
import { linkOptions } from '@tanstack/react-router'
import type { TFunction } from 'i18next'
import { Fragment } from 'react'
import { useTranslation } from 'react-i18next'

import { CenteredEmptyState } from '../../components/CenteredEmptyState.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import type { SiteAttentionItem, AttentionKind } from '../../generated/site/types.gen.ts'
import { useAttentionRows } from '../../hooks/useAttentionRows.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as attentionRoute } from '../../routes/workspaces/$workspaceId/attention.tsx'
import { Route as automationRoute } from '../../routes/workspaces/$workspaceId/automations/$automationId/index.tsx'
import { Route as broadcastReportRoute } from '../../routes/workspaces/$workspaceId/broadcasts/$broadcastId/report.tsx'
import { Route as emailRoute } from '../../routes/workspaces/$workspaceId/settings/channels/email.tsx'
import { Route as channelsRoute } from '../../routes/workspaces/$workspaceId/settings/channels/index.tsx'
import { Route as generalRoute } from '../../routes/workspaces/$workspaceId/settings/index.tsx'
import { Route as credentialsRoute } from '../../routes/workspaces/$workspaceId/settings/integrations/$integrationId/credentials.tsx'
import { Route as webhooksRoute } from '../../routes/workspaces/$workspaceId/settings/webhooks.tsx'
import { Route as suppressionsRoute } from '../../routes/workspaces/$workspaceId/suppressions/index.tsx'
import { isGroupedKind } from '../../utils/attention.ts'
import type { AttentionRow, GroupedKind } from '../../utils/attention.ts'
import { holdExplanation } from '../../utils/hold.ts'

const nameOf = (item: SiteAttentionItem) => item.subject?.name ?? ''

type Format = ReturnType<typeof useFormat>

// MESSAGE is each kind of item as a sentence about its object; an instant it names is shown in the
// User time zone.
const MESSAGE = {
  sendingDomainEnvelopeBroken: (t, item) =>
    item.severity === 'blocked'
      ? t(($) => $.attention.kinds.envelopeReject, { name: nameOf(item) })
      : t(($) => $.attention.kinds.envelopeFallback, { name: nameOf(item) }),
  sendingDomainVerificationLost: (t, item) =>
    t(($) => $.attention.kinds.sendingDomainVerificationLost, { name: nameOf(item) }),
  integrationProviderStopped: (t, item) =>
    t(($) => $.attention.kinds.integrationProviderStopped, { name: nameOf(item) }),
  integrationProviderRefused: (t, item) =>
    t(($) => $.attention.kinds.integrationProviderRefused, { name: nameOf(item) }),
  broadcastHeld: (t, item) =>
    t(($) => $.attention.kinds.broadcastHeld, {
      name: nameOf(item),
      reason: item.holdReason ? holdExplanation(t, item.holdReason) : '',
    }),
  automationCannotSend: (t, item) =>
    t(($) => $.attention.kinds.automationCannotSend, {
      name: nameOf(item),
      reason: item.holdReason ? holdExplanation(t, item.holdReason) : '',
    }),
  deliverabilityWarning: (t, item, format) => {
    const metric = item.abuse?.metric ?? 'bounce'
    return t(($) => $.attention.kinds.deliverabilityWarning, {
      metric: t(($) => $.attention.metrics[metric]),
      rate: format.formatPercent(item.abuse?.rate ?? 0),
      domain: item.abuse?.domain ?? '',
    })
  },
  sendCapSpent: (t) => t(($) => $.attention.kinds.sendCapSpent),
  scheduledBroadcastOverSendCap: (t, item, format) =>
    t(($) => $.attention.kinds.scheduledBroadcastOverSendCap, {
      name: nameOf(item),
      count: item.count,
      finish: item.estimatedCompletionAt ? format.formatDateTime(item.estimatedCompletionAt) : '',
    }),
  providerLimitSpent: (t, item) =>
    t(($) => $.attention.kinds.providerLimitSpent, { name: nameOf(item) }),
  integrationProviderProbation: (t, item) =>
    t(($) => $.attention.kinds.integrationProviderProbation, { name: nameOf(item) }),
  integrationProviderSandbox: (t, item) =>
    t(($) => $.attention.kinds.integrationProviderSandbox, { name: nameOf(item) }),
  enrollmentsFailed: (t, item) =>
    t(($) => $.attention.kinds.enrollmentsFailed, {
      name: nameOf(item),
      count: item.count,
    }),
  broadcastFailed: (t, item) => t(($) => $.attention.kinds.broadcastFailed, { name: nameOf(item) }),
  webhookDisabled: (t, item) => t(($) => $.attention.kinds.webhookDisabled, { name: nameOf(item) }),
  sendingDomainNotBulkReady: (t, item) =>
    t(($) => $.attention.kinds.sendingDomainNotBulkReady, { name: nameOf(item) }),
  postalAddressMissing: (t) => t(($) => $.attention.kinds.postalAddressMissing),
} as const satisfies Record<
  AttentionKind,
  (t: TFunction, item: SiteAttentionItem, format: Format) => string
>

// GROUP_MESSAGE is a grouped kind said once for several of its objects: the row names the objects
// below it instead of repeating the sentence. A held Broadcast and an Automation that cannot send
// are grouped by their reason, which the sentence carries.
const GROUP_MESSAGE = {
  sendingDomainVerificationLost: (t, _item, count) =>
    t(($) => $.attention.groups.sendingDomainVerificationLost, { count }),
  integrationProviderStopped: (t, _item, count) =>
    t(($) => $.attention.groups.integrationProviderStopped, { count }),
  integrationProviderRefused: (t, _item, count) =>
    t(($) => $.attention.groups.integrationProviderRefused, { count }),
  broadcastHeld: (t, item, count) =>
    t(($) => $.attention.groups.broadcastHeld, {
      count,
      reason: item.holdReason ? holdExplanation(t, item.holdReason) : '',
    }),
  automationCannotSend: (t, item, count) =>
    t(($) => $.attention.groups.automationCannotSend, {
      count,
      reason: item.holdReason ? holdExplanation(t, item.holdReason) : '',
    }),
  providerLimitSpent: (t, _item, count) =>
    t(($) => $.attention.groups.providerLimitSpent, { count }),
  integrationProviderProbation: (t, _item, count) =>
    t(($) => $.attention.groups.integrationProviderProbation, { count }),
  integrationProviderSandbox: (t, _item, count) =>
    t(($) => $.attention.groups.integrationProviderSandbox, { count }),
  broadcastFailed: (t, _item, count) => t(($) => $.attention.groups.broadcastFailed, { count }),
  webhookDisabled: (t, _item, count) => t(($) => $.attention.groups.webhookDisabled, { count }),
  sendingDomainNotBulkReady: (t, _item, count) =>
    t(($) => $.attention.groups.sendingDomainNotBulkReady, { count }),
} as const satisfies Record<
  GroupedKind,
  (t: TFunction, item: SiteAttentionItem, count: number) => string
>

type Items = AttentionRow['items']

interface Subject {
  workspaceId: string
  id: string
}

// ACTIONS are the places an item is fixed, each named by its label under
// `attention.actions`. An `object` action opens the object an item is about rather than
// a page of the Workspace: in a group, each name links to its object and the row has no link of
// its own.
const ACTIONS = {
  emails: {
    object: false,
    link: ({ workspaceId }: Subject) => linkOptions({ to: emailRoute.to, params: { workspaceId } }),
  },
  channels: {
    object: false,
    link: ({ workspaceId }: Subject) =>
      linkOptions({ to: channelsRoute.to, params: { workspaceId } }),
  },
  // credentials opens the form that saves an Integration's credentials again.
  credentials: {
    object: true,
    link: ({ workspaceId, id }: Subject) =>
      linkOptions({ to: credentialsRoute.to, params: { workspaceId, integrationId: id } }),
  },
  broadcast: {
    object: true,
    link: ({ workspaceId, id }: Subject) =>
      linkOptions({ to: broadcastReportRoute.to, params: { workspaceId, broadcastId: id } }),
  },
  automation: {
    object: true,
    link: ({ workspaceId, id }: Subject) =>
      linkOptions({ to: automationRoute.to, params: { workspaceId, automationId: id } }),
  },
  postalAddress: {
    object: false,
    link: ({ workspaceId }: Subject) =>
      linkOptions({ to: generalRoute.to, params: { workspaceId } }),
  },
  webhooks: {
    object: false,
    link: ({ workspaceId }: Subject) =>
      linkOptions({ to: webhooksRoute.to, params: { workspaceId } }),
  },
  suppressions: {
    object: false,
    link: ({ workspaceId }: Subject) =>
      linkOptions({ to: suppressionsRoute.to, params: { workspaceId } }),
  },
} as const

type Action = keyof typeof ACTIONS

// ActionLink is the link to where an item is fixed; label is its text in place of the action's
// own.
function ActionLink({ action, label, ...subject }: Subject & { action: Action; label?: string }) {
  const { t } = useTranslation()
  const link = ACTIONS[action].link(subject)
  return (
    <AnchorLink {...link} size="sm">
      {label ?? t(($) => $.attention.actions[action])}
    </AnchorLink>
  )
}

// ACTION is where each kind of item is fixed; the Send cap refills by itself and has none.
const ACTION = {
  sendingDomainEnvelopeBroken: 'emails',
  sendingDomainVerificationLost: 'emails',
  integrationProviderStopped: 'channels',
  integrationProviderRefused: 'credentials',
  broadcastHeld: 'broadcast',
  automationCannotSend: 'automation',
  deliverabilityWarning: 'suppressions',
  sendCapSpent: null,
  scheduledBroadcastOverSendCap: 'broadcast',
  providerLimitSpent: 'channels',
  integrationProviderProbation: 'channels',
  integrationProviderSandbox: 'channels',
  enrollmentsFailed: 'automation',
  broadcastFailed: 'broadcast',
  webhookDisabled: 'webhooks',
  sendingDomainNotBulkReady: 'emails',
  postalAddressMissing: 'postalAddress',
} as const satisfies Record<AttentionKind, Action | null>

// SHOWN_NAMES is how many names a row lists before it counts the rest. Only a row whose link goes
// to a page that lists them all counts the rest: names that link to their own objects are all
// shown, or some could not be reached from here.
const SHOWN_NAMES = 3

// Names are the objects of a grouped row, each a link to it where it has a page of its own.
function Names({ items, workspaceId }: { items: Items; workspaceId: string }) {
  const { t } = useTranslation()
  const action = ACTION[items[0].kind]
  // objectAction is the action that links each name to its object, null when names are plain.
  const objectAction = action !== null && ACTIONS[action].object ? action : null
  const shown = objectAction === null ? items.slice(0, SHOWN_NAMES) : items
  const rest = items.length - shown.length
  return (
    <Text size="sm" c="dimmed">
      {shown.map((item, index) => (
        <Fragment key={item.subject?.id ?? index}>
          {index > 0 && ', '}
          {objectAction === null ? (
            nameOf(item)
          ) : (
            <ActionLink
              action={objectAction}
              workspaceId={workspaceId}
              id={item.subject?.id ?? ''}
              label={nameOf(item)}
            />
          )}
        </Fragment>
      ))}
      {rest > 0 && ` ${t(($) => $.attention.more, { count: rest })}`}
    </Text>
  )
}

// AttentionRowItem is one row: one item, or several of a grouped kind said once with their names
// below. Every row has the same neutral icon: the order alone says what comes first (ADR 0209). The
// link to where it is fixed sits beside the sentence on a wide screen and under it on a phone.
function AttentionRowItem({ items, workspaceId }: { items: Items; workspaceId: string }) {
  const { t } = useTranslation()
  const format = useFormat()
  const [first] = items
  const grouped = items.length > 1 && isGroupedKind(first.kind)
  const action = ACTION[first.kind]
  // rowAction is the row's own link, null when it has none or its names link to their objects.
  const rowAction = action !== null && !(grouped && ACTIONS[action].object) ? action : null
  const message =
    items.length > 1 && isGroupedKind(first.kind)
      ? GROUP_MESSAGE[first.kind](t, first, items.length)
      : MESSAGE[first.kind](t, first, format)

  return (
    <Group component="li" gap="sm" wrap="nowrap" align="flex-start">
      <ThemeIcon color="gray" variant="light" radius="xl" size="md">
        <IconAlertCircle size={16} aria-hidden />
      </ThemeIcon>
      <Stack gap={2} flex={1}>
        <Flex
          direction={{ base: 'column', sm: 'row' }}
          justify="space-between"
          align={{ base: 'flex-start', sm: 'baseline' }}
          gap={{ base: 2, sm: 'md' }}
        >
          <Text size="sm">{message}</Text>
          {rowAction !== null && (
            <Text size="sm" flex="none">
              <ActionLink
                action={rowAction}
                workspaceId={workspaceId}
                id={first.subject?.id ?? ''}
              />
            </Text>
          )}
        </Flex>
        {grouped && <Names items={items} workspaceId={workspaceId} />}
      </Stack>
    </Group>
  )
}

// AttentionRows is one list of what needs a member's action now, in the read's order (the most
// urgent first, then the oldest), or the empty state when nothing does.
function AttentionRows({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const rows = useAttentionRows(workspaceId)
  if (rows.length === 0) {
    return <CenteredEmptyState title={t(($) => $.attention.empty)} />
  }

  return (
    <Card withBorder padding="lg">
      <Stack component="ul" gap="sm" p={0} m={0} aria-label={t(($) => $.attention.title)}>
        {rows.map(({ key, items }) => (
          <AttentionRowItem key={key} items={items} workspaceId={workspaceId} />
        ))}
      </Stack>
    </Card>
  )
}

// AttentionPage is Needs attention, a page of the Workspace (ADR 0209): the overview only says how
// many rows it holds and links here.
export function AttentionPage() {
  const { t } = useTranslation()
  const { workspaceId } = attentionRoute.useParams()
  return (
    <Stack flex={1}>
      <PageHeader title={t(($) => $.attention.title)} />
      <QueryBoundary fallback={<BlockSkeleton />} errorTitle={t(($) => $.attention.loadError)}>
        <AttentionRows workspaceId={workspaceId} />
      </QueryBoundary>
    </Stack>
  )
}
