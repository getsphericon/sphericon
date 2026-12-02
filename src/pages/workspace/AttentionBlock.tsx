import { Card, Flex, Group, Stack, Text, ThemeIcon, Title } from '@mantine/core'
import { IconAlertTriangle, IconCircleX, IconInfoCircle } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { linkOptions } from '@tanstack/react-router'
import type { TFunction } from 'i18next'
import { Fragment } from 'react'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { siteAttentionGetOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  SiteAttentionItem,
  AttentionKind,
  AttentionSeverity,
} from '../../generated/site/types.gen.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as automationRoute } from '../../routes/workspaces/$workspaceId/automations/$automationId/index.tsx'
import { Route as broadcastReportRoute } from '../../routes/workspaces/$workspaceId/broadcasts/$broadcastId/report.tsx'
import { Route as emailRoute } from '../../routes/workspaces/$workspaceId/settings/channels/email.tsx'
import { Route as channelsRoute } from '../../routes/workspaces/$workspaceId/settings/channels/index.tsx'
import { Route as generalRoute } from '../../routes/workspaces/$workspaceId/settings/index.tsx'
import { Route as credentialsRoute } from '../../routes/workspaces/$workspaceId/settings/integrations/$integrationId/credentials.tsx'
import { Route as webhooksRoute } from '../../routes/workspaces/$workspaceId/settings/webhooks.tsx'
import { Route as suppressionsRoute } from '../../routes/workspaces/$workspaceId/suppressions/index.tsx'
import { holdExplanation } from '../../utils/hold.ts'

const SEVERITY_ICON = {
  blocked: { color: 'red', Icon: IconCircleX },
  degraded: { color: 'yellow', Icon: IconAlertTriangle },
  notice: { color: 'gray', Icon: IconInfoCircle },
} as const satisfies Record<AttentionSeverity, unknown>

const nameOf = (item: SiteAttentionItem) => item.subject?.name ?? ''

type Format = ReturnType<typeof useFormat>

// MESSAGE is each kind of item as a sentence about its object; an instant it names is shown in the
// User time zone.
const MESSAGE = {
  sendingDomainEnvelopeBroken: (t, item) =>
    item.severity === 'blocked'
      ? t(($) => $.overview.attention.kinds.envelopeReject, { name: nameOf(item) })
      : t(($) => $.overview.attention.kinds.envelopeFallback, { name: nameOf(item) }),
  sendingDomainVerificationLost: (t, item) =>
    t(($) => $.overview.attention.kinds.sendingDomainVerificationLost, { name: nameOf(item) }),
  integrationProviderStopped: (t, item) =>
    t(($) => $.overview.attention.kinds.integrationProviderStopped, { name: nameOf(item) }),
  integrationProviderRefused: (t, item) =>
    t(($) => $.overview.attention.kinds.integrationProviderRefused, { name: nameOf(item) }),
  broadcastHeld: (t, item) =>
    t(($) => $.overview.attention.kinds.broadcastHeld, {
      name: nameOf(item),
      reason: item.holdReason ? holdExplanation(t, item.holdReason) : '',
    }),
  automationCannotSend: (t, item) =>
    t(($) => $.overview.attention.kinds.automationCannotSend, {
      name: nameOf(item),
      reason: item.holdReason ? holdExplanation(t, item.holdReason) : '',
    }),
  deliverabilityWarning: (t, item, format) => {
    const metric = item.abuse?.metric ?? 'bounce'
    return t(($) => $.overview.attention.kinds.deliverabilityWarning, {
      metric: t(($) => $.overview.attention.metrics[metric]),
      rate: format.formatPercent(item.abuse?.rate ?? 0),
      domain: item.abuse?.domain ?? '',
    })
  },
  sendCapSpent: (t) => t(($) => $.overview.attention.kinds.sendCapSpent),
  scheduledBroadcastOverSendCap: (t, item, format) =>
    t(($) => $.overview.attention.kinds.scheduledBroadcastOverSendCap, {
      name: nameOf(item),
      count: item.count,
      finish: item.estimatedCompletionAt ? format.formatDateTime(item.estimatedCompletionAt) : '',
    }),
  providerLimitSpent: (t, item) =>
    t(($) => $.overview.attention.kinds.providerLimitSpent, { name: nameOf(item) }),
  integrationProviderProbation: (t, item) =>
    t(($) => $.overview.attention.kinds.integrationProviderProbation, { name: nameOf(item) }),
  integrationProviderSandbox: (t, item) =>
    t(($) => $.overview.attention.kinds.integrationProviderSandbox, { name: nameOf(item) }),
  enrollmentsFailed: (t, item) =>
    t(($) => $.overview.attention.kinds.enrollmentsFailed, {
      name: nameOf(item),
      count: item.count,
    }),
  broadcastFailed: (t, item) =>
    t(($) => $.overview.attention.kinds.broadcastFailed, { name: nameOf(item) }),
  webhookDisabled: (t, item) =>
    t(($) => $.overview.attention.kinds.webhookDisabled, { name: nameOf(item) }),
  sendingDomainNotBulkReady: (t, item) =>
    t(($) => $.overview.attention.kinds.sendingDomainNotBulkReady, { name: nameOf(item) }),
  postalAddressMissing: (t) => t(($) => $.overview.attention.kinds.postalAddressMissing),
} as const satisfies Record<
  AttentionKind,
  (t: TFunction, item: SiteAttentionItem, format: Format) => string
>

