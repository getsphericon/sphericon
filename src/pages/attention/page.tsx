import { Accordion, Box, Group, Stack, Text } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import { linkOptions } from '@tanstack/react-router'
import type { LinkOptions } from '@tanstack/react-router'
import { createContext, use } from 'react'
import { useTranslation } from 'react-i18next'

import { CenteredEmptyState } from '../../components/CenteredEmptyState.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import type { WorkspacePage } from '../../components/RouterLink.tsx'
import { connectionPageLink, senderPageLink } from '../../components/sending-setup/senderLink.ts'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { HoldReason } from '../../generated/site-orval/models.ts'
import type { SiteAttentionItem, SiteAttentionSubject } from '../../generated/site-orval/models.ts'
import {
  getSiteConnectionsCatalogQueryOptions,
  getSiteConnectionsListQueryOptions,
} from '../../generated/site-orval/site-connections/site-connections.ts'
import { getSiteIntegrationsListQueryOptions } from '../../generated/site-orval/site-integrations/site-integrations.ts'
import { useAttentionRows } from '../../hooks/useAttentionRows.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as attentionRoute } from '../../routes/workspaces/$workspaceId/attention.tsx'
import { Route as automationReportRoute } from '../../routes/workspaces/$workspaceId/automations/$automationId/report.tsx'
import { Route as platformInputRoute } from '../../routes/workspaces/$workspaceId/settings/data-sources/platforms/$platform_.inputs.$inputId.tsx'
import { Route as domainsRoute } from '../../routes/workspaces/$workspaceId/settings/domains.tsx'
import { Route as generalRoute } from '../../routes/workspaces/$workspaceId/settings/index.tsx'
import { Route as webhooksRoute } from '../../routes/workspaces/$workspaceId/settings/webhooks.tsx'
import { Route as suppressionsRoute } from '../../routes/workspaces/$workspaceId/suppressions/index.tsx'
import { ACTION_LABELS, KINDS, nameOf } from '../../utils/attention.ts'
import type { Action, AttentionRow } from '../../utils/attention.ts'
import { broadcastRoutes } from '../../utils/broadcastRoutes.ts'

// The page a sender is looked after on, from its id: an item names its sender by the id alone, and the
// page needs its Provider and account, which AttentionRows reads once for every item.
const SenderPages = createContext<(senderId: string) => LinkOptions | undefined>(() => undefined)

// The page a Connection is looked after on, from its id: an item names its Connection by the id alone.
const ConnectionPages = createContext<(connectionId: string) => LinkOptions | undefined>(
  () => undefined,
)

interface Subject {
  workspaceId: string
  subject: SiteAttentionSubject | null
  // The page a sender is looked after on, which an item names by its id alone.
  senderPage: (senderId: string) => LinkOptions | undefined
  // The page a Connection is looked after on, which an item names by its id alone.
  connectionPage: (connectionId: string) => LinkOptions | undefined
}

// workspacePage is an action that opens a page of the Workspace, the same for every item.
const workspacePage = (to: WorkspacePage) => ({
  object: false,
  link: ({ workspaceId }: Subject) => linkOptions({ to, params: { workspaceId } }),
})

// The sender an item is about: its settings, its credentials and its delivery notifications are
// looked after on its account's page.
const sender = {
  object: true,
  link: ({ subject, senderPage }: Subject) =>
    subject?.type === 'integration' ? senderPage(subject.id) : undefined,
}

// The Connection an item is about: what its provider says of the account, and its credentials, are
// looked after on its page (ADR 0327).
const connection = {
  object: true,
  link: ({ subject, connectionPage }: Subject) =>
    subject?.type === 'connection' ? connectionPage(subject.id) : undefined,
}

// ACTIONS are where each action of KINDS opens (src/utils/attention.ts). An `object` action opens the object an item is about rather than
// a page of the Workspace: in a group, each name links to its object and the row has no link of
// its own.
const ACTIONS = {
  domains: {
    object: false,
    link: ({ workspaceId, subject }: Subject) =>
      linkOptions({
        to: domainsRoute.to,
        params: { workspaceId },
        search: { search: subject?.type === 'sendingDomain' ? subject.name : undefined },
      }),
  },
  // Open the affected sender's account in Sending providers.
  channel: sender,
  // connection opens the account whose standing or credentials are looked after.
  connection,
  inbound: sender,
  checkInbound: sender,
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
        to: automationReportRoute.to,
        params: { workspaceId, automationId: subject?.id ?? '' },
      }),
  },
  postalAddress: workspacePage(generalRoute.to),
  consentStatement: workspacePage(generalRoute.to),
  webhooks: workspacePage(webhooksRoute.to),
  suppressions: workspacePage(suppressionsRoute.to),
  eventSources: {
    object: false,
    link: ({ workspaceId, subject }: Subject) =>
      subject?.type === 'eventSource'
        ? linkOptions({
            to: platformInputRoute.to,
            params: { workspaceId, platform: subject.platform, inputId: subject.inputId },
          })
        : undefined,
  },
} as const satisfies Record<Action, { object: boolean; link: (subject: Subject) => unknown }>

// ActionLink is the link to where an item is fixed; label is its text in place of the action's
// own. An action with no link for the subject shows the label alone.
function ActionLink({
  action,
  label,
  ...subject
}: Omit<Subject, 'senderPage' | 'connectionPage'> & { action: Action; label?: string }) {
  const { t } = useTranslation()
  const senderPage = use(SenderPages)
  const connectionPage = use(ConnectionPages)
  const link = ACTIONS[action].link({ ...subject, senderPage, connectionPage })
  if (link === undefined) {
    return label ?? null
  }
  return (
    <AnchorLink {...link} size="sm">
      {label ?? ACTION_LABELS[action](t)}
    </AnchorLink>
  )
}

