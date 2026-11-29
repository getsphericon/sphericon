import {
  EmptyState,
  Button,
  Badge,
  Group,
  Stack,
  Switch,
  Table,
  Tabs,
  Text,
  Title,
} from '@mantine/core'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { DataTable } from 'mantine-datatable'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { ApiErrorAlert } from '../../components/ApiErrorAlert.tsx'
import { CountryFlag } from '../../components/CountryFlag.tsx'
import { ContactEventRowDetails } from '../../components/EventRowDetails.tsx'
import { EventSummary } from '../../components/EventSummary.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RelativeTime } from '../../components/RelativeTime.tsx'
import { RemoteAvatar } from '../../components/RemoteAvatar.tsx'
import { ButtonLink } from '../../components/RouterLink.tsx'
import { PageSkeleton } from '../../components/Skeletons.tsx'
import {
  siteContactsDeleteMutation,
  siteContactsGetOptions,
  siteEventsListOptions,
  siteConfirmationRequestsCreateMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteContactResource } from '../../generated/site/types.gen.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useContactExport } from '../../hooks/useContactExport.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { usePaginationText } from '../../hooks/usePaginationText.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as contactsEditRoute } from '../../routes/workspaces/$workspaceId/contacts/$contactId/edit.tsx'
import {
  contactTab,
  Route as contactsDetailRoute,
} from '../../routes/workspaces/$workspaceId/contacts/$contactId/index.tsx'
import { Route as contactsRoute } from '../../routes/workspaces/$workspaceId/contacts/index.tsx'
import { withPage } from '../../searchSchemas.ts'
import { contactFullName, contactIdentifier, contactName } from '../../utils/contactName.ts'
import { countryName } from '../../utils/countries.ts'
import { displayValue } from '../../utils/displayValue.ts'
import { can } from '../../utils/permissions.ts'
import { formatPhone } from '../../utils/phone.ts'
import { workspaceOptions } from '../../utils/workspace.ts'
import { ContactTimeline } from './ContactTimeline.tsx'
import { SmsSection } from './SmsSection.tsx'
import { TelegramSection } from './TelegramSection.tsx'
import { TrackingSection } from './TrackingSection.tsx'

const EVENTS_PAGE_SIZE = 10

interface Attribute {
  label: string
  value: string
  icon?: ReactNode
}

// A label beside its value, one row per attribute; an attribute the Contact has none of shows a
// dash.
function AttributeTable({ rows }: { rows: Attribute[] }) {
  return (
    <Table variant="vertical" layout="fixed" withTableBorder>
      <Table.Tbody>
        {rows.map(({ label, value, icon }) => (
          <Table.Tr key={label}>
            <Table.Th w={160}>{label}</Table.Th>
            <Table.Td>
              <Group gap="xs" wrap="nowrap">
                {icon}
                <Text size="sm">{value || '—'}</Text>
              </Group>
            </Table.Td>
          </Table.Tr>
        ))}
      </Table.Tbody>
    </Table>
  )
}