// GROUP_MESSAGE is a kind whose items differ only by the object they are about, said once for
// several of them: the block names the objects below it instead of repeating the sentence. A held
// Broadcast and an Automation that cannot send are grouped by their reason, which the sentence
// carries. The kinds missing here carry figures of their own and are never grouped.
const GROUP_MESSAGE = {
  sendingDomainVerificationLost: (t, _item, count) =>
    t(($) => $.overview.attention.groups.sendingDomainVerificationLost, { count }),
  integrationProviderStopped: (t, _item, count) =>
    t(($) => $.overview.attention.groups.integrationProviderStopped, { count }),
  integrationProviderRefused: (t, _item, count) =>
    t(($) => $.overview.attention.groups.integrationProviderRefused, { count }),
  broadcastHeld: (t, item, count) =>
    t(($) => $.overview.attention.groups.broadcastHeld, {
      count,
      reason: item.holdReason ? holdExplanation(t, item.holdReason) : '',
    }),
  automationCannotSend: (t, item, count) =>
    t(($) => $.overview.attention.groups.automationCannotSend, {
      count,
      reason: item.holdReason ? holdExplanation(t, item.holdReason) : '',
    }),
  providerLimitSpent: (t, _item, count) =>
    t(($) => $.overview.attention.groups.providerLimitSpent, { count }),
  integrationProviderProbation: (t, _item, count) =>
    t(($) => $.overview.attention.groups.integrationProviderProbation, { count }),
  integrationProviderSandbox: (t, _item, count) =>
    t(($) => $.overview.attention.groups.integrationProviderSandbox, { count }),
  broadcastFailed: (t, _item, count) =>
    t(($) => $.overview.attention.groups.broadcastFailed, { count }),
  webhookDisabled: (t, _item, count) =>
    t(($) => $.overview.attention.groups.webhookDisabled, { count }),
  sendingDomainNotBulkReady: (t, _item, count) =>
    t(($) => $.overview.attention.groups.sendingDomainNotBulkReady, { count }),
} as const satisfies Partial<
  Record<AttentionKind, (t: TFunction, item: SiteAttentionItem, count: number) => string>
>

const isGrouped = (kind: AttentionKind): kind is keyof typeof GROUP_MESSAGE =>
  Object.hasOwn(GROUP_MESSAGE, kind)

type Row = [SiteAttentionItem, ...SiteAttentionItem[]]

// rowsOf groups the items into rows: one per grouped kind (and hold reason), one per item of any
// other kind. A row stands where its first item stood, so the most urgent and the oldest still
// come first.
function rowsOf(items: SiteAttentionItem[]): [string, Row][] {
  const groups = Map.groupBy(items, (item, index) =>
    isGrouped(item.kind) ? `${item.kind}:${item.holdReason ?? ''}` : `${item.kind}#${index}`,
  )
  return [...groups].flatMap(([key, [first, ...rest]]) =>
    first === undefined ? [] : [[key, [first, ...rest]]],
  )
}

interface Subject {
  workspaceId: string
  id: string
}

// ACTIONS are the places an item is fixed, each named by its label under
// `overview.attention.actions`. An `object` action opens the object an item is about rather than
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
      {label ?? t(($) => $.overview.attention.actions[action])}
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
function Names({ items, workspaceId }: { items: Row; workspaceId: string }) {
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
      {rest > 0 && ` ${t(($) => $.overview.attention.more, { count: rest })}`}
    </Text>
  )
}

// AttentionRow is one item, or several of a grouped kind said once with their names below. The
// link to where it is fixed sits beside the sentence on a wide screen and under it on a phone.
function AttentionRow({ items, workspaceId }: { items: Row; workspaceId: string }) {
  const { t } = useTranslation()
  const format = useFormat()
  const [first] = items
  const grouped = items.length > 1 && isGrouped(first.kind)
  const { color, Icon } = SEVERITY_ICON[first.severity]
  const action = ACTION[first.kind]
  // rowAction is the row's own link, null when it has none or its names link to their objects.
  const rowAction = action !== null && !(grouped && ACTIONS[action].object) ? action : null
  const message =
    items.length > 1 && isGrouped(first.kind)
      ? GROUP_MESSAGE[first.kind](t, first, items.length)
      : MESSAGE[first.kind](t, first, format)

  return (
    <Group gap="sm" wrap="nowrap" align="flex-start">
      <ThemeIcon color={color} variant="light" radius="xl" size="md">
        <Icon size={16} />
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

// AttentionItems is what needs a member's action now, most urgent first, and nothing at all while
// nothing does: the block is never an "all good" box.
function AttentionItems({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const items = useSuspenseQuery(siteAttentionGetOptions({ path: { workspaceId } })).data.items
  if (items.length === 0) {
    return null
  }

  return (
    <Card withBorder padding="lg">
      <Stack gap="sm">
        <Title order={4}>{t(($) => $.overview.attention.title)}</Title>
        {rowsOf(items).map(([key, row]) => (
          <AttentionRow key={key} items={row} workspaceId={workspaceId} />
        ))}
      </Stack>
    </Card>
  )
}

// AttentionBlock is the overview's first block. It shows no skeleton while it loads: most of the
// time nothing needs attention and the block is not there.
export function AttentionBlock({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  return (
    <QueryBoundary fallback={null} errorTitle={t(($) => $.overview.attention.loadError)}>
      <AttentionItems workspaceId={workspaceId} />
    </QueryBoundary>
  )
}