// actionOf is where an item is fixed: its kind's action, except that a Broadcast or an Automation
// held for an unverified From leads to Domains, where the hold is lifted (ADR 0233).
function actionOf(item: SiteAttentionItem): Action | null {
  if (
    (item.kind === 'broadcastHeld' || item.kind === 'automationCannotSend') &&
    item.holdReason === HoldReason.unverified_domain
  ) {
    return 'domains'
  }
  return KINDS[item.kind].action
}

// Names are the objects of a grouped row, every one of them: each a link to its own page where the
// row's fix is on the object itself, plain text otherwise.
function Names({
  items,
  objectAction,
  workspaceId,
}: {
  items: AttentionRow['items']
  objectAction: Action | null
  workspaceId: string
}) {
  return (
    <Group gap="xs" maw="100%">
      {items.map((item, index) =>
        objectAction === null ? (
          <Text
            key={item.subject?.id ?? index}
            size="sm"
            bg="var(--mantine-color-default-hover)"
            maw="100%"
            px="xs"
            py={2}
          >
            {nameOf(item)}
          </Text>
        ) : (
          <ActionLink
            key={item.subject?.id ?? index}
            action={objectAction}
            workspaceId={workspaceId}
            subject={item.subject}
            label={nameOf(item)}
          />
        ),
      )}
    </Group>
  )
}

function AttentionRowItem({
  row,
  workspaceId,
  eventSourceNames,
}: {
  row: AttentionRow
  workspaceId: string
  eventSourceNames: ReadonlyMap<string, string>
}) {
  const { items } = row
  const { t } = useTranslation()
  const format = useFormat()
  const [first] = items
  const affectedAutomations = first.affectedAutomations ?? []
  const grouped = items.length > 1
  const { say } = KINDS[first.kind]
  const action = actionOf(first)
  // Whether the action opens the object an item is about, worked out once for the row: a group's
  // names then link to their objects and the row has no link of its own.
  const linksObjects = action !== null && ACTIONS[action].object
  const sourceName =
    first.subject?.type === 'eventSource' ? eventSourceNames.get(first.subject.platform) : undefined
  const { title, detail } = say(t, items, { format, eventSourceName: sourceName })

  return (
    <Accordion.Item value={row.key} component="li" display="block">
      <Accordion.Control fw={600}>{title}</Accordion.Control>
      <Accordion.Panel>
        <Stack gap="xs" maw="72ch" align="flex-start">
          <Text size="sm" c="dimmed">
            {detail}
          </Text>
          {grouped && (
            <Names
              items={items}
              objectAction={linksObjects ? action : null}
              workspaceId={workspaceId}
            />
          )}
          {Boolean(first.affectedAutomations?.length) && (
            <Stack gap={4}>
              <Text size="sm">{t(($) => $.attention.affectedAutomations)}</Text>
              <Group gap="xs">
                {affectedAutomations.map((automation) => (
                  <ActionLink
                    key={automation.id}
                    action="automation"
                    workspaceId={workspaceId}
                    subject={automation}
                    label={automation.name}
                  />
                ))}
              </Group>
            </Stack>
          )}
          {action !== null && !(grouped && linksObjects) && (
            <ActionLink action={action} workspaceId={workspaceId} subject={first.subject} />
          )}
        </Stack>
      </Accordion.Panel>
    </Accordion.Item>
  )
}

// AttentionRows is one list of what needs a member's action now, in the read's order (the most
// urgent first, then the oldest), or the empty state when nothing does.
function AttentionRows({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const rows = useAttentionRows(workspaceId)
  const { data: catalog } = useQuery({
    ...getSiteConnectionsCatalogQueryOptions(workspaceId),
    enabled: rows.some((row) => row.items[0].kind === 'eventSourceQuiet'),
  })
  const eventSourceNames = new Map(catalog?.map((entry) => [entry.providerId, entry.displayName]))
  const aboutSenders = rows.some((row) =>
    row.items.some((item) => item.subject?.type === 'integration'),
  )
  const { data: senders = [] } = useQuery({
    ...getSiteIntegrationsListQueryOptions(workspaceId),
    enabled: aboutSenders,
  })
  const senderPage = (senderId: string) => {
    const record = senders.find(({ id }) => id === senderId)
    return record && senderPageLink(workspaceId, record)
  }
  const aboutConnections = rows.some((row) =>
    row.items.some((item) => item.subject?.type === 'connection'),
  )
  const { data: connections = [] } = useQuery({
    ...getSiteConnectionsListQueryOptions(workspaceId),
    enabled: aboutConnections,
  })
  const connectionPage = (connectionId: string) => {
    const record = connections.find(({ id }) => id === connectionId)
    return record && connectionPageLink(workspaceId, record)
  }
  const [first] = rows
  if (!first) {
    return <CenteredEmptyState title={t(($) => $.attention.empty)} />
  }

  return (
    <SenderPages value={senderPage}>
      <ConnectionPages value={connectionPage}>
        <Accordion
          key={workspaceId}
          variant="separated"
          defaultValue={first.key}
          order={2}
          maw={820}
        >
          <Box component="ul" p={0} m={0} aria-label={t(($) => $.attention.title)}>
            {rows.map((row) => (
              <AttentionRowItem
                key={row.key}
                row={row}
                workspaceId={workspaceId}
                eventSourceNames={eventSourceNames}
              />
            ))}
          </Box>
        </Accordion>
      </ConnectionPages>
    </SenderPages>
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
