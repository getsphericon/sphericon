import { Group, Menu, Stack } from '@mantine/core'
import { IconArchive, IconArchiveOff, IconEye, IconPencil } from '@tabler/icons-react'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { ArchiveViewControl } from '../../components/ArchiveViewControl.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { AddButtonLink } from '../../components/PageHeader.tsx'
import { ButtonLink, MenuItemLink } from '../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { useTableSearch } from '../../components/useTableSearch.tsx'
import {
  siteSegmentsArchiveMutation,
  siteSegmentsListOptions,
  siteSegmentsUnarchiveMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteSegmentResource } from '../../generated/site/types.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as segmentsEditRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/edit.tsx'
import { Route as segmentsDetailRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/index.tsx'
import { Route as segmentsRoute } from '../../routes/workspaces/$workspaceId/segments/index.tsx'
import { Route as segmentsCreateRoute } from '../../routes/workspaces/$workspaceId/segments/new.tsx'
import { withPage } from '../../searchSchemas.ts'
import type { FieldColumn } from '../../utils/tableColumns.ts'

export function SegmentsListPage() {
  const { t } = useTranslation()
  const { workspaceId } = segmentsRoute.useParams()
  const navigate = useNavigate()

  const archiveSegment = useResourceMutation({
    mutation: siteSegmentsArchiveMutation(),
    successMessage: t(($) => $.notifications.segmentArchived),
    errorTitle: t(($) => $.alerts.segmentArchiveErrorTitle),
  })
  const restoreSegment = useResourceMutation({
    mutation: siteSegmentsUnarchiveMutation(),
    successMessage: t(($) => $.notifications.segmentRestored),
    errorTitle: t(($) => $.alerts.segmentRestoreErrorTitle),
  })
  const listSearch = segmentsRoute.useSearch()
  const { archived = false, search } = listSearch
  const routeNavigate = segmentsRoute.useNavigate()
  const textFilter = useTableSearch(
    search,
    t(($) => $.table.searchName),
    (value) =>
      void routeNavigate({
        search: (prev) => ({ ...prev, search: value, page: undefined }),
        replace: true,
        viewTransition: false,
      }),
  )

  const empty = (shown: typeof listSearch) => {
    if (shown.search) {
      return textFilter.empty
    }
    return shown.archived
      ? { title: t(($) => $.segments.noArchived) }
      : {
          title: t(($) => $.segments.noRecords),
          action: (
            <ButtonLink variant="default" to={segmentsCreateRoute.to} params={{ workspaceId }}>
              {t(($) => $.segments.addSegment)}
            </ButtonLink>
          ),
        }
  }

  return (
    <Stack flex={1}>
      <PagedTable
        search={listSearch}
        onPageChange={(next) =>
          void routeNavigate({ search: withPage(next), viewTransition: false })
        }
        options={(shown, query) =>
          siteSegmentsListOptions({
            path: { workspaceId },
            query: {
              ...query,
              ...(shown.search && { search: shown.search }),
              archived: shown.archived ?? false,
            },
          })
        }
        loadErrorTitle={t(($) => $.alerts.segmentLoadErrorTitle)}
        collection={t(($) => $.nav.segments)}
        pageHeader={{
          ...textFilter.header,
          add: (
            <AddButtonLink
              label={t(($) => $.segments.addSegment)}
              to={segmentsCreateRoute.to}
              params={{ workspaceId }}
            />
          ),
          view: (
            <ArchiveViewControl
              archived={archived}
              onChange={(next) =>
                void routeNavigate({
                  search: (prev) => ({ ...prev, archived: next || undefined, page: undefined }),
                  replace: true,
                  viewTransition: false,
                })
              }
            />
          ),
        }}
        empty={empty}
        onRowClick={(record) =>
          void navigate({
            to: segmentsDetailRoute.to,
            params: { workspaceId, segmentId: record.id },
          })
        }
        columns={[
          {
            accessor: 'name',
            title: t(($) => $.segments.nameLabel),
          } satisfies FieldColumn<SiteSegmentResource>,
          {
            accessor: 'actions',
            title: t(($) => $.table.actions),
            render: (record) => (
              <Group justify="flex-end">
                <RowActionsMenu>
                  <MenuItemLink
                    leftSection={<IconEye size={16} />}
                    to={segmentsDetailRoute.to}
                    params={{ workspaceId, segmentId: record.id }}
                  >
                    {t(($) => $.actions.view)}
                  </MenuItemLink>
                  {record.archivedAt ? (
                    <Menu.Item
                      leftSection={<IconArchiveOff size={16} />}
                      onClick={() =>
                        restoreSegment.mutate({ path: { workspaceId, id: record.id } })
                      }
                    >
                      {t(($) => $.actions.unarchive)}
                    </Menu.Item>
                  ) : (
                    <>
                      <MenuItemLink
                        leftSection={<IconPencil size={16} />}
                        to={segmentsEditRoute.to}
                        params={{ workspaceId, segmentId: record.id }}
                      >
                        {t(($) => $.actions.edit)}
                      </MenuItemLink>
                      <Menu.Item
                        leftSection={<IconArchive size={16} />}
                        onClick={() =>
                          archiveSegment.mutate({ path: { workspaceId, id: record.id } })
                        }
                      >
                        {t(($) => $.actions.archive)}
                      </Menu.Item>
                    </>
                  )}
                </RowActionsMenu>
              </Group>
            ),
          },
        ]}
      />
    </Stack>
  )
}
