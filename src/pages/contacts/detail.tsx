import { EmptyState, Button, Badge, Group, Stack, Switch, Tabs, Title } from '@mantine/core'
import { DataGrid } from '@mantine/data-grid'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { Link, useNavigate } from '@tanstack/react-router'
import { functionalUpdate } from '@tanstack/react-table'
import type { PaginationState } from '@tanstack/react-table'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { ApiErrorAlert } from '../../components/ApiErrorAlert.tsx'
import { CountryFlag } from '../../components/CountryFlag.tsx'
import { DataTable } from '../../components/DataTable.tsx'
import { EventRowDetails } from '../../components/EventRowDetails.tsx'
import { EventSummary } from '../../components/EventSummary.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RelativeTime } from '../../components/RelativeTime.tsx'
import { RemoteAvatar } from '../../components/RemoteAvatar.tsx'
import { ResourceActionsMenu } from '../../components/ResourceActionsMenu.tsx'
import { useResourceKind } from '../../components/resourceKind.tsx'
import { EditLink } from '../../components/ResourceLinks.tsx'
import { PageSkeleton } from '../../components/Skeletons.tsx'
import { RouteFilterReset } from '../../components/TableFilters.tsx'
import { TableRefresh } from '../../components/TableRefresh.tsx'
import {
  siteContactsGetOptions,
  siteEventsListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteContactResource, SiteEventResource } from '../../generated/site/types.gen.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as channelsRoute } from '../../routes/workspaces/$workspaceId/contacts/$contactId/channels.tsx'
import { Route as contactsEditRoute } from '../../routes/workspaces/$workspaceId/contacts/$contactId/edit.tsx'
import { Route as eventsRoute } from '../../routes/workspaces/$workspaceId/contacts/$contactId/events.tsx'
import { Route as contactsDetailRoute } from '../../routes/workspaces/$workspaceId/contacts/$contactId/index.tsx'
import { Route as contactsRoute } from '../../routes/workspaces/$workspaceId/contacts/index.tsx'
import { withPage } from '../../searchSchemas.ts'
import { contactIdentifier, contactName } from '../../utils/contactName.ts'
import { countryName } from '../../utils/countries.ts'
import { displayValue } from '../../utils/displayValue.ts'
import { formatPhone } from '../../utils/phone.ts'
import { AttributeTable } from './AttributeTable.tsx'
import { ContactActionItems } from './ContactActionItems.tsx'
import { ContactTimeline } from './ContactTimeline.tsx'
import { EmailSection } from './EmailSection.tsx'
import { SmsSection } from './SmsSection.tsx'
import { TelegramSection } from './TelegramSection.tsx'
import { TrackingSection } from './TrackingSection.tsx'
import { useContactActions } from './useContactActions.ts'

const EVENTS_PAGE_SIZE = 10

interface ContactParams {
  workspaceId: string
  contactId: string
}

// Edit and the Actions menu as one button group, the same at every width: a contact has no state
// action, so the page has no filled button (docs/standards/ui.md, "Page header").
function ContactActions({ workspaceId, contactId, name }: ContactParams & { name: string }) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const actions = useContactActions(workspaceId, async () =>
    navigate({ to: contactsRoute.to, params: { workspaceId } }),
  )

  return (
    <Button.Group>
      <EditLink target={{ to: contactsEditRoute.to, params: { workspaceId, contactId } }} />
      {(actions.canExport || actions.canErase) && (
        <ResourceActionsMenu hasPrimaryAction label={t(($) => $.contacts.actions)}>
          <ContactActionItems actions={actions} contactId={contactId} name={name} />
        </ResourceActionsMenu>
      )}
    </Button.Group>
  )
}

function ContactEvents({ workspaceId, contactId }: { workspaceId: string; contactId: string }) {
  const { t } = useTranslation()
  const { page, machine: showMachine } = eventsRoute.useSearch()
  const navigate = eventsRoute.useNavigate()
  const setPage = (next: number) =>
    void navigate({
      search: withPage(next),
    })

  // Activity is keyed by the stable contact_id (ADR 0002): this also surfaces
  // anonymous events stitched onto the contact at Identify, which an email filter
  // would miss.
  const listOptions = siteEventsListOptions({
    path: { workspaceId },
    query: { page, pageSize: EVENTS_PAGE_SIZE, contactId, includeMachine: showMachine },
  })
  const eventsQuery = useQuery(listOptions)

  // A machine Event (an open or click made by software, ADR 0053) is left out by the API unless
  // `includeMachine` asks for it.
  const eventRecords = eventsQuery.data?.items ?? []
  const eventsTotal = eventsQuery.data?.totalItems ?? 0
  const pagination: PaginationState = { pageIndex: page - 1, pageSize: EVENTS_PAGE_SIZE }

  return (
    <Stack gap="xl">
      <ContactTimeline
        workspaceId={workspaceId}
        contactId={contactId}
        includeMachine={showMachine}
      />
      <Stack>
        {eventsQuery.isError ? (
          <ApiErrorAlert error={eventsQuery.error} title={t(($) => $.activity.loadErrorTitle)} />
        ) : null}

        <DataTable<SiteEventResource>
          striped
          // An Event's summary is a sentence with its links: it wraps rather than being cut off.
          textOverflow="wrap"
          data={eventRecords}
          getRowId={(record) => record.id}
          loading={eventsQuery.isFetching}
          loadingVariant="bar"
          options={{
            manualPagination: true,
            pagination,
            rowCount: eventsTotal,
            onPaginationChange: (update) =>
              setPage(functionalUpdate(update, pagination).pageIndex + 1),
          }}
          columns={[
            {
              accessorKey: 'createdAt',
              header: t(($) => $.activity.time),
              cell: ({ row: { original: record } }) => <RelativeTime value={record.createdAt} />,
            },
            {
              accessorKey: 'action',
              header: t(($) => $.activity.action),
              cell: ({ row: { original: record } }) => (
                <EventSummary workspaceId={workspaceId} event={record} />
              ),
            },
          ]}
          rowClick={{ expand: { content: (record) => <EventRowDetails record={record} /> } }}
          emptyState={<EmptyState title={t(($) => $.activity.noRecords)} />}
        >
          <DataGrid.Toolbar>
            <Title order={5}>{t(($) => $.contacts.eventsTitle)}</Title>
            <div data-toolbar-spacer />
            <Switch
              label={t(($) => $.contacts.showMachineEvents)}
              checked={showMachine}
              onChange={(e) =>
                // Another set of events: back to its first page.
                void navigate({
                  search: { machine: e.currentTarget.checked },
                  replace: true,
                })
              }
            />
            <RouteFilterReset size="grid-toolbar" />
            <TableRefresh size="grid-toolbar" queryKey={listOptions.queryKey} />
          </DataGrid.Toolbar>

          <DataGrid.Footer withPageSize={false} />
        </DataTable>
      </Stack>
    </Stack>
  )
}