function ContactActions({
  workspaceId,
  contactId,
  hasEmail,
}: {
  workspaceId: string
  contactId: string
  hasEmail: boolean
}) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const confirm = useConfirmation()
  const { data: workspace } = useQuery(workspaceOptions(workspaceId))
  // Erasure is irreversible, so it is offered only with contacts:erase, and exporting only
  // with contacts:export (the API refuses everyone else with 403).
  const canErase = can(workspace, 'contacts:erase')
  const canExport = can(workspace, 'contacts:export')

  const eraseMutation = useResourceMutation({
    mutation: siteContactsDeleteMutation(),
    successMessage: t(($) => $.notifications.contactErased),
    errorTitle: t(($) => $.alerts.eraseErrorTitle),
    forbiddenMessage: t(($) => $.contacts.eraseForbidden),
    onDone: async () => navigate({ to: contactsRoute.to, params: { workspaceId } }),
  })

  const exportMutation = useContactExport(workspaceId)

  // A confirmation email of double opt-in (ADR 0013): sent by a job, or nothing when the address is
  // confirmed already, which the answer says.
  const confirmationRequest = useResourceMutation({
    mutation: siteConfirmationRequestsCreateMutation(),
    invalidate: false,
    successMessage: (data) =>
      data.status === 'confirmed'
        ? t(($) => $.contacts.confirmationRequestConfirmed)
        : t(($) => $.contacts.confirmationRequestSent),
    errorTitle: t(($) => $.contacts.confirmationRequestError),
  })

  return (
    <Group gap="xs">
      <ButtonLink variant="default" to={contactsEditRoute.to} params={{ workspaceId, contactId }}>
        {t(($) => $.actions.edit)}
      </ButtonLink>
      {hasEmail ? (
        <Button
          variant="default"
          loading={confirmationRequest.isPending}
          onClick={() =>
            confirm({
              title: t(($) => $.contacts.confirmationRequestConfirmTitle),
              description: t(($) => $.contacts.confirmationRequestConfirmDescription),
              confirmLabel: t(($) => $.contacts.confirmationRequest),
              onConfirm: () => confirmationRequest.mutate({ path: { workspaceId, contactId } }),
            })
          }
        >
          {t(($) => $.contacts.confirmationRequest)}
        </Button>
      ) : null}
      {canExport ? (
        <Button
          variant="default"
          loading={exportMutation.isPending}
          onClick={() => exportMutation.mutate({ id: contactId })}
        >
          {t(($) => $.contacts.export)}
        </Button>
      ) : null}
      {canErase ? (
        <Button
          color="red"
          variant="light"
          onClick={() =>
            confirm({
              title: t(($) => $.contacts.eraseConfirmTitle),
              description: t(($) => $.contacts.eraseConfirmDescription),
              confirmLabel: t(($) => $.contacts.erase),
              onConfirm: () => eraseMutation.mutate({ path: { workspaceId, id: contactId } }),
            })
          }
        >
          {t(($) => $.contacts.erase)}
        </Button>
      ) : null}
      <ButtonLink variant="subtle" to={contactsRoute.to} params={{ workspaceId }}>
        {t(($) => $.actions.back)}
      </ButtonLink>
    </Group>
  )
}

function ContactEvents({ workspaceId, contactId }: { workspaceId: string; contactId: string }) {
  const { t } = useTranslation()
  const paginationText = usePaginationText()
  const { page = 1, machine: showMachine = false } = contactsDetailRoute.useSearch()
  const navigate = contactsDetailRoute.useNavigate()
  const setPage = (next: number) =>
    void navigate({
      search: withPage(next),
      viewTransition: false,
    })

  // Activity is keyed by the stable contact_id (ADR 0002): this also surfaces
  // anonymous events stitched onto the contact at Identify, which an email filter
  // would miss.
  const eventsQuery = useQuery(
    siteEventsListOptions({
      path: { workspaceId },
      query: { page, pageSize: EVENTS_PAGE_SIZE, contactId, includeMachine: showMachine },
    }),
  )

  // A machine Event (an open or click made by software, ADR 0053) is left out by the API unless
  // `includeMachine` asks for it.
  const eventRecords = eventsQuery.data?.items ?? []
  const eventsTotal = eventsQuery.data?.totalItems ?? 0

  return (
    <>
      <Group justify="space-between">
        <Title order={5}>{t(($) => $.contacts.eventsTitle)}</Title>
        <Switch
          label={t(($) => $.contacts.showMachineEvents)}
          checked={showMachine}
          onChange={(e) =>
            // Another set of events: back to its first page.
            void navigate({
              search: { tab: 'events', machine: e.currentTarget.checked || undefined },
              replace: true,
              viewTransition: false,
            })
          }
        />
      </Group>

      <ContactTimeline
        workspaceId={workspaceId}
        contactId={contactId}
        includeMachine={showMachine}
      />
      {eventsQuery.isError ? (
        <ApiErrorAlert error={eventsQuery.error} title={t(($) => $.activity.loadErrorTitle)} />
      ) : null}

      <DataTable
        minHeight={eventRecords.length === 0 ? 200 : 0}
        withTableBorder
        highlightOnHover
        records={eventRecords}
        idAccessor="id"
        columns={[
          {
            accessor: 'createdAt',
            title: t(($) => $.activity.time),
            render: (record) => <RelativeTime value={record.createdAt} />,
          },
          {
            accessor: 'action',
            title: t(($) => $.activity.action),
            render: (record) => <EventSummary workspaceId={workspaceId} event={record} />,
          },
        ]}
        rowExpansion={{ content: ContactEventRowDetails }}
        totalRecords={eventsTotal}
        paginationText={paginationText}
        recordsPerPage={EVENTS_PAGE_SIZE}
        page={page}
        onPageChange={setPage}
        fetching={eventsQuery.isFetching}
        emptyState={<EmptyState title={t(($) => $.activity.noRecords)} />}
      />
    </>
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
        { label: t(($) => $.table.email), value: contact.email ?? '' },
        { label: t(($) => $.table.subjectId), value: contact.subjectId ?? '' },
        { label: t(($) => $.table.phone), value: contact.phone ? formatPhone(contact.phone) : '' },
        { label: t(($) => $.table.firstName), value: contact.firstName ?? '' },
        { label: t(($) => $.table.lastName), value: contact.lastName ?? '' },
        {
          label: t(($) => $.table.birthday),
          value: contact.birthday ? formatLongDate(contact.birthday) : '',
        },
        {
          label: t(($) => $.table.country),
          value: contact.country ? countryName(contact.country) : '',
          icon: contact.country ? <CountryFlag code={contact.country} /> : null,
        },
        { label: t(($) => $.table.city), value: contact.city ?? '' },
        { label: t(($) => $.table.timeZone), value: contact.timeZone ?? '' },
        { label: t(($) => $.table.locale), value: contact.locale ?? '' },
        ...customFields,
        { label: t(($) => $.activity.createdAt), value: formatDateTime(contact.createdAt) },
        { label: t(($) => $.contacts.updatedAt), value: formatDateTime(contact.updatedAt) },
      ]}
    />
  )
}

