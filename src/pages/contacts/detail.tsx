import {
  EmptyState,
  Button,
  Badge,
  Group,
  Flex,
  Menu,
  Stack,
  Switch,
  Table,
  Tabs,
  Text,
  Title,
} from '@mantine/core'
import { IconChevronDown, IconChevronLeft } from '@tabler/icons-react'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { Link, useNavigate } from '@tanstack/react-router'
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
import { AnchorLink, ButtonLink } from '../../components/RouterLink.tsx'
import { PageSkeleton } from '../../components/Skeletons.tsx'
import { TableActions } from '../../components/TableActions.tsx'
import { RouteFilterReset } from '../../components/TableFilters.tsx'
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
import { Route as channelsRoute } from '../../routes/workspaces/$workspaceId/contacts/$contactId/channels.tsx'
import { Route as contactsEditRoute } from '../../routes/workspaces/$workspaceId/contacts/$contactId/edit.tsx'
import { Route as eventsRoute } from '../../routes/workspaces/$workspaceId/contacts/$contactId/events.tsx'
import { Route as contactsDetailRoute } from '../../routes/workspaces/$workspaceId/contacts/$contactId/index.tsx'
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
  action?: ReactNode
  icon?: ReactNode
}

// A label beside its value, one row per attribute; an attribute the Contact has none of shows a
// dash.
function AttributeTable({ rows }: { rows: Attribute[] }) {
  return (
    <Table variant="vertical" layout="fixed" withTableBorder>
      <Table.Tbody>
        {rows.map(({ label, value, icon, action }) => (
          <Table.Tr key={label}>
            <Table.Th w={{ base: 80, sm: 160 }}>{label}</Table.Th>
            <Table.Td>
              <Group gap="xs">
                {icon}
                <Text size="sm">{value || '—'}</Text>
                {action}
              </Group>
            </Table.Td>
          </Table.Tr>
        ))}
      </Table.Tbody>
    </Table>
  )
}

interface ContactParams {
  workspaceId: string
  contactId: string
}

function ConfirmationRequestButton({ workspaceId, contactId }: ContactParams) {
  const { t } = useTranslation()
  const confirm = useConfirmation()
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
  )
}

function ContactActions({ workspaceId, contactId }: ContactParams) {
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

  const exportData = () => exportMutation.mutate({ id: contactId })
  const erase = () =>
    confirm({
      title: t(($) => $.contacts.eraseConfirmTitle),
      description: t(($) => $.contacts.eraseConfirmDescription),
      confirmLabel: t(($) => $.contacts.erase),
      onConfirm: () => eraseMutation.mutate({ path: { workspaceId, id: contactId } }),
    })

  return (
    <Group gap="xs">
      <ButtonLink to={contactsEditRoute.to} params={{ workspaceId, contactId }}>
        {t(($) => $.actions.edit)}
      </ButtonLink>
      {canExport && (
        <Button
          visibleFrom="sm"
          variant="default"
          loading={exportMutation.isPending}
          onClick={exportData}
        >
          {t(($) => $.contacts.export)}
        </Button>
      )}
      {canErase && (
        <Button visibleFrom="sm" color="red" variant="light" onClick={erase}>
          {t(($) => $.contacts.erase)}
        </Button>
      )}
      {(canExport || canErase) && (
        <Menu position="bottom-end">
          <Menu.Target>
            <Button
              hiddenFrom="sm"
              variant="default"
              size="xs"
              rightSection={<IconChevronDown size={14} />}
            >
              {t(($) => $.table.actions)}
            </Button>
          </Menu.Target>
          <Menu.Dropdown>
            {canExport && (
              <Menu.Item disabled={exportMutation.isPending} onClick={exportData}>
                {t(($) => $.contacts.export)}
              </Menu.Item>
            )}
            {canExport && canErase && <Menu.Divider />}
            {canErase && (
              <Menu.Item color="red" onClick={erase}>
                {t(($) => $.contacts.erase)}
              </Menu.Item>
            )}
          </Menu.Dropdown>
        </Menu>
      )}
    </Group>
  )
}

function ContactEvents({ workspaceId, contactId }: { workspaceId: string; contactId: string }) {
  const { t } = useTranslation()
  const paginationText = usePaginationText()
  const { page = 1, machine: showMachine = false } = eventsRoute.useSearch()
  const navigate = eventsRoute.useNavigate()
  const setPage = (next: number) =>
    void navigate({
      search: withPage(next),
      viewTransition: false,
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

  return (
    <Stack gap="xl">
      <ContactTimeline
        workspaceId={workspaceId}
        contactId={contactId}
        includeMachine={showMachine}
      />
      <Stack>
        <Group justify="space-between">
          <Title order={5}>{t(($) => $.contacts.eventsTitle)}</Title>
          <Group gap="xs">
            <Switch
              label={t(($) => $.contacts.showMachineEvents)}
              checked={showMachine}
              onChange={(e) =>
                // Another set of events: back to its first page.
                void navigate({
                  search: { machine: e.currentTarget.checked || undefined },
                  replace: true,
                  viewTransition: false,
                })
              }
            />
            <RouteFilterReset />
            <TableActions queryKey={listOptions.queryKey} />
          </Group>
        </Group>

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
                value: contact.email ?? '',
                action: contact.email && <ConfirmationRequestButton {...params} />,
              },
              {
                label: t(($) => $.table.phone),
                value: contact.phone ? formatPhone(contact.phone) : '',
              },
            ]}
          />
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

  const fullName = contactFullName(contact)
  return (
    <Stack>
      <AnchorLink w="fit-content" size="sm" to={contactsRoute.to} params={{ workspaceId }}>
        <Group gap={2}>
          <IconChevronLeft size={16} aria-hidden />
          {t(($) => $.nav.contacts)}
        </Group>
      </AnchorLink>
      <Flex
        direction={{ base: 'column', sm: 'row' }}
        gap="md"
        justify="space-between"
        align="flex-start"
        wrap="wrap"
      >
        <Group gap="md" wrap="nowrap">
          <RemoteAvatar size="lg" name={contactName(contact)} url={contact.avatar} />
          <Stack gap={4}>
            <Title order={1}>{contactIdentifier(contact) ?? '—'}</Title>
            {fullName ? <Text c="dimmed">{fullName}</Text> : null}
          </Stack>
        </Group>
        <ContactActions workspaceId={workspaceId} contactId={contactId} />
      </Flex>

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