// Everything known about the Contact in one list: its core attributes, then its custom fields,
// then when it was created and last changed.
function ContactDetails({ contact }: { contact: SiteContactResource }) {
  const { formatDateTime, formatLongDate } = useFormat()
  const { t } = useTranslation()
  const customFields = Object.entries(contact.customFields ?? {}).map(([key, value]) => ({
    label: key,
    // A custom field value is typed: a scalar shows as it is, anything richer as compact JSON.
    value: displayValue(value) ?? '',
  }))
  return (
    <AttributeTable
      rows={[
        { label: t(($) => $.table.email), value: contact.email },
        { label: t(($) => $.table.subjectId), value: contact.subjectId ?? '' },
        { label: t(($) => $.table.phone), value: contact.phone ? formatPhone(contact.phone) : '' },
        { label: t(($) => $.table.firstName), value: contact.firstName },
        { label: t(($) => $.table.lastName), value: contact.lastName },
        {
          label: t(($) => $.table.birthday),
          value: contact.birthday ? formatLongDate(contact.birthday) : '',
        },
        {
          label: t(($) => $.table.country),
          value: contact.country ? countryName(contact.country) : '',
          icon: contact.country ? <CountryFlag code={contact.country} /> : null,
        },
        { label: t(($) => $.table.city), value: contact.city },
        { label: t(($) => $.table.timeZone), value: contact.timeZone ?? '' },
        { label: t(($) => $.table.locale), value: contact.locale },
        ...customFields,
        { label: t(($) => $.activity.createdAt), value: formatDateTime(contact.createdAt) },
        { label: t(($) => $.contacts.updatedAt), value: formatDateTime(contact.updatedAt) },
      ]}
    />
  )
}

export function ContactDetailPage() {
  const params = contactsDetailRoute.useParams()
  const { t } = useTranslation()
  return (
    <ContactFrame {...params} activeTab={contactsDetailRoute.to}>
      {(contact) => (
        <Stack>
          <ContactDetails contact={contact} />

          {contact.tags.length > 0 ? (
            <>
              <Title order={5}>{t(($) => $.contacts.tagsTitle)}</Title>
              <Group gap="xs">
                {contact.tags.map((tag) => (
                  <Badge key={tag} variant="light">
                    {tag}
                  </Badge>
                ))}
              </Group>
            </>
          ) : null}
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

export function ContactChannelsPage() {
  const params = channelsRoute.useParams()
  const { t } = useTranslation()
  return (
    <ContactFrame {...params} activeTab={channelsRoute.to}>
      {(contact) => (
        <Stack>
          <AttributeTable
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
          <EmailSection workspaceId={params.workspaceId} contactId={params.contactId} />

          <TrackingSection workspaceId={params.workspaceId} contactId={params.contactId} />

          <SmsSection workspaceId={params.workspaceId} contactId={params.contactId} />

          <TelegramSection workspaceId={params.workspaceId} contactId={params.contactId} />
        </Stack>
      )}
    </ContactFrame>
  )
}

interface ContactFrameProps {
  activeTab: typeof contactsDetailRoute.to | typeof eventsRoute.to | typeof channelsRoute.to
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
    siteContactsGetOptions({ path: { workspaceId, id: contactId } }),
  )
  const kind = useResourceKind('contact')

  return (
    <Stack>
      <PageHeader
        title={contactIdentifier(contact) ?? '—'}
        kind={kind}
        leftSection={<RemoteAvatar size="md" name={contactName(contact)} url={contact.avatar} />}
      >
        <ContactActions
          workspaceId={workspaceId}
          contactId={contactId}
          name={contactIdentifier(contact) ?? contactId}
        />
      </PageHeader>

      <Tabs value={activeTab}>
        <Tabs.List aria-label={contactName(contact)}>
          {(
            [
              [contactsDetailRoute.to, t(($) => $.contacts.detailsTitle)],
              [eventsRoute.to, t(($) => $.contacts.eventsTitle)],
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
