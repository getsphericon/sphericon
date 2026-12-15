import { Button, EmptyState, Menu, Stack, Text, Tooltip } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconArchive, IconArchiveOff } from '@tabler/icons-react'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { startTransition } from 'react'
import { useTranslation } from 'react-i18next'

import { ContactCell } from '../../components/ContactCell.tsx'
import { ContactCsvExportModal } from '../../components/ContactCsvExportModal.tsx'
import { CountryFlag } from '../../components/CountryFlag.tsx'
import { CursorTable } from '../../components/CursorTable.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RelativeTime } from '../../components/RelativeTime.tsx'
import { ResourceActionsChevron } from '../../components/ResourceActionsChevron.tsx'
import { ResourceActionsMenu } from '../../components/ResourceActionsMenu.tsx'
import { useResourceKind } from '../../components/resourceKind.tsx'
import { EditLink } from '../../components/ResourceLinks.tsx'
import { PageSkeleton, TableSkeleton } from '../../components/Skeletons.tsx'
import { TableToolbarAction } from '../../components/TableRefresh.tsx'
import {
  siteSegmentContactsListInfiniteOptions,
  siteSegmentsArchiveMutation,
  siteSegmentsGetOptions,
  siteSegmentsUnarchiveMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteSegmentResource } from '../../generated/site/types.gen.ts'
import { useEventActionLabel } from '../../hooks/useEventActionLabel.ts'
import { useFormat, useTimeZone } from '../../hooks/useFormat.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as segmentsEditRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/edit.tsx'
import { Route as segmentsDetailRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/index.tsx'
import { contactProfile } from '../../utils/contactProfile.ts'
import { can } from '../../utils/permissions.ts'
import { workspaceOptions } from '../../utils/workspace.ts'
import { conditionText } from './conditionText.ts'
import { SegmentStatusLine } from './SegmentStatusLine.tsx'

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
  // Archive is undone by Restore, so it acts at once and is not red (ADR 0100); an archived
  // Segment is read-only, and Restore is the one action of its page (docs/standards/ui.md,
  // "Page header").
  const path = { workspaceId, id: segmentId }
  const archive = useResourceMutation({
    mutation: siteSegmentsArchiveMutation(),
    successMessage: t(($) => $.notifications.segmentArchived),
    errorTitle: t(($) => $.alerts.segmentArchiveErrorTitle),
  })
  const restore = useResourceMutation({
    mutation: siteSegmentsUnarchiveMutation(),
    successMessage: t(($) => $.notifications.segmentRestored),
    errorTitle: t(($) => $.alerts.segmentRestoreErrorTitle),
  })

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
      {/* The status line under the name, then the Condition in words, so the page says whom it
          holds without the editor; a long one is cut to two lines, and shows whole on hover. */}
      <Stack gap="xs">
        <PageHeader title={segmentQuery.data.name} kind={kind}>
          {segmentQuery.data.archivedAt ? (
            <ResourceActionsMenu label={t(($) => $.segments.actions)}>
              <Menu.Item
                leftSection={<IconArchiveOff size={16} />}
                disabled={restore.isPending}
                onClick={() => restore.mutate({ path })}
              >
                {t(($) => $.actions.unarchive)}
              </Menu.Item>
            </ResourceActionsMenu>
          ) : (
            <Button.Group>
              <EditLink target={{ to: segmentsEditRoute.to, params: { workspaceId, segmentId } }} />
              <ResourceActionsChevron label={t(($) => $.segments.actions)}>
                <Menu.Item
                  leftSection={<IconArchive size={16} />}
                  disabled={archive.isPending}
                  onClick={() => archive.mutate({ path })}
                >
                  {t(($) => $.actions.archive)}
                </Menu.Item>
              </ResourceActionsChevron>
            </Button.Group>
          )}
        </PageHeader>
        <SegmentStatusLine segment={segmentQuery.data} />
        <SegmentCondition condition={segmentQuery.data.condition} />
      </Stack>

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

function SegmentCondition({ condition }: { condition: SiteSegmentResource['condition'] }) {
  const { t } = useTranslation()
  const labelOf = useEventActionLabel()
  const { formatDay, formatNumber, formatMoney } = useFormat()
  const timeZone = useTimeZone()
  const text = conditionText(
    { t, labelOf, formatDay, formatNumber, formatMoney, timeZone },
    condition,
  )
  return (
    <Tooltip label={text} multiline maw={480}>
      <Text size="sm" lineClamp={2}>
        <Text span inherit c="dimmed">
          {t(($) => $.segments.conditionLabel)}:
        </Text>{' '}
        {text}
      </Text>
    </Tooltip>
  )
}

// The Contacts the Segment matches, read a page at a time by cursor: the first under the page's
// boundary, each next one beneath the rows already shown. The search is the contract's own, from
// the route's search: a change of it is a navigation, in a transition so the rows shown stay until
// the list for the new search has come.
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
  const navigate = useNavigate()
  const { search } = segmentsDetailRoute.useSearch()
  const options = {
    path: { workspaceId, segmentId },
    query: { limit: PAGE_SIZE, ...(search && { search }) },
  }

  return (
    <CursorTable
      options={siteSegmentContactsListInfiniteOptions(options)}
      loadMoreLabel={t(($) => $.segments.loadMoreContacts)}
      loadErrorTitle={t(($) => $.alerts.loadErrorTitle)}
      withTableBorder
      // Striped, so the eye keeps its row across the columns (docs/standards/ui.md).
      striped
      serverSearch={{
        term: search,
        onChange: (next) =>
          startTransition(() => {
            void navigate({ to: '.', search: (prev) => ({ ...prev, search: next }), replace: true })
          }),
      }}
      searchPlaceholder={t(($) => $.contacts.searchNameOrEmail)}
      switches={<Text fw={600}>{t(($) => $.segments.matchingContacts)}</Text>}
      rowClick={{ link: (record) => contactProfile(workspaceId, record.id) }}
      getRowId={(record) => record.id}
      emptyState={<EmptyState title={t(($) => $.segments.noMatchingContacts)} />}
      tableActions={
        onExport && (
          <TableToolbarAction label={t(($) => $.contactCsvExport.action)} onClick={onExport} />
        )
      }
      columns={[
        {
          accessorKey: 'email',
          header: t(($) => $.table.contact),
          cell: ({ row: { original: record } }) => (
            <ContactCell workspaceId={workspaceId} contact={record} />
          ),
        },
        {
          accessorKey: 'country',
          header: t(($) => $.table.country),
          // A flag: the header's width, not the grid's default.
          size: 100,
          cell: ({ row: { original: record } }) =>
            record.country ? <CountryFlag code={record.country} /> : '-',
        },
        {
          accessorKey: 'createdAt',
          header: t(($) => $.table.added),
          cell: ({ row: { original: record } }) => <RelativeTime value={record.createdAt} />,
        },
      ]}
    />
  )
}
