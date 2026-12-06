import { Card, Flex, Group, Stack, Text, ThemeIcon } from '@mantine/core'
import { IconAlertCircle } from '@tabler/icons-react'
import { linkOptions } from '@tanstack/react-router'
import type { CustomTypeOptions, TFunction } from 'i18next'
import { Fragment } from 'react'
import { useTranslation } from 'react-i18next'
import type { And, IsUnion } from 'type-fest'

import { CenteredEmptyState } from '../../components/CenteredEmptyState.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import type { WorkspacePage } from '../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import type {
  SiteAttentionItem,
  SiteAttentionSubject,
  AttentionKind,
} from '../../generated/site/types.gen.ts'
import { useAttentionRows } from '../../hooks/useAttentionRows.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as attentionRoute } from '../../routes/workspaces/$workspaceId/attention.tsx'
import { Route as automationRoute } from '../../routes/workspaces/$workspaceId/automations/$automationId/index.tsx'
import { Route as emailRoute } from '../../routes/workspaces/$workspaceId/settings/channels/email.tsx'
import { Route as channelsRoute } from '../../routes/workspaces/$workspaceId/settings/channels/index.tsx'
import { Route as generalRoute } from '../../routes/workspaces/$workspaceId/settings/index.tsx'
import { Route as credentialsRoute } from '../../routes/workspaces/$workspaceId/settings/integrations/$integrationId/credentials.tsx'
import { Route as webhooksRoute } from '../../routes/workspaces/$workspaceId/settings/webhooks.tsx'
import { Route as suppressionsRoute } from '../../routes/workspaces/$workspaceId/suppressions/index.tsx'
import type { AttentionRow } from '../../utils/attention.ts'
import { broadcastRoutes } from '../../utils/broadcastRoutes.ts'
import { holdExplanation } from '../../utils/hold.ts'

const nameOf = (item: SiteAttentionItem) => item.subject?.name ?? ''

type Format = ReturnType<typeof useFormat>

// RowText is what a row says: its title, what is wrong in one short sentence, and its detail, what
// follows and how to fix it (ADR 0209).
interface RowText {
  title: string
  detail: string
}

type Items = AttentionRow['items']

type Say = (t: TFunction, items: Items, format: Format) => RowText

type Kinds = CustomTypeOptions['resources']['translation']['attention']['kinds']

// ObjectKind is a kind whose title and detail both have a plural form (the generated types give
// such a translation as a union of its forms): they differ only by how many objects its row holds
// and the name of the first. The type is read from the translations so that it repeats no list of
// the contract's kinds.
type ObjectKind = {
  [K in keyof Kinds]: Kinds[K] extends { title: infer T; detail: infer D }
    ? And<IsUnion<T>, IsUnion<D>> extends true
      ? K
      : never
    : never
}[keyof Kinds]

// byObjects says a row of an ObjectKind: its title and detail, given its objects' count and the
// first one's name.
const byObjects =
  (kind: ObjectKind): Say =>
  (t, items) => {
    const options = { count: items.length, name: nameOf(items[0]) }
    return {
      title: t(($) => $.attention.kinds[kind].title, options),
      detail: t(($) => $.attention.kinds[kind].detail, options),
    }
  }

// TEXT is each kind of row in words. A grouped kind is said once for its row's objects: with one
// object the title names it, with several it counts them and the row lists them below. An instant
// it names is shown in the User time zone.
const TEXT = {
  sendingDomainEnvelopeBroken: (t, [item]) => ({
    title: t(($) => $.attention.kinds.sendingDomainEnvelopeBroken.title, { name: nameOf(item) }),
    detail:
      item.severity === 'blocked'
        ? t(($) => $.attention.kinds.sendingDomainEnvelopeBroken.detailReject)
        : t(($) => $.attention.kinds.sendingDomainEnvelopeBroken.detailFallback),
  }),
  sendingDomainVerificationLost: byObjects('sendingDomainVerificationLost'),
  integrationProviderStopped: byObjects('integrationProviderStopped'),
  integrationProviderRefused: byObjects('integrationProviderRefused'),
  // A hold's detail is what lifts it, and without a reason what follows from it.
  broadcastHeld: (t, items) => {
    const options = { count: items.length, name: nameOf(items[0]) }
    const reason = items[0].holdReason
    return {
      title: t(($) => $.attention.kinds.broadcastHeld.title, options),
      detail: reason
        ? holdExplanation(t, reason)
        : t(($) => $.attention.kinds.broadcastHeld.detail, options),
    }
  },
  automationCannotSend: (t, items) => {
    const options = { count: items.length, name: nameOf(items[0]) }
    const reason = items[0].holdReason
    return {
      title: t(($) => $.attention.kinds.automationCannotSend.title, options),
      detail: reason
        ? t(($) => $.attention.kinds.automationCannotSend.detailWithReason, {
            reason: holdExplanation(t, reason),
          })
        : t(($) => $.attention.kinds.automationCannotSend.detail),
    }
  },
  deliverabilityWarning: (t, [item], format) => {
    const metric = item.abuse?.metric ?? 'bounce'
    return {
      title: t(($) => $.attention.kinds.deliverabilityWarning.title, {
        metric: t(($) => $.attention.metrics[metric]),
        rate: format.formatPercent(item.abuse?.rate ?? 0),
        domain: item.abuse?.domain ?? '',
      }),
      detail: t(($) => $.attention.kinds.deliverabilityWarning.detail),
    }
  },
  sendCapSpent: (t) => ({
    title: t(($) => $.attention.kinds.sendCapSpent.title),
    detail: t(($) => $.attention.kinds.sendCapSpent.detail),
  }),
  scheduledBroadcastOverSendCap: (t, [item], format) => ({
    title: t(($) => $.attention.kinds.scheduledBroadcastOverSendCap.title, { name: nameOf(item) }),
    detail: t(($) => $.attention.kinds.scheduledBroadcastOverSendCap.detail, {
      count: item.count,
      finish: item.estimatedCompletionAt ? format.formatDateTime(item.estimatedCompletionAt) : '',
    }),
  }),
  providerLimitSpent: byObjects('providerLimitSpent'),
  integrationProviderProbation: byObjects('integrationProviderProbation'),
  integrationProviderSandbox: byObjects('integrationProviderSandbox'),
  enrollmentsFailed: (t, [item]) => ({
    title: t(($) => $.attention.kinds.enrollmentsFailed.title, {
      count: item.count,
      name: nameOf(item),
    }),
    detail: t(($) => $.attention.kinds.enrollmentsFailed.detail),
  }),
  broadcastFailed: byObjects('broadcastFailed'),
  webhookDisabled: byObjects('webhookDisabled'),
  sendingDomainNotBulkReady: byObjects('sendingDomainNotBulkReady'),
  postalAddressMissing: (t) => ({
    title: t(($) => $.attention.kinds.postalAddressMissing.title),
    detail: t(($) => $.attention.kinds.postalAddressMissing.detail),
  }),
} as const satisfies Record<AttentionKind, Say>

