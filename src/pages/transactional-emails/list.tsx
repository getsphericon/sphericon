import { Badge, Group, Stack } from '@mantine/core'
import { DataGrid, selectFilterFn } from '@mantine/data-grid'
import type { TFunction } from 'i18next'
import { useTranslation } from 'react-i18next'

import { ContactProfileLink } from '../../components/ContactProfileLink.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { StatusIndicator } from '../../components/StatusIndicator.tsx'
import type { StatusType } from '../../components/StatusIndicator.tsx'
import { SiteTransactionalEmailDeliveryState as zSiteTransactionalEmailDeliveryState } from '../../generated/site-orval/forms.ts'
import type { SiteTransactionalEmailDeliveryState } from '../../generated/site-orval/models.ts'
import { getSiteTransactionalEmailsListQueryOptions } from '../../generated/site-orval/site-transactional-emails/site-transactional-emails.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as transactionalEmailsRoute } from '../../routes/workspaces/$workspaceId/transactional-emails/index.tsx'
import { withPage } from '../../searchSchemas.ts'
import { contactProfile } from '../../utils/contactProfile.ts'
import { transactionalEmailsListParams } from '../../utils/listParams.ts'

const DELIVERY_STATE_TYPES: Record<SiteTransactionalEmailDeliveryState, StatusType> = {
  pending: 'pending',
  sent: 'success',
  suppressed: 'stopped',
  failed: 'error',
  unconfirmed: 'warning',
}

function DeliveryStatus({
  t,
  deliveryState,
}: {
  t: TFunction
  deliveryState: SiteTransactionalEmailDeliveryState
}) {
  return (
    <StatusIndicator type={DELIVERY_STATE_TYPES[deliveryState]}>
      {t(($) => $.transactionalEmails.status[deliveryState])}
    </StatusIndicator>
  )
}

export function TransactionalEmailsListPage() {
  const { formatDateTime } = useFormat()
  const search = transactionalEmailsRoute.useSearch()
  const pageNavigate = transactionalEmailsRoute.useNavigate()
  const { t } = useTranslation()
  const { workspaceId } = transactionalEmailsRoute.useParams()

  return (
    <Stack flex={1}>
      <PagedTable
        onPageChange={(next) => void pageNavigate({ search: withPage(next) })}
        options={getSiteTransactionalEmailsListQueryOptions(
          workspaceId,
          transactionalEmailsListParams(search),
        )}
        rowClick={{ link: (record) => contactProfile(workspaceId, record.contactId) }}
        search={search}
        loadErrorTitle={t(($) => $.alerts.transactionalEmailsLoadErrorTitle)}
        collection={t(($) => $.transactionalEmails.title)}
        pageHeader={{
          description: 'transactionalEmails',
          search: <DataGrid.GlobalFilter placeholder={t(($) => $.contacts.searchPlaceholder)} />,
          toolbar: (
            <DataGrid.SelectFilter
              column="deliveryState"
              data={zSiteTransactionalEmailDeliveryState.options.map((value) => ({
                value,
                label: t(($) => $.transactionalEmails.status[value]),
              }))}
            />
          ),
        }}
        empty={{ title: t(($) => $.transactionalEmails.noRecords) }}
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
            accessorKey: 'deliveryState',
            header: t(($) => $.transactionalEmails.statusLabel),
            filterFn: selectFilterFn,
            cell: ({ row: { original: record } }) => (
              <Group gap="xs">
                <DeliveryStatus t={t} deliveryState={record.deliveryState} />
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
