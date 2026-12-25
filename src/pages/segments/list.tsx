import { Menu, Stack, Text, Tooltip } from '@mantine/core'
import { DataGrid } from '@mantine/data-grid'
import {
  IconArchive,
  IconArchiveOff,
  IconCopy,
  IconEye,
  IconMailbox,
  IconPencil,
} from '@tabler/icons-react'
import { linkOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../components/Icon.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { AddButtonLink, EmptyAddLink } from '../../components/PageHeader.tsx'
import { RelativeTime } from '../../components/RelativeTime.tsx'
import { AnchorLink, MenuItemLink } from '../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { RowLink } from '../../components/RowLink.tsx'
import { conditionText } from '../../components/segments/conditionText.ts'
import { SiteSegmentsSort } from '../../generated/site-orval/models.ts'
import type { SiteSegmentListItem, SortDirection } from '../../generated/site-orval/models.ts'
import {
  useSiteSegmentsArchive,
  useSiteSegmentsUnarchive,
  getSiteSegmentsListQueryOptions,
} from '../../generated/site-orval/site-segments/site-segments.ts'
import { useEventActionLabel } from '../../hooks/useEventActionLabel.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as newBroadcastRoute } from '../../routes/workspaces/$workspaceId/broadcasts/new.tsx'
import { Route as segmentsDuplicateRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/duplicate.tsx'
import { Route as segmentsEditRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/edit.tsx'
import { Route as segmentsDetailRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/index.tsx'
import { Route as segmentsRoute } from '../../routes/workspaces/$workspaceId/segments/index.tsx'
import { Route as segmentsCreateRoute } from '../../routes/workspaces/$workspaceId/segments/new.tsx'
import { withPage } from '../../searchSchemas.ts'
import { segmentsListParams } from '../../utils/listParams.ts'
import { SegmentCount } from './SegmentCount.tsx'

// The widest a Condition is shown in its row: the table shares its width by the texts, and a long
// Condition would take it from the names.
const CONDITION_WIDTH = 380

// The direction a column sorts in until the person turns it: by name A to Z, by the last change
// the newest first.
const defaultDirection = (column: SiteSegmentsSort) =>
  column === SiteSegmentsSort.name ? 'asc' : 'desc'

export function SegmentsListPage() {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { workspaceId } = segmentsRoute.useParams()
  const labelOf = useEventActionLabel()
  const { formatDay, formatNumber, formatMoney } = useFormat()
  const segmentDetail = (record: SiteSegmentListItem) =>
    linkOptions({ to: segmentsDetailRoute.to, params: { workspaceId, segmentId: record.id } })

  const archiveSegment = useSiteSegmentsArchive({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.segmentArchived)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.segmentArchiveErrorTitle),
        ),
    },
  })
  const restoreSegment = useSiteSegmentsUnarchive({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.segmentRestored)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.segmentRestoreErrorTitle),
        ),
    },
  })
  const listSearch = segmentsRoute.useSearch()
  const { sort, direction } = listSearch
  const routeNavigate = segmentsRoute.useNavigate()

  // A column picked anew starts in its own direction; the column already sorted by turns round. The
  // default order is the absent params, so the plain URL is the list, and a new order starts again
  // from the first page.
  const changeSort = (nextColumn: string, nextDirection: SortDirection) => {
    const nextSort =
      nextColumn === SiteSegmentsSort.name ? SiteSegmentsSort.name : SiteSegmentsSort.updatedAt
    const turned = nextSort === sort ? nextDirection : defaultDirection(nextSort)
    void routeNavigate({
      search: (prev) => ({
        ...prev,
        sort: nextSort === SiteSegmentsSort.updatedAt ? undefined : nextSort,
        direction: turned === defaultDirection(nextSort) ? undefined : turned,
        page: 1,
      }),
      replace: true,
    })
  }

  const empty = {
    title: t(($) => $.segments.noRecords),
    action: (
      <EmptyAddLink
        label={t(($) => $.segments.addSegment)}
        to={segmentsCreateRoute.to}
        resetScroll
        params={{ workspaceId }}
      />
    ),
  }

  return (
    <Stack flex={1}>
      <PagedTable
        onPageChange={(next) => void routeNavigate({ search: withPage(next) })}
        options={getSiteSegmentsListQueryOptions(workspaceId, segmentsListParams(listSearch))}
        search={listSearch}
        loadErrorTitle={t(($) => $.alerts.segmentLoadErrorTitle)}
        collection={t(($) => $.nav.segments)}
        pageHeader={{
          description: 'segments',
          search: <DataGrid.GlobalFilter placeholder={t(($) => $.table.searchName)} />,
          add: (
            <AddButtonLink
              label={t(($) => $.segments.addSegment)}
              to={segmentsCreateRoute.to}
              resetScroll
              params={{ workspaceId }}
            />
          ),
          toolbar: <DataGrid.ToggleFilter column="archived" />,
        }}
        empty={empty}
        columnVisibility={{ archived: false }}
        sort={{
          column: sort,
          direction: direction ?? defaultDirection(sort),
          onChange: changeSort,
        }}
        rowClick={{ link: segmentDetail }}
        columns={[
          {
            accessorKey: SiteSegmentsSort.name,
            header: t(($) => $.segments.nameLabel),
            enableSorting: true,
            cell: ({ row: { original: record } }) => (
              <RowLink link={segmentDetail(record)}>{record.name}</RowLink>
            ),
          },
          {
            // The Condition in words, on one line: the list's answer carries it, so it costs no
            // request. The whole of it shows on hover when the line is cut.
            id: 'condition',
            header: t(($) => $.segments.conditionLabel),
            cell: ({ row: { original: record } }) => {
              const text = conditionText(
                { t, labelOf, formatDay, formatNumber, formatMoney },
                record.condition,
              )
              return (
                <Tooltip label={text} multiline maw={360}>
                  <Text span inherit lineClamp={1} maw={CONDITION_WIDTH}>
                    {text}
                  </Text>
                </Tooltip>
              )
            },
          },
          {
            id: 'contacts',
            header: t(($) => $.segments.contactsColumn),
            meta: { align: 'end' },
            cell: ({ row: { original: record } }) => (
              <SegmentCount workspaceId={workspaceId} condition={record.condition} />
            ),
          },
          {
            // Its armed uses, which the tab lists; none is plain text, as there is nothing to open.
            id: 'uses',
            header: t(($) => $.segments.uses.title),
            meta: { align: 'end' },
            cell: ({ row: { original: record } }) =>
              record.uses === 0 ? (
                formatNumber(0)
              ) : (
                <AnchorLink
                  to={segmentsDetailRoute.to}
                  params={{ workspaceId, segmentId: record.id }}
                  search={{ tab: 'uses' }}
                >
                  {formatNumber(record.uses)}
                </AnchorLink>
              ),
          },
          {
            accessorKey: SiteSegmentsSort.updatedAt,
            header: t(($) => $.table.updated),
            enableSorting: true,
            cell: ({ row: { original: record } }) => <RelativeTime value={record.updatedAt} />,
          },
          {
            // Filters by, not shown: the grid's toggle chip lists the archived segments instead of
            // the kept ones (archivableSearch).
            id: 'archived',
            accessorFn: (record) => Boolean(record.archivedAt),
            header: t(($) => $.archive.archived),
            filterFn: 'equals',
          },
          {
            id: 'actions',
            header: t(($) => $.table.actions),
            meta: { type: 'actions' },
            cell: ({ row: { original: record } }) => (
              <RowActionsMenu>
                <MenuItemLink leftSection={<Icon icon={IconEye} />} {...segmentDetail(record)}>
                  {t(($) => $.actions.view)}
                </MenuItemLink>
                {record.archivedAt ? (
                  <Menu.Item
                    leftSection={<Icon icon={IconArchiveOff} />}
                    onClick={() => restoreSegment.mutate({ workspaceId, segmentId: record.id })}
                  >
                    {t(($) => $.actions.unarchive)}
                  </Menu.Item>
                ) : (
                  <>
                    <MenuItemLink
                      leftSection={<Icon icon={IconPencil} />}
                      to={segmentsEditRoute.to}
                      params={{ workspaceId, segmentId: record.id }}
                    >
                      {t(($) => $.actions.edit)}
                    </MenuItemLink>
                    <MenuItemLink
                      leftSection={<Icon icon={IconCopy} />}
                      to={segmentsDuplicateRoute.to}
                      params={{ workspaceId, segmentId: record.id }}
                    >
                      {t(($) => $.actions.duplicate)}
                    </MenuItemLink>
                    <Menu.Item
                      leftSection={<Icon icon={IconArchive} />}
                      onClick={() => archiveSegment.mutate({ workspaceId, segmentId: record.id })}
                    >
                      {t(($) => $.actions.archive)}
                    </Menu.Item>
                    <MenuItemLink
                      leftSection={<Icon icon={IconMailbox} />}
                      to={newBroadcastRoute.to}
                      params={{ workspaceId }}
                      search={{ segmentId: record.id }}
                    >
                      {t(($) => $.segments.createBroadcast)}
                    </MenuItemLink>
                  </>
                )}
              </RowActionsMenu>
            ),
          },
        ]}
      />
    </Stack>
  )
}
