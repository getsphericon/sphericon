import { Alert, Button, Menu, Stack, Switch, Tabs, Text } from '@mantine/core'
import { DataGrid, selectFilterFn } from '@mantine/data-grid'
import { useDisclosure } from '@mantine/hooks'
import { useSuspenseQuery } from '@tanstack/react-query'
import { Link, useLocation, useNavigate, useRouter } from '@tanstack/react-router'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { EventRowDetails } from '../../components/EventRowDetails.tsx'
import { EventSummary } from '../../components/EventSummary.tsx'
import { MessageFilters } from '../../components/messages/MessageFilters.tsx'
import { messageReport } from '../../components/messages/messageReport.ts'
import {
  HIDDEN_MESSAGE_COLUMNS,
  useMessageColumns,
} from '../../components/messages/useMessageColumns.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RelativeTime } from '../../components/RelativeTime.tsx'
import { RemoteAvatar } from '../../components/RemoteAvatar.tsx'
import { ResourceActionsChevron } from '../../components/ResourceActionsChevron.tsx'
import { EditLink } from '../../components/ResourceLinks.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { PageSkeleton } from '../../components/Skeletons.tsx'
import type { SiteContactResource } from '../../generated/site-orval/models.ts'
import {
  getSiteContactsGetSuspenseQueryOptions,
  useSiteContactsUpdate,
} from '../../generated/site-orval/site-contacts/site-contacts.ts'
import { getSiteEventsListSuspenseQueryOptions } from '../../generated/site-orval/site-events/site-events.ts'
import { getSiteMessagesListQueryOptions } from '../../generated/site-orval/site-messages/site-messages.ts'
import { useHistoryActions } from '../../hooks/useHistoryActions.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { useStillHere } from '../../hooks/useStillHere.ts'
import { Route as contactsRoute } from '../../routes/workspaces/$workspaceId/contacts.tsx'
import { Route as channelsRoute } from '../../routes/workspaces/$workspaceId/contacts_/$contactId/channels.tsx'
import { Route as contactsEditRoute } from '../../routes/workspaces/$workspaceId/contacts_/$contactId/edit.tsx'
import { Route as eventsRoute } from '../../routes/workspaces/$workspaceId/contacts_/$contactId/events.tsx'
import { Route as contactsDetailRoute } from '../../routes/workspaces/$workspaceId/contacts_/$contactId/index.tsx'
import { Route as messagesRoute } from '../../routes/workspaces/$workspaceId/contacts_/$contactId/messages.tsx'
import { withPage } from '../../searchSchemas.ts'
import { contactFullName, contactIdentifier, contactName } from '../../utils/contactName.ts'
import { contactEventsListParams, contactMessagesListParams } from '../../utils/listParams.ts'
import { formatPhone } from '../../utils/phone.ts'
import { AttributeList } from './AttributeList.tsx'
import { ContactActionItems } from './ContactActionItems.tsx'
import { ContactDetails } from './ContactDetails.tsx'
import { ContactMergeDialog } from './ContactMergeDialog.tsx'
import { contactValues } from './contactSchema.ts'
import { ContactTimeline } from './ContactTimeline.tsx'
import { EmailSection } from './EmailSection.tsx'
import { SmsSection } from './SmsSection.tsx'
import { TelegramSection } from './TelegramSection.tsx'
import { TrackingSection } from './TrackingSection.tsx'
import { useContactActions } from './useContactActions.ts'
import { WhatsappSection } from './WhatsappSection.tsx'

interface ContactParams {
  workspaceId: string
  contactId: string
}

// Edit and the Actions menu as one button group, the same at every width: a contact has no state
// action, so the page has no filled button (docs/standards/ui.md, "Page header").
function ContactActions({
  workspaceId,
  contact,
  name,
}: {
  workspaceId: string
  contact: SiteContactResource
  name: string
}) {
  const contactId = contact.id
  const [open, dialog] = useDisclosure()
  const { t } = useTranslation()
  const navigate = useNavigate()
  const router = useRouter()
  const stillHere = useStillHere(
    router.buildLocation({ to: contactsDetailRoute.to, params: { workspaceId, contactId } })
      .pathname,
  )
  const actions = useContactActions(workspaceId, async () => {
    if (stillHere()) {
      await navigate({ to: contactsRoute.to, params: { workspaceId } })
    }
  })

  return (
    <>
      {' '}
      <Button.Group>
        <EditLink target={{ to: contactsEditRoute.to, params: { workspaceId, contactId } }} />
        {(actions.canExport || actions.canErase || actions.canMerge) && (
          <ResourceActionsChevron label={t(($) => $.contacts.actions)}>
            {actions.canMerge && (
              <Menu.Item onClick={dialog.open}>{t(($) => $.contactMerge.title)}</Menu.Item>
            )}
            <ContactActionItems
              afterOthers={actions.canMerge}
              actions={actions}
              contactId={contactId}
              name={name}
            />
          </ResourceActionsChevron>
        )}
      </Button.Group>
      {open && (
        <ContactMergeDialog workspaceId={workspaceId} contact={contact} onClose={dialog.close} />
      )}
    </>
  )
}

