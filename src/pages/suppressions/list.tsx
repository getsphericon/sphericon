import { EmptyState, Badge, Button, Group, Menu, Modal, Stack, Switch, Text } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconLockOpen } from '@tabler/icons-react'
import { useSelector } from '@tanstack/react-form'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import type { TFunction } from 'i18next'
import { useDeferredValue } from 'react'
import { useTranslation } from 'react-i18next'

import { CenteredEmptyState } from '../../components/CenteredEmptyState.tsx'
import { ContactProfileLink } from '../../components/ContactProfileLink.tsx'
import { DataTable } from '../../components/DataTable.tsx'
import { AddButton, PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { TableSkeleton } from '../../components/Skeletons.tsx'
import { RouteFilterReset } from '../../components/TableFilters.tsx'
import { TableRefresh } from '../../components/TableRefresh.tsx'
import { useTableSearch } from '../../components/useTableSearch.tsx'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteSuppressionsCreateMutation,
  siteSuppressionsDeleteMutation,
  siteSuppressionsListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  SiteCreateSuppressionInput,
  SuppressionChannel,
  SuppressionReason,
} from '../../generated/site/types.gen.ts'
import { zSiteCreateSuppressionInput } from '../../generated/site/zod.gen.ts'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import { usePaginationText } from '../../hooks/usePaginationText.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as contactRoute } from '../../routes/workspaces/$workspaceId/contacts/$contactId/index.tsx'
import { Route as suppressionsRoute } from '../../routes/workspaces/$workspaceId/suppressions/index.tsx'
import { withPage } from '../../searchSchemas.ts'
import { can } from '../../utils/permissions.ts'
import { isErasedNumber } from '../../utils/phone.ts'
import { workspaceOptions } from '../../utils/workspace.ts'

const REASON_COLORS: Record<SuppressionReason, string> = {
  bounce: 'orange',
  soft_bounce_run: 'orange',
  complaint: 'red',
  manual: 'gray',
}

// Each Channel's name, shown in the list's column and the add form's select, in the order a
// person reads them.
const channelLabel: Record<SuppressionChannel, (t: TFunction) => string> = {
  email: (t) => t(($) => $.suppressions.channelEmail),
  telegram: (t) => t(($) => $.suppressions.channelTelegram),
  sms: (t) => t(($) => $.suppressions.channelSms),
}

// What a destination is on each Channel, as the add form asks for it.
const destinationField: Record<
  SuppressionChannel,
  {
    label: (t: TFunction) => string
    hint: (t: TFunction) => string
    placeholder: string
    type: 'email' | 'text' | 'tel'
  }
> = {
  email: {
    label: (t) => t(($) => $.suppressions.emailLabel),
    hint: (t) => t(($) => $.suppressions.emailHint),
    placeholder: 'blocked@example.com',
    type: 'email',
  },
  telegram: {
    label: (t) => t(($) => $.suppressions.telegramLabel),
    hint: (t) => t(($) => $.suppressions.telegramHint),
    placeholder: '123456789',
    type: 'text',
  },
  sms: {
    label: (t) => t(($) => $.suppressions.smsLabel),
    hint: (t) => t(($) => $.suppressions.smsHint),
    placeholder: '+14155550132',
    type: 'tel',
  },
}

// The list grows automatically (bounces/complaints), so it is paginated
// server-side rather than rendering only the first page.
const PAGE_SIZE = 20

function listOptions(
  workspaceId: string,
  { page, lifted, search }: { page: number; lifted: boolean; search: string | undefined },
) {
  return siteSuppressionsListOptions({
    path: { workspaceId },
    query: { page, pageSize: PAGE_SIZE, lifted, ...(search && { search }) },
  })
}

