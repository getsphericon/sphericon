import { Badge, Group, Stack, Title } from '@mantine/core'
import type { TFunction } from 'i18next'
import { useTranslation } from 'react-i18next'

import { ContactProfileLink } from '../../components/ContactProfileLink.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { siteTransactionalEmailsListOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteTransactionalEmailStatus } from '../../generated/site/types.gen.ts'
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
  const { page } = transactionalEmailsRoute.useSearch()
  const pageNavigate = transactionalEmailsRoute.useNavigate()
  const { t } = useTranslation()
  const { workspaceId } = transactionalEmailsRoute.useParams()

  return (
    <Stack flex={1}>
      <Title order={1}>{t(($) => $.transactionalEmails.title)}</Title>

      <PagedTable
        page={page}
        onPageChange={(next) =>
          void pageNavigate({ search: withPage(next), viewTransition: false })
        }
        pageSize={20}
        options={(query) => siteTransactionalEmailsListOptions({ path: { workspaceId }, query })}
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
        empty={{ title: t(($) => $.transactionalEmails.noRecords) }}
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
