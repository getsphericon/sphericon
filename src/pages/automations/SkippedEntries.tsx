import { Stack } from '@mantine/core'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { ContactProfileLink } from '../../components/ContactProfileLink.tsx'
import { FilterTextInput } from '../../components/FilterInputs.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { ButtonLink } from '../../components/RouterLink.tsx'
import { useTableSearch } from '../../components/useTableSearch.tsx'
import { siteSkippedEntriesListOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as skippedEntriesRoute } from '../../routes/workspaces/$workspaceId/automations/$automationId/skipped-entries.tsx'
import { Route as contactsDetailRoute } from '../../routes/workspaces/$workspaceId/contacts/$contactId/index.tsx'
import { withPage } from '../../searchSchemas.ts'

/** The link from an automation's report to the entries its entry checks refused. */
export function SkippedEntriesLink({
  workspaceId,
  automationId,
}: {
  workspaceId: string
  automationId: string
}) {
  const { t } = useTranslation()
  return (
    <ButtonLink
      variant="default"
      to={skippedEntriesRoute.to}
      params={{ workspaceId, automationId }}
    >
      {t(($) => $.automations.skippedEntriesTitle)}
    </ButtonLink>
  )
}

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
        search: (prev) => ({ ...prev, contactId: next, page: undefined }),
        replace: true,
      }),
  )

  return (
    <Stack flex={1}>
      <PagedTable
        search={search}
        onPageChange={(next) =>
          void pageNavigate({ search: withPage(next), viewTransition: false })
        }
        options={(shown, query) =>
          siteSkippedEntriesListOptions({
            path: { workspaceId, automationId },
            query: { ...query, ...(shown.contactId ? { contactId: shown.contactId } : {}) },
          })
        }
        loadErrorTitle={t(($) => $.automations.skippedEntriesLoadError)}
        collection={t(($) => $.automations.skippedEntriesTitle)}
        pageHeader={{
          draft: textFilter.header.draft,
          onClearDraft: textFilter.header.onClearDraft,
          search: <FilterTextInput {...textFilter.field} placeholder={contactFilter} />,
        }}
        // A contact that matches nothing is not an automation that skipped nobody: it offers to
        // clear the filter.
        empty={(shown) =>
          shown.contactId
            ? { ...textFilter.empty, title: t(($) => $.automations.noSkippedEntriesMatch) }
            : { title: t(($) => $.automations.noSkippedEntries) }
        }
        onRowClick={(record) =>
          void navigate({
            to: contactsDetailRoute.to,
            params: { workspaceId, contactId: record.contactId },
          })
        }
        columns={[
          {
            accessor: 'contactId',
            title: t(($) => $.automations.skippedEntryContact),
            render: (record) => (
              <ContactProfileLink workspaceId={workspaceId} contactId={record.contactId}>
                {record.contactId}
              </ContactProfileLink>
            ),
          },
          {
            accessor: 'reason',
            title: t(($) => $.automations.skippedEntryReason),
            render: (record) => t(($) => $.automations.skippedReason[record.reason]),
          },
          {
            accessor: 'occurredAt',
            title: t(($) => $.automations.skippedEntryOccurredAt),
            render: (record) => formatDateTime(record.occurredAt),
          },
        ]}
      />
    </Stack>
  )
}
