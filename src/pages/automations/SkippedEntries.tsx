import { Stack } from '@mantine/core'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { ContactProfileLink } from '../../components/ContactProfileLink.tsx'
import { FilterTextInput } from '../../components/FilterInputs.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { useTableSearch } from '../../components/useTableSearch.tsx'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as skippedEntriesRoute } from '../../routes/workspaces/$workspaceId/automations/$automationId/skipped-entries.tsx'
import { withPage } from '../../searchSchemas.ts'
import { contactProfile } from '../../utils/contactProfile.ts'
import { skippedEntriesListQuery } from '../../utils/listQueries.ts'

/**
 * The entries the automation's entry checks refused, newest first, each with its reason, optionally
 * of one contact, whose id the route's search keeps.
 */
export function SkippedEntriesPage() {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const { workspaceId, automationId } = skippedEntriesRoute.useParams()
  const search = skippedEntriesRoute.useSearch()
  const { contactId } = search
  const pageNavigate = skippedEntriesRoute.useNavigate()
  const navigate = useNavigate({ from: skippedEntriesRoute.fullPath })
  const contactFilter = t(($) => $.automations.skippedEntriesContactFilter)
  // A filter starts again from the first page.
  const textFilter = useTableSearch(
    contactId,
    contactFilter,
    (next) =>
      void navigate({
        search: (prev) => ({ ...prev, contactId: next, page: 1 }),
        replace: true,
      }),
  )

  return (
    <Stack flex={1}>
      <PagedTable
        onPageChange={(next) => void pageNavigate({ search: withPage(next) })}
        options={skippedEntriesListQuery(workspaceId, automationId, search)}
        loadErrorTitle={t(($) => $.automations.skippedEntriesLoadError)}
        collection={t(($) => $.automations.skippedEntriesTitle)}
        pageHeader={{
          draft: textFilter.header.draft,
          onClearDraft: textFilter.header.onClearDraft,
          search: <FilterTextInput {...textFilter.field} placeholder={contactFilter} />,
        }}
        // A contact that matches nothing is not an automation that skipped nobody: it offers to
        // clear the filter.
        empty={
          contactId
            ? { ...textFilter.empty, title: t(($) => $.automations.noSkippedEntriesMatch) }
            : { title: t(($) => $.automations.noSkippedEntries) }
        }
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