interface Subject {
  workspaceId: string
  subject: SiteAttentionSubject | null
}

// workspacePage is an action that opens a page of the Workspace, the same for every item.
const workspacePage = (to: WorkspacePage) => ({
  object: false,
  link: ({ workspaceId }: Subject) => linkOptions({ to, params: { workspaceId } }),
})

// ACTIONS are the places an item is fixed, each named by its label under
// `attention.actions`. An `object` action opens the object an item is about rather than
// a page of the Workspace: in a group, each name links to its object and the row has no link of
// its own.
const ACTIONS = {
  emails: workspacePage(emailRoute.to),
  channels: workspacePage(channelsRoute.to),
  // credentials opens the form that saves an Integration's credentials again.
  credentials: {
    object: true,
    link: ({ workspaceId, subject }: Subject) =>
      linkOptions({
        to: credentialsRoute.to,
        params: { workspaceId, integrationId: subject?.id ?? '' },
      }),
  },
  // broadcast opens the Broadcast's report, its Channel's; an item of a Broadcast kind is always
  // about a Broadcast, so any other subject has no link.
  broadcast: {
    object: true,
    link: ({ workspaceId, subject }: Subject) =>
      subject?.type === 'broadcast'
        ? linkOptions({
            to: broadcastRoutes[subject.channel].report,
            params: { workspaceId, broadcastId: subject.id },
          })
        : undefined,
  },
  automation: {
    object: true,
    link: ({ workspaceId, subject }: Subject) =>
      linkOptions({
        to: automationRoute.to,
        params: { workspaceId, automationId: subject?.id ?? '' },
      }),
  },
  postalAddress: workspacePage(generalRoute.to),
  webhooks: workspacePage(webhooksRoute.to),
  suppressions: workspacePage(suppressionsRoute.to),
} as const

type Action = keyof typeof ACTIONS

// ActionLink is the link to where an item is fixed; label is its text in place of the action's
// own. An action with no link for the subject shows the label alone.
function ActionLink({ action, label, ...subject }: Subject & { action: Action; label?: string }) {
  const { t } = useTranslation()
  const link = ACTIONS[action].link(subject)
  if (link === undefined) {
    return label ?? null
  }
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

// Names are the objects of a grouped row, every one of them: each a link to its own page where the
// row's fix is on the object itself, plain text otherwise.
function Names({ items, workspaceId }: { items: Items; workspaceId: string }) {
  const action = ACTION[items[0].kind]
  // objectAction is the action that links each name to its object, null when names are plain.
  const objectAction = action !== null && ACTIONS[action].object ? action : null
  return (
    <Text size="sm">
      {items.map((item, index) => (
        <Fragment key={item.subject?.id ?? index}>
          {index > 0 && ', '}
          {objectAction === null ? (
            nameOf(item)
          ) : (
            <ActionLink
              action={objectAction}
              workspaceId={workspaceId}
              subject={item.subject}
              label={nameOf(item)}
            />
          )}
        </Fragment>
      ))}
    </Text>
  )
}

// AttentionRowItem is one row: its title, its detail below, and for several items of a grouped kind
// their objects. Every row has the same neutral icon: the order alone says what comes first (ADR
// 0209). The link to where it is fixed sits beside the title on a wide screen and under it on a
// phone.
function AttentionRowItem({ items, workspaceId }: { items: Items; workspaceId: string }) {
  const { t } = useTranslation()
  const format = useFormat()
  const [first] = items
  const grouped = items.length > 1
  const action = ACTION[first.kind]
  // rowAction is the row's own link, null when it has none or its names link to their objects.
  const rowAction = action !== null && !(grouped && ACTIONS[action].object) ? action : null
  const { title, detail } = TEXT[first.kind](t, items, format)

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
          <Text size="sm" fw={500}>
            {title}
          </Text>
          {rowAction !== null && (
            <Text size="sm" flex="none">
              <ActionLink action={rowAction} workspaceId={workspaceId} subject={first.subject} />
            </Text>
          )}
        </Flex>
        <Text size="sm" c="dimmed">
          {detail}
        </Text>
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