function ContactEvents({ workspaceId, contactId }: { workspaceId: string; contactId: string }) {
  const { t } = useTranslation()
  const search = eventsRoute.useSearch()
  const navigate = eventsRoute.useNavigate()
  const actions = useHistoryActions(workspaceId, search.action)

  return (
    <Stack gap="xl">
      <ContactTimeline
        workspaceId={workspaceId}
        contactId={contactId}
        includeMachine={search.machine}
        action={search.action}
      />
      {/* Activity is keyed by the stable contact_id (ADR 0002): this also surfaces anonymous
          events stitched onto the contact at Identify, which an email filter would miss. A
          machine Event (an open or click made by software, ADR 0053) is left out by the API
          unless `includeMachine` asks for it. */}
      <PagedTable
        options={getSiteEventsListSuspenseQueryOptions(
          workspaceId,
          contactEventsListParams(contactId, search),
        )}
        onPageChange={(next) => void navigate({ search: withPage(next) })}
        loadErrorTitle={t(($) => $.activity.loadErrorTitle)}
        search={search}
        collection={t(($) => $.contacts.eventsTitle)}
        // The tab names the list already.
        showToolbarTitle={false}
        searchField={
          <DataGrid.SelectFilter column="action" multiple={false} searchable data={actions} />
        }
        switches={
          <Switch
            label={t(($) => $.contacts.showMachineEvents)}
            checked={search.machine}
            onChange={(e) =>
              // Another set of events: back to its first page.
              void navigate({
                search: { action: search.action, machine: e.currentTarget.checked },
                replace: true,
              })
            }
          />
        }
        empty={{ title: t(($) => $.activity.noRecords) }}
        rowClick={{ expand: { content: (record) => <EventRowDetails record={record} /> } }}
        columns={[
          {
            accessorKey: 'occurredAt',
            header: t(($) => $.activity.time),
            cell: ({ row: { original: record } }) => <RelativeTime value={record.occurredAt} />,
          },
          {
            accessorKey: 'action',
            header: t(($) => $.activity.action),
            filterFn: selectFilterFn,
            cell: ({ row: { original: record } }) => (
              <EventSummary workspaceId={workspaceId} event={record} />
            ),
          },
        ]}
      />
    </Stack>
  )
}

// The likely typo the Contact's create found (ADR 0238), carried by the history entry it opened.
// The fix changes the address, after which there is nothing to ask; a dismiss drops the entry's state.
function EmailTypoWarning({
  contact,
  ...params
}: ContactParams & { contact: SiteContactResource }) {
  const typo = useLocation({ select: (location) => location.state.emailTypo })
  if (typo === undefined || typo.email !== contact.email) {
    return null
  }
  return <EmailTypoAlert {...params} contact={contact} suggestion={typo.suggestion} />
}

function EmailTypoAlert({
  workspaceId,
  contactId,
  contact,
  suggestion,
}: ContactParams & { contact: SiteContactResource; suggestion: string }) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const actionFeedback = useMutationFeedback()
  const mutation = useSiteContactsUpdate({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.contactUpdated)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.saveErrorTitle),
        ),
    },
  })
  return (
    <Alert
      color="yellow"
      title={t(($) => $.contacts.didYouMean, { suggestion })}
      withCloseButton
      closeButtonLabel={t(($) => $.contacts.emailTypo.dismiss)}
      onClose={() =>
        void navigate({
          to: contactsDetailRoute.to,
          params: { workspaceId, contactId },
          state: {},
          replace: true,
          resetScroll: false,
        })
      }
    >
      <Button
        variant="default"
        loading={mutation.isPending}
        onClick={() =>
          mutation.mutate({
            workspaceId,
            contactId,
            data: { ...contactValues(contact), email: suggestion },
          })
        }
      >
        {t(($) => $.contacts.emailTypo.fix)}
      </Button>
    </Alert>
  )
}

export function ContactDetailPage() {
  const params = contactsDetailRoute.useParams()
  return (
    <ContactFrame {...params} activeTab={contactsDetailRoute.to}>
      {(contact) => (
        <Stack>
          <EmailTypoWarning {...params} contact={contact} />

          <ContactDetails workspaceId={params.workspaceId} contact={contact} />
        </Stack>
      )}
    </ContactFrame>
  )
}

export function ContactEventsPage() {
  const params = eventsRoute.useParams()
  return (
    <ContactFrame {...params} activeTab={eventsRoute.to}>
      {() => <ContactEvents workspaceId={params.workspaceId} contactId={params.contactId} />}
    </ContactFrame>
  )
}