// SuppressionsTable is one page of the list; the page's boundary shows its first load and a
// failure.
function SuppressionsTable({
  workspaceId,
  page,
  lifted,
  search,
  canManage,
  fetching,
  onPageChange,
  onLift,
  onCreate,
}: {
  workspaceId: string
  page: number
  lifted: boolean
  search: string | undefined
  canManage: boolean
  fetching: boolean
  onPageChange: (page: number) => void
  onLift: (id: string) => void
  onCreate: () => void
}) {
  const { t } = useTranslation()
  const navigate = suppressionsRoute.useNavigate()
  const paginationText = usePaginationText()
  const { items: records, totalItems } = useSuspenseQuery(
    listOptions(workspaceId, { page, lifted, search }),
  ).data

  return (
    // It grows into the page's free height, so an empty list's state sits in the page's middle.
    <Stack gap="xs" flex={1}>
      {/* No suppression at all (the total, not the page) shows its empty state in place of the
          table, centered in the page. */}
      {totalItems === 0 ? (
        <CenteredEmptyState
          title={search ? t(($) => $.table.noSearchResults) : t(($) => $.suppressions.empty)}
        >
          {search ? (
            <EmptyState.Actions>
              <Button
                variant="default"
                onClick={() =>
                  void navigate({
                    search: (prev) => ({ ...prev, search: undefined, page: 1 }),
                  })
                }
              >
                {t(($) => $.table.clearFilter)}
              </Button>
            </EmptyState.Actions>
          ) : null}
          {!search && canManage ? (
            <EmptyState.Actions>
              <Button variant="default" onClick={onCreate}>
                {t(($) => $.suppressions.addSuppression)}
              </Button>
            </EmptyState.Actions>
          ) : null}
        </CenteredEmptyState>
      ) : (
        <DataTable
          striped
          highlightOnHover
          rowStyle={(record) => (record.contactId ? undefined : { cursor: 'default' })}
          onRowClick={({ record }) => {
            if (record.contactId) {
              void navigate({
                to: contactRoute.to,
                params: { workspaceId, contactId: record.contactId },
              })
            }
          }}
          withTableBorder
          records={records}
          idAccessor="id"
          fetching={fetching}
          columns={[
            {
              accessor: 'destination',
              title: t(($) => $.suppressions.destinationColumn),
              render: (record) =>
                record.channel === 'sms' && isErasedNumber(record.destination) ? (
                  <Text size="sm" c="dimmed" fs="italic">
                    {t(($) => $.suppressions.erasedNumber)}
                  </Text>
                ) : (
                  <ContactProfileLink workspaceId={workspaceId} contactId={record.contactId}>
                    {record.destination}
                  </ContactProfileLink>
                ),
            },
            {
              accessor: 'channel',
              title: t(($) => $.suppressions.channelLabel),
              render: (record) => channelLabel[record.channel](t),
            },
            {
              accessor: 'reason',
              title: t(($) => $.suppressions.reasonColumn),
              render: (record) => (
                <Badge variant="light" color={REASON_COLORS[record.reason]}>
                  {t(($) => $.suppressions.reasons[record.reason])}
                </Badge>
              ),
            },
            {
              accessor: 'actions',
              title: '',
              render: (record) => {
                if (record.liftedAt) {
                  return (
                    <Badge variant="light" color="gray">
                      {t(($) => $.suppressions.liftedBadge)}
                    </Badge>
                  )
                }
                if (!canManage) {
                  return null
                }
                return (
                  <Group justify="flex-end">
                    <RowActionsMenu>
                      <Menu.Item
                        leftSection={<IconLockOpen size={16} />}
                        onClick={() => onLift(record.id)}
                      >
                        {t(($) => $.suppressions.lift)}
                      </Menu.Item>
                    </RowActionsMenu>
                  </Group>
                )
              },
            },
          ]}
          totalRecords={totalItems}
          paginationText={paginationText}
          recordsPerPage={PAGE_SIZE}
          page={page}
          onPageChange={onPageChange}
        />
      )}
    </Stack>
  )
}

