import { Menu, Stack, Text, Tooltip } from '@mantine/core'
import { DataGrid } from '@mantine/data-grid'
import { IconArchive, IconArchiveOff, IconCopy, IconEye, IconPencil } from '@tabler/icons-react'
import { linkOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../components/Icon.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { AddButtonLink, EmptyAddLink } from '../../components/PageHeader.tsx'
import { RelativeTime } from '../../components/RelativeTime.tsx'
import { MenuItemLink } from '../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { RowLink } from '../../components/RowLink.tsx'
import { conditionSubjects } from '../../components/segments/conditionSubjects.ts'
import type { SiteSegmentResource } from '../../generated/site-orval/models.ts'
import {
  useSiteSegmentsArchive,
  useSiteSegmentsUnarchive,
  getSiteSegmentsListQueryOptions,
} from '../../generated/site-orval/site-segments/site-segments.ts'
import { useEventActionLabel } from '../../hooks/useEventActionLabel.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as segmentsDuplicateRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/duplicate.tsx'
import { Route as segmentsEditRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/edit.tsx'
import { Route as segmentsDetailRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/index.tsx'
import { Route as segmentsRoute } from '../../routes/workspaces/$workspaceId/segments/index.tsx'
import { Route as segmentsCreateRoute } from '../../routes/workspaces/$workspaceId/segments/new.tsx'
import { withPage } from '../../searchSchemas.ts'
import { segmentsListParams } from '../../utils/listParams.ts'

export function SegmentsListPage() {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { workspaceId } = segmentsRoute.useParams()
  const labelOf = useEventActionLabel()
  const segmentDetail = (record: SiteSegmentResource) =>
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
  const routeNavigate = segmentsRoute.useNavigate()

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
        rowClick={{ link: segmentDetail }}
        columns={[
          {
            accessorKey: 'name',
            header: t(($) => $.segments.nameLabel),
            cell: ({ row: { original: record } }) => (
              <RowLink link={segmentDetail(record)}>{record.name}</RowLink>
            ),
          },
          {
            // What the Condition tests, without how: the list's answer carries the Condition, so
            // it costs no request. The whole of it shows on hover when the line is cut.
            id: 'condition',
            header: t(($) => $.segments.conditionLabel),
            cell: ({ row: { original: record } }) => {
              const subjects = conditionSubjects(t, labelOf, record.condition)
              const text =
                subjects.length === 0
                  ? t(($) => $.segments.matchesEveryContact)
                  : subjects.join(' · ')
              return (
                <Tooltip label={text} multiline maw={360}>
                  <Text span inherit lineClamp={1}>
                    {text}
                  </Text>
                </Tooltip>
              )
            },
          },
          {
            accessorKey: 'updatedAt',
            header: t(($) => $.table.updated),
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
