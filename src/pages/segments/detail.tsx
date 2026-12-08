import { EmptyState, Group, Stack, Text } from '@mantine/core'
import { DataGrid } from '@mantine/data-grid'
import { useDisclosure } from '@mantine/hooks'
import { IconDownload } from '@tabler/icons-react'
import { useQuery, useSuspenseInfiniteQuery, useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { ContactCsvExportModal } from '../../components/ContactCsvExportModal.tsx'
import { ContactProfileLink } from '../../components/ContactProfileLink.tsx'
import { DataTable } from '../../components/DataTable.tsx'
import { LoadMore } from '../../components/LoadMore.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RemoteAvatar } from '../../components/RemoteAvatar.tsx'
import { useResourceKind } from '../../components/resourceKind.tsx'
import { EditLink } from '../../components/ResourceLinks.tsx'
import { PageSkeleton, TableSkeleton } from '../../components/Skeletons.tsx'
import { TableRefresh, TableToolbarAction } from '../../components/TableRefresh.tsx'
import { useRouteGridQuery } from '../../components/useGridQuery.ts'
import {
  siteSegmentContactsListInfiniteOptions,
  siteSegmentsGetOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteContactResource } from '../../generated/site/types.gen.ts'
import { Route as segmentsEditRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/edit.tsx'
import { Route as segmentsDetailRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/index.tsx'
import { contactIdentifier, contactName } from '../../utils/contactName.ts'
import { contactProfile } from '../../utils/contactProfile.ts'
import { can } from '../../utils/permissions.ts'
import { suspenseInfinite } from '../../utils/suspenseInfinite.ts'
import { workspaceOptions } from '../../utils/workspace.ts'

const PAGE_SIZE = 25

export function SegmentDetailPage() {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<PageSkeleton />}
      errorTitle={t(($) => $.alerts.segmentLoadErrorTitle)}
    >
      <SegmentDetail />
    </QueryBoundary>
  )
}

function SegmentDetail() {
  const { t } = useTranslation()
  const { workspaceId, segmentId } = segmentsDetailRoute.useParams()
  const { search } = segmentsDetailRoute.useSearch()
  const segmentQuery = useSuspenseQuery(
    siteSegmentsGetOptions({ path: { workspaceId, id: segmentId } }),
  )
  const { data: workspace } = useQuery(workspaceOptions(workspaceId))
  const [exportOpened, { open: openExport, close: closeExport }] = useDisclosure(false)
  const kind = useResourceKind('segment')

  return (
    // It grows into the page's free height, so an empty list's state sits in the page's middle.
    <Stack flex={1}>
      <ContactCsvExportModal
        workspaceId={workspaceId}
        segmentId={segmentId}
        filter={search ? { search } : {}}
        opened={exportOpened}
        onClose={closeExport}
      />
      <PageHeader title={segmentQuery.data.name} kind={kind}>
        {segmentQuery.data.archivedAt ? null : (
          <EditLink target={{ to: segmentsEditRoute.to, params: { workspaceId, segmentId } }} />
        )}
      </PageHeader>

      <QueryBoundary fallback={<TableSkeleton />} errorTitle={t(($) => $.alerts.loadErrorTitle)}>
        <SegmentContacts
          workspaceId={workspaceId}
          segmentId={segmentId}
          onExport={can(workspace, 'contacts:export') ? openExport : undefined}
        />
      </QueryBoundary>
    </Stack>
  )
}

function contactsOptions(workspaceId: string, segmentId: string, search?: string) {
  const options = {
    path: { workspaceId, segmentId },
    query: { limit: PAGE_SIZE, ...(search && { search }) },
  }
  return suspenseInfinite(siteSegmentContactsListInfiniteOptions(options))
}

// The Contacts the Segment matches, read a page at a time by cursor: the first under the page's
// boundary, each next one beneath the rows already shown.
function SegmentContacts({
  workspaceId,
  segmentId,
  onExport,
}: {
  workspaceId: string
  segmentId: string
  onExport: (() => void) | undefined
}) {
  const { t } = useTranslation()
  const grid = useRouteGridQuery(segmentsDetailRoute.useSearch())
  const options = contactsOptions(workspaceId, segmentId, grid.query.search)
  const query = useSuspenseInfiniteQuery({
    ...options,
    // The empty cursor is the first Contact.
    initialPageParam: '',
    getNextPageParam: (page) => page.nextCursor ?? undefined,
  })
  const records = query.data.pages.flatMap((page) => page.items)

  return (
    <Stack>
      <DataTable<SiteContactResource>
        withTableBorder
        // Striped, so the eye keeps its row across the columns (docs/standards/ui.md).
        striped
        rowClick={{ link: (record) => contactProfile(workspaceId, record.id) }}
        options={grid.options}
        data={records}
        emptyState={
          <EmptyState
            title={
              grid.query.search
                ? t(($) => $.table.noSearchResults)
                : t(($) => $.segments.noMatchingContacts)
            }
          />
        }
        columns={[
          {
            accessorKey: 'email',
            header: t(($) => $.table.email),
            cell: ({ row: { original: record } }) => (
              <Group gap="sm" wrap="nowrap">
                <RemoteAvatar size="sm" name={contactName(record)} url={record.avatar} />
                <Text size="sm">
                  <ContactProfileLink workspaceId={workspaceId} contactId={record.id}>
                    {contactIdentifier(record) ?? record.id}
                  </ContactProfileLink>
                </Text>
              </Group>
            ),
          },
          {
            accessorKey: 'firstName',
            header: t(($) => $.table.firstName),
          },
          {
            accessorKey: 'lastName',
            header: t(($) => $.table.lastName),
          },
        ]}
      >
        <DataGrid.Toolbar>
          <Text fw={600}>{t(($) => $.segments.matchingContacts)}</Text>
          <DataGrid.GlobalFilter placeholder={t(($) => $.contacts.searchNameOrEmail)} />
          <div data-toolbar-spacer />
          {onExport && (
            <TableToolbarAction
              label={t(($) => $.contactCsvExport.action)}
              icon={<IconDownload size={16} />}
              onClick={onExport}
              size="grid-toolbar"
            />
          )}
          <TableRefresh size="grid-toolbar" queryKey={options.queryKey} />
        </DataGrid.Toolbar>
      </DataTable>
      <LoadMore
        query={query}
        label={t(($) => $.segments.loadMoreContacts)}
        errorTitle={t(($) => $.alerts.loadErrorTitle)}
      />
    </Stack>
  )
}