// SuppressionsListPage manages the workspace do-not-send list: hard bounces and
// complaints land here automatically; destinations can also be added manually.
// The send path skips every active destination listed here; a lifted one stays as a record
// and is shown on request. (Unsubscribes are a
// separate, per-source opt-out, not a suppression.) Every member reads the list; adding and
// lifting are offered only with suppressions:manage, as the API refuses everyone else.
export function SuppressionsListPage() {
  const { t } = useTranslation()
  const { workspaceId } = suppressionsRoute.useParams()
  const { page, lifted, search } = suppressionsRoute.useSearch()
  const navigate = suppressionsRoute.useNavigate()
  const setPage = (next: number) => void navigate({ search: withPage(next) })
  // The table reads deferred copies, so while another page or the lifted list loads the table
  // it replaces stays up under its loader instead of falling back to the skeleton, and the
  // pager and the switch answer at once.
  const shownSearch = useDeferredValue(search)
  const textFilter = useTableSearch(
    search,
    t(($) => $.table.searchDestination),
    (value) =>
      void navigate({
        search: (prev) => ({ ...prev, search: value, page: 1 }),
        replace: true,
      }),
  )
  const shownPage = useDeferredValue(page)
  const shownLifted = useDeferredValue(lifted)
  const [createOpened, { open: openCreate, close: closeCreate }] = useDisclosure(false)
  const { data: workspace } = useQuery(workspaceOptions(workspaceId))
  const canManage = can(workspace, 'suppressions:manage')

  const onLift = useDeleteResource({
    mutation: siteSuppressionsDeleteMutation(),
    workspaceId,
    errorTitle: t(($) => $.suppressions.liftError),
    title: t(($) => $.suppressions.liftConfirmTitle),
    consequence: t(($) => $.suppressions.liftConfirmDescription),
    confirmLabel: t(($) => $.suppressions.lift),
    // Suppressing the destination again undoes a lift: it loses nothing.
    destructive: false,
  })

  return (
    <Stack flex={1}>
      <PageHeader title={t(($) => $.suppressions.title)}>
        {canManage ? (
          <AddButton label={t(($) => $.suppressions.addSuppression)} onClick={openCreate} />
        ) : null}
      </PageHeader>

      <Group justify="space-between">
        <Group gap="xs">
          <Switch
            size="xs"
            label={t(($) => $.suppressions.showLifted)}
            checked={lifted}
            onChange={(event) => {
              const next = event.currentTarget.checked
              void navigate({
                search: (prev) => ({ ...prev, lifted: next, page: 1 }),
                replace: true,
              })
            }}
          />
          {textFilter.header.search}
        </Group>
        <Group gap="xs">
          <RouteFilterReset
            draft={textFilter.header.draft}
            onClearDraft={textFilter.header.onClearDraft}
          />
          <TableRefresh
            queryKey={
              listOptions(workspaceId, {
                page: shownPage,
                lifted: shownLifted,
                search: shownSearch,
              }).queryKey
            }
          />
        </Group>
      </Group>

      <QueryBoundary fallback={<TableSkeleton />} errorTitle={t(($) => $.suppressions.loadError)}>
        <SuppressionsTable
          workspaceId={workspaceId}
          page={shownPage}
          lifted={shownLifted}
          search={shownSearch}
          canManage={canManage}
          fetching={page !== shownPage || lifted !== shownLifted || search !== shownSearch}
          onPageChange={setPage}
          onLift={onLift}
          onCreate={openCreate}
        />
      </QueryBoundary>
      <Modal opened={createOpened} onClose={closeCreate} title={t(($) => $.suppressions.create)}>
        <SuppressionCreate
          workspaceId={workspaceId}
          onDone={() => {
            closeCreate()
            setPage(1) // newest is first (id desc), so jump to page 1 to show it
          }}
        />
      </Modal>
    </Stack>
  )
}

// The form always names its Channel, which the contract defaults to email when left out.
const suppressionCreate = zSiteCreateSuppressionInput.required({ channel: true })
type SuppressionValues = Required<SiteCreateSuppressionInput>
const blankSuppression: SuppressionValues = { channel: 'email', destination: '' }

// SuppressionCreate suppresses a destination on a Channel, sent as typed: the server trims it,
// and validates an address or normalizes a phone number (ADR 0206).
function SuppressionCreate({ workspaceId, onDone }: { workspaceId: string; onDone: () => void }) {
  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: blankSuppression,
    validators: { onChange: suppressionCreate },
    onSubmit: ({ value }) => save(value),
  })
  const mutation = useResourceMutation({
    mutation: siteSuppressionsCreateMutation(),
    errorTitle: t(($) => $.suppressions.createError),
    form,
    onDone,
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  function save(body: SuppressionValues) {
    mutation.mutate({ path: { workspaceId }, body })
  }
  const channel = useSelector(form.store, (state) => state.values.channel)
  const destination = destinationField[channel]

  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <Stack>
        {/* What a suppression does is the same on every Channel, so it is said once, above the
            fields: each field's hint is then a single line about its format, and the form keeps
            its height when the Channel changes. */}
        <Text size="sm" c="dimmed">
          {t(($) => $.suppressions.createDescription)}
        </Text>
        <form.AppField name="channel">
          {(field) => (
            <field.NativeSelectField
              label={t(($) => $.suppressions.channelLabel)}
              data={Object.entries(channelLabel).map(([value, label]) => ({
                value,
                label: label(t),
              }))}
            />
          )}
        </form.AppField>
        <form.AppField name="destination">
          {(field) => (
            <field.TextField
              label={destination.label(t)}
              description={destination.hint(t)}
              placeholder={destination.placeholder}
              type={destination.type}
              withAsterisk
              data-autofocus
            />
          )}
        </form.AppField>
        <Button type="submit" loading={mutation.isPending}>
          {t(($) => $.suppressions.create)}
        </Button>
      </Stack>
    </SaveForm>
  )
}
