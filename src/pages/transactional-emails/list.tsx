import { Badge, Button, Group, Stack } from '@mantine/core'
import { DataGrid, selectFilterFn } from '@mantine/data-grid'
import type { TFunction } from 'i18next'
import { useTranslation } from 'react-i18next'

import { ContactProfileLink } from '../../components/ContactProfileLink.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { useTableSearch } from '../../components/useTableSearch.tsx'
import type { SiteTransactionalEmailStatus } from '../../generated/site/types.gen.ts'
import { zSiteTransactionalEmailStatus } from '../../generated/site/zod.gen.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as transactionalEmailsRoute } from '../../routes/workspaces/$workspaceId/transactional-emails/index.tsx'
import { withPage } from '../../searchSchemas.ts'
import { columnFilters, filterValues } from '../../utils/columnFilters.ts'
import { contactProfile } from '../../utils/contactProfile.ts'
import { transactionalEmailsListQuery } from '../../utils/listQueries.ts'

const STATUS_COLORS: Record<SiteTransactionalEmailStatus, string> = {
  pending: 'yellow',
  sent: 'teal',
  suppressed: 'gray',
  failed: 'red',
}

function StatusBadge({ t, status }: { t: TFunction; status: SiteTransactionalEmailStatus }) {
  return (
    <Badge color={STATUS_COLORS[status]} variant="light">
      {t(($) => $.transactionalEmails.status[status])}
    </Badge>
  )
}

export function TransactionalEmailsListPage() {
  const { formatDateTime } = useFormat()
  const search = transactionalEmailsRoute.useSearch()
  const { destination, status } = search
  const pageNavigate = transactionalEmailsRoute.useNavigate()
  const { t } = useTranslation()
  const { workspaceId } = transactionalEmailsRoute.useParams()

  const changeFilter = (patch: Partial<ReturnType<typeof transactionalEmailsRoute.useSearch>>) =>
    void pageNavigate({
      search: (prev) => ({ ...prev, ...patch, page: 1 }),
      replace: true,
    })
  const textFilter = useTableSearch(
    destination,
    t(($) => $.contacts.searchPlaceholder),
    (value) => changeFilter({ destination: value }),
  )
  const clearFilters = () => {
    textFilter.header.onClearDraft()
    void pageNavigate({ search: {}, replace: true })
  }

  return (
    <Stack flex={1}>
      <PagedTable
        onPageChange={(next) => void pageNavigate({ search: withPage(next) })}
        options={transactionalEmailsListQuery(workspaceId, search)}
        rowClick={{ link: (record) => contactProfile(workspaceId, record.contactId) }}
        filters={{
          value: columnFilters({ status }),
          onChange: (next) =>
            changeFilter({
              status: zSiteTransactionalEmailStatus
                .optional()
                .catch(undefined)
                .parse(filterValues(next).status),
            }),
        }}
        loadErrorTitle={t(($) => $.alerts.transactionalEmailsLoadErrorTitle)}
        collection={t(($) => $.transactionalEmails.title)}
        pageHeader={{
          ...textFilter.header,
          toolbar: (
            <DataGrid.SelectFilter
              column="status"
              multiple={false}
              data={zSiteTransactionalEmailStatus.options.map((value) => ({
                value,
                label: t(($) => $.transactionalEmails.status[value]),
              }))}
            />
          ),
        }}
        empty={
          destination || status
            ? {
                title: t(($) => $.transactionalEmails.noMatches),
                action: (
                  <Button variant="default" onClick={clearFilters}>
                    {t(($) => $.table.clearFilter)}
                  </Button>
                ),
              }
            : { title: t(($) => $.transactionalEmails.noRecords) }
        }
        columns={[
          {
            accessorKey: 'destination',
            header: t(($) => $.transactionalEmails.destinationLabel),
            cell: ({ row: { original: record } }) => (
              <ContactProfileLink workspaceId={workspaceId} contactId={record.contactId}>
                {record.destination}
              </ContactProfileLink>
            ),
          },
          {
            accessorKey: 'status',
            header: t(($) => $.transactionalEmails.statusLabel),
            filterFn: selectFilterFn,
            cell: ({ row: { original: record } }) => (
              <Group gap="xs">
                <StatusBadge t={t} status={record.status} />
                {record.captured ? (
                  <Badge color="gray" variant="outline">
                    {t(($) => $.transactionalEmails.captured)}
                  </Badge>
                ) : null}
              </Group>
            ),
          },
          {
            accessorKey: 'error',
            header: t(($) => $.transactionalEmails.errorLabel),
            cell: ({ row: { original: record } }) => record.error ?? '',
          },
          {
            accessorKey: 'createdAt',
            header: t(($) => $.transactionalEmails.sentAtLabel),
            cell: ({ row: { original: record } }) => formatDateTime(record.createdAt),
          },
        ]}
      />
    </Stack>
  )
}
