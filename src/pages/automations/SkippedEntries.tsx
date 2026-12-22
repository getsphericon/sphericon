import { Stack } from '@mantine/core'
import { DataGrid } from '@mantine/data-grid'
import { useTranslation } from 'react-i18next'

import { ContactProfileLink } from '../../components/ContactProfileLink.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { getSiteSkippedEntriesListQueryOptions } from '../../generated/site-orval/site-automations/site-automations.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as skippedEntriesRoute } from '../../routes/workspaces/$workspaceId/automations_/$automationId/skipped-entries.tsx'
import { withPage } from '../../searchSchemas.ts'
import { contactProfile } from '../../utils/contactProfile.ts'
import { skippedEntriesListParams } from '../../utils/listParams.ts'

/**
 * The entries the automation's entry checks refused, newest first, each with its reason, optionally
 * of one contact, whose id is the grid's text search.
 */
export function SkippedEntriesPage() {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const { workspaceId, automationId } = skippedEntriesRoute.useParams()
  const search = skippedEntriesRoute.useSearch()
  const pageNavigate = skippedEntriesRoute.useNavigate()

  return (
    <Stack flex={1}>
      <PagedTable
        onPageChange={(next) => void pageNavigate({ search: withPage(next) })}
        options={getSiteSkippedEntriesListQueryOptions(
          workspaceId,
          automationId,
          skippedEntriesListParams(search),
        )}
        loadErrorTitle={t(($) => $.automations.skippedEntriesLoadError)}
        collection={t(($) => $.automations.skippedEntriesTitle)}
        search={search}
        pageHeader={{
          search: (
            <DataGrid.GlobalFilter
              placeholder={t(($) => $.automations.skippedEntriesContactFilter)}
            />
          ),
        }}
        empty={{ title: t(($) => $.automations.noSkippedEntries) }}
        rowClick={{ link: (record) => contactProfile(workspaceId, record.contactId) }}
        columns={[
          {
            accessorKey: 'contactId',
            header: t(($) => $.automations.skippedEntryContact),
            cell: ({ row: { original: record } }) => (
              <ContactProfileLink workspaceId={workspaceId} contactId={record.contactId}>
                {record.contactId}
              </ContactProfileLink>
            ),
          },
          {
            accessorKey: 'reason',
            header: t(($) => $.automations.skippedEntryReason),
            cell: ({ row: { original: record } }) =>
              t(($) => $.automations.skippedReason[record.reason]),
          },
          {
            accessorKey: 'occurredAt',
            header: t(($) => $.automations.skippedEntryOccurredAt),
            cell: ({ row: { original: record } }) => formatDateTime(record.occurredAt),
          },
        ]}
      />
    </Stack>
  )
}