// The messages for the Contact on every Channel, whatever asked for them. Every row is this Contact's,
// so a click opens the report of what sent it.
function ContactMessages({ workspaceId, contactId }: ContactParams) {
  const { t } = useTranslation()
  const search = messagesRoute.useSearch()
  const navigate = messagesRoute.useNavigate()
  const columns = useMessageColumns(workspaceId)
  return (
    <PagedTable
      options={getSiteMessagesListQueryOptions(
        workspaceId,
        contactMessagesListParams(contactId, search),
      )}
      onPageChange={(next) => void navigate({ search: withPage(next) })}
      loadErrorTitle={t(($) => $.alerts.messagesLoadErrorTitle)}
      search={search}
      collection={t(($) => $.messages.title)}
      // The tab names the list already.
      showToolbarTitle={false}
      searchField={<MessageFilters />}
      empty={{ title: t(($) => $.messages.noRecords) }}
      columnVisibility={HIDDEN_MESSAGE_COLUMNS}
      rowClick={{ link: (message) => messageReport(workspaceId, message) }}
      columns={columns}
    />
  )
}

export function ContactMessagesPage() {
  const params = messagesRoute.useParams()
  return (
    <ContactFrame {...params} activeTab={messagesRoute.to}>
      {() => <ContactMessages {...params} />}
    </ContactFrame>
  )
}

export function ContactChannelsPage() {
  const params = channelsRoute.useParams()
  const { t } = useTranslation()
  return (
    <ContactFrame {...params} activeTab={channelsRoute.to}>
      {(contact) => (
        <Stack>
          <AttributeList
            rows={[
              {
                label: t(($) => $.table.email),
                value: contact.email,
              },
              {
                label: t(($) => $.table.phone),
                value: contact.phone ? formatPhone(contact.phone) : '',
              },
            ]}
          />
          <EmailSection
            workspaceId={params.workspaceId}
            contactId={params.contactId}
            verification={contact.emailVerification}
          />

          <TrackingSection workspaceId={params.workspaceId} contactId={params.contactId} />

          <SmsSection workspaceId={params.workspaceId} contactId={params.contactId} />

          <WhatsappSection workspaceId={params.workspaceId} contactId={params.contactId} />

          <TelegramSection workspaceId={params.workspaceId} contactId={params.contactId} />
        </Stack>
      )}
    </ContactFrame>
  )
}

interface ContactFrameProps {
  activeTab:
    | typeof contactsDetailRoute.to
    | typeof eventsRoute.to
    | typeof messagesRoute.to
    | typeof channelsRoute.to
  workspaceId: string
  contactId: string
  children: (contact: SiteContactResource) => ReactNode
}
function ContactFrame(props: ContactFrameProps) {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<PageSkeleton />}
      errorTitle={t(($) => $.alerts.contactLoadErrorTitle)}
    >
      <ContactDetail {...props} />
    </QueryBoundary>
  )
}

function ContactDetail({ workspaceId, contactId, activeTab, children }: ContactFrameProps) {
  const { t } = useTranslation()
  const { data: contact } = useSuspenseQuery(
    getSiteContactsGetSuspenseQueryOptions(workspaceId, contactId),
  )
  const identifier = contactIdentifier(contact)

  return (
    <Stack>
      <PageHeader
        title={contactName(contact) || '-'}
        description="contacts"
        trail={
          <AnchorLink to={contactsRoute.to} params={{ workspaceId }}>
            {t(($) => $.nav.contacts)}
          </AnchorLink>
        }
        leftSection={<RemoteAvatar size="md" name={contactName(contact)} url={contact.avatar} />}
        // Two people can share a name, so its identifier stands beside it, where the line has room
        // for both; the Details tab has it at every width.
        rightSection={
          contactFullName(contact) && identifier ? (
            <Text c="dimmed" visibleFrom="md">
              {identifier}
            </Text>
          ) : null
        }
      >
        <ContactActions
          key={contactId}
          workspaceId={workspaceId}
          contact={contact}
          name={identifier ?? contactId}
        />
      </PageHeader>

      <Tabs value={activeTab}>
        <Tabs.List aria-label={contactName(contact)}>
          {(
            [
              [contactsDetailRoute.to, t(($) => $.contacts.detailsTitle)],
              [eventsRoute.to, t(($) => $.contacts.eventsTitle)],
              [messagesRoute.to, t(($) => $.messages.title)],
              [channelsRoute.to, t(($) => $.contacts.channelsTitle)],
            ] as const
          ).map(([to, label]) => (
            <Tabs.Tab
              key={to}
              value={to}
              renderRoot={(props) => (
                <Link
                  {...props}
                  to={to}
                  params={{ workspaceId, contactId }}
                  preload="intent"
                  activeOptions={{ exact: true }}
                />
              )}
            >
              {label}
            </Tabs.Tab>
          ))}
        </Tabs.List>
        <Tabs.Panel value={activeTab} pt="md">
          {children(contact)}
        </Tabs.Panel>
      </Tabs>
    </Stack>
  )
}
