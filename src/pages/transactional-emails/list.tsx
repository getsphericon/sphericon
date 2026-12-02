import { Badge, Button, Group, Stack } from '@mantine/core'
import type { TFunction } from 'i18next'
import { useTranslation } from 'react-i18next'

import { ContactProfileLink } from '../../components/ContactProfileLink.tsx'
import { FilterSelect } from '../../components/FilterInputs.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { ActiveTableFilters } from '../../components/TableFilters.tsx'
import { useTableSearch } from '../../components/useTableSearch.tsx'
import { siteTransactionalEmailsListOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteTransactionalEmailStatus } from '../../generated/site/types.gen.ts'
import { zSiteTransactionalEmailStatus } from '../../generated/site/zod.gen.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as contactRoute } from '../../routes/workspaces/$workspaceId/contacts/$contactId/index.tsx'
import { Route as transactionalEmailsRoute } from '../../routes/workspaces/$workspaceId/transactional-emails/index.tsx'
import { withPage } from '../../searchSchemas.ts'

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
      search: (prev) => ({ ...prev, ...patch, page: undefined }),
      replace: true,
      viewTransition: false,
    })
  const textFilter = useTableSearch(
    destination,
    t(($) => $.contacts.searchPlaceholder),
    (value) => changeFilter({ destination: value }),
  )
  const clearFilters = () => {
    textFilter.header.onClearDraft()
    void pageNavigate({ search: {}, replace: true, viewTransition: false })
  }

  return (
    <Stack flex={1}>
      <PagedTable
        search={search}
        onPageChange={(next) =>
          void pageNavigate({ search: withPage(next), viewTransition: false })
        }
        pageSize={20}
        options={(shown, query) =>
          siteTransactionalEmailsListOptions({
            path: { workspaceId },
            query: {
              ...query,
              ...(shown.destination && { destination: shown.destination }),
              ...(shown.status && { status: shown.status }),
            },
          })
        }
        onRowClick={(record) => {
          if (record.contactId) {
            void pageNavigate({
              to: contactRoute.to,
              params: { workspaceId, contactId: record.contactId },
            })
          }
        }}
        loadErrorTitle={t(($) => $.alerts.transactionalEmailsLoadErrorTitle)}
        collection={t(($) => $.transactionalEmails.title)}
        pageHeader={{
          ...textFilter.header,
          toolbar: status && (
            <ActiveTableFilters
              filters={[
                {
                  key: 'status',
                  label: t(($) => $.table.activeFilter, {
                    label: t(($) => $.transactionalEmails.statusLabel),
                    value: t(($) => $.transactionalEmails.status[status]),
                  }),
                  onRemove: () => changeFilter({ status: undefined }),
                },
              ]}
            />
          ),
        }}
        empty={(shown) =>
          shown.destination || shown.status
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
            accessor: 'destination',
            title: t(($) => $.transactionalEmails.destinationLabel),
            render: (record) => (
              <ContactProfileLink workspaceId={workspaceId} contactId={record.contactId}>
                {record.destination}
              </ContactProfileLink>
            ),
          },
          {
            accessor: 'status',
            filterButtonLabel: t(($) => $.transactionalEmails.statusLabel),
            filtering: Boolean(status),
            filter: (
              <FilterSelect
                comboboxProps={{ withinPortal: false }}
                clearable
                placeholder={t(($) => $.transactionalEmails.statusLabel)}
                value={status ?? null}
                data={zSiteTransactionalEmailStatus.options.map((value) => ({
                  value,
                  label: t(($) => $.transactionalEmails.status[value]),
                }))}
                onChange={(value) =>
                  changeFilter({
                    status: zSiteTransactionalEmailStatus.optional().catch(undefined).parse(value),
                  })
                }
              />
            ),
            title: t(($) => $.transactionalEmails.statusLabel),
            render: (record) => (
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
            accessor: 'error',
            title: t(($) => $.transactionalEmails.errorLabel),
            render: (record) => record.error ?? '',
          },
          {
            accessor: 'createdAt',
            title: t(($) => $.transactionalEmails.sentAtLabel),
            render: (record) => formatDateTime(record.createdAt),
          },
        ]}
      />
    </Stack>
  )
}