export function ContactDetailPage() {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<PageSkeleton />}
      errorTitle={t(($) => $.alerts.contactLoadErrorTitle)}
    >
      <ContactDetail />
    </QueryBoundary>
  )
}

function ContactDetail() {
  const { t } = useTranslation()
  const { workspaceId, contactId } = contactsDetailRoute.useParams()
  const { data: contact } = useSuspenseQuery(
    siteContactsGetOptions({ path: { workspaceId, id: contactId } }),
  )

  const search = contactsDetailRoute.useSearch()
  const navigate = contactsDetailRoute.useNavigate()
  const tab =
    search.tab ?? (search.machine !== undefined || search.page !== undefined ? 'events' : 'details')
  const fullName = contactFullName(contact)

  return (
    <Stack>
      <Group justify="space-between" align="flex-start" wrap="wrap">
        <Group gap="md" wrap="nowrap">
          <RemoteAvatar size="lg" name={contactName(contact)} url={contact.avatar} />
          <Stack gap={4}>
            <Title order={1}>{contactIdentifier(contact) ?? '—'}</Title>
            {fullName ? <Text c="dimmed">{fullName}</Text> : null}
          </Stack>
        </Group>
        <ContactActions
          workspaceId={workspaceId}
          contactId={contactId}
          hasEmail={Boolean(contact.email)}
        />
      </Group>

      <Tabs
        value={tab}
        keepMounted={false}
        onChange={(value) => {
          const next = contactTab.safeParse(value)
          if (next.success) {
            void navigate({ search: { tab: next.data }, viewTransition: false })
          }
        }}
      >
        <Tabs.List mb="md">
          <Tabs.Tab value="details">{t(($) => $.contacts.detailsTitle)}</Tabs.Tab>
          <Tabs.Tab value="events">{t(($) => $.contacts.eventsTitle)}</Tabs.Tab>
          <Tabs.Tab value="channels">{t(($) => $.contacts.channelsTitle)}</Tabs.Tab>
        </Tabs.List>
        <Tabs.Panel value="details">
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
        </Tabs.Panel>
        <Tabs.Panel value="channels">
          <Stack>
            <AttributeTable
              rows={[
                { label: t(($) => $.table.email), value: contact.email ?? '' },
                {
                  label: t(($) => $.table.phone),
                  value: contact.phone ? formatPhone(contact.phone) : '',
                },
              ]}
            />
            <TrackingSection workspaceId={workspaceId} contactId={contactId} />

            <SmsSection workspaceId={workspaceId} contactId={contactId} />

            <TelegramSection workspaceId={workspaceId} contactId={contactId} />
          </Stack>
        </Tabs.Panel>
        <Tabs.Panel value="events">
          <Stack>
            <ContactEvents workspaceId={workspaceId} contactId={contactId} />
          </Stack>
        </Tabs.Panel>
      </Tabs>
    </Stack>
  )
}
