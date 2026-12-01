import {
  EmptyState,
  Badge,
  Button,
  Group,
  Menu,
  Modal,
  NativeSelect,
  Stack,
  Switch,
  Text,
  TextInput,
} from '@mantine/core'
import { useForm } from '@mantine/form'
import { useDisclosure } from '@mantine/hooks'
import { IconLockOpen } from '@tabler/icons-react'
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
                    search: (prev) => ({ ...prev, search: undefined, page: undefined }),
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
              title: t(($) => $.suppressions.emailColumn),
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
  const { page = 1, lifted = false, search } = suppressionsRoute.useSearch()
  const navigate = suppressionsRoute.useNavigate()
  const setPage = (next: number) => void navigate({ search: withPage(next), viewTransition: false })
  // The table reads deferred copies, so while another page or the lifted list loads the table
  // it replaces stays up under its loader instead of falling back to the skeleton, and the
  // pager and the switch answer at once.
  const shownSearch = useDeferredValue(search)
  const textFilter = useTableSearch(
    search,
    t(($) => $.table.searchDestination),
    (value) =>
      void navigate({
        search: (prev) => ({ ...prev, search: value, page: undefined }),
        replace: true,
        viewTransition: false,
      }),
  )
  const shownPage = useDeferredValue(page)
  const shownLifted = useDeferredValue(lifted)
  const [createOpened, { open: openCreate, close: closeCreate }] = useDisclosure(false)
  const { data: workspace } = useQuery(workspaceOptions(workspaceId))
  const canManage = can(workspace, 'suppressions:manage')

  const form = useForm<Required<Pick<SiteCreateSuppressionInput, 'channel' | 'destination'>>>({
    initialValues: { channel: 'email', destination: '' },
  })

  const createMutation = useResourceMutation({
    mutation: siteSuppressionsCreateMutation(),
    errorTitle: t(($) => $.suppressions.createError),
    onDone: () => {
      form.reset()
      closeCreate()
      setPage(1) // newest is first (id desc), so jump to page 1 to show it
    },
  })

  const onLift = useDeleteResource({
    mutation: siteSuppressionsDeleteMutation(),
    workspaceId,
    errorTitle: t(($) => $.suppressions.liftError),
    title: t(($) => $.suppressions.liftConfirmTitle),
    consequence: t(($) => $.suppressions.liftConfirmDescription),
    confirmLabel: t(($) => $.suppressions.lift),
  })

  // One option per Channel, in the order a person reads them.
  const channelLabels: Record<SuppressionChannel, string> = {
    email: t(($) => $.suppressions.channelEmail),
    telegram: t(($) => $.suppressions.channelTelegram),
    sms: t(($) => $.suppressions.channelSms),
  }

  return (
    <Stack flex={1}>
      <PageHeader
        title={t(($) => $.suppressions.title)}
        add={
          canManage ? (
            <AddButton label={t(($) => $.suppressions.addSuppression)} onClick={openCreate} />
          ) : null
        }
      />

      <Group justify="space-between">
        <Group gap="xs">
          <Switch
            size="xs"
            label={t(($) => $.suppressions.showLifted)}
            checked={lifted}
            onChange={(event) => {
              const next = event.currentTarget.checked
              void navigate({
                search: (prev) => ({ ...prev, lifted: next || undefined, page: undefined }),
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
        <form
          onSubmit={form.onSubmit((values) =>
            createMutation.mutate({
              path: { workspaceId },
              body: { channel: values.channel, destination: values.destination.trim() },
            }),
          )}
        >
          <Stack>
            <NativeSelect
              label={t(($) => $.suppressions.channelLabel)}
              data={Object.entries(channelLabels).map(([value, label]) => ({ value, label }))}
              {...form.getInputProps('channel')}
            />
            <TextInput
              label={destinationField[form.values.channel].label(t)}
              description={destinationField[form.values.channel].hint(t)}
              placeholder={destinationField[form.values.channel].placeholder}
              type={destinationField[form.values.channel].type}
              required
              data-autofocus
              {...form.getInputProps('destination')}
            />
            <Button type="submit" loading={createMutation.isPending}>
              {t(($) => $.suppressions.create)}
            </Button>
          </Stack>
        </form>
      </Modal>
    </Stack>
  )
}
