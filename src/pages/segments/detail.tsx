import { Button, Group, Menu, Stack, Tabs } from '@mantine/core'
import { DataGrid, selectFilterFn } from '@mantine/data-grid'
import { useDisclosure } from '@mantine/hooks'
import { IconArchive, IconArchiveOff, IconCopy } from '@tabler/icons-react'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { ChannelFilter } from '../../components/ChannelFilter.tsx'
import { ContactCell } from '../../components/ContactCell.tsx'
import { ContactCsvExportModal } from '../../components/ContactCsvExportModal.tsx'
import { CountryFlag } from '../../components/CountryFlag.tsx'
import { Icon } from '../../components/Icon.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RelativeTime } from '../../components/RelativeTime.tsx'
import { ResourceActionsChevron } from '../../components/ResourceActionsChevron.tsx'
import { ResourceActionsMenu } from '../../components/ResourceActionsMenu.tsx'
import { EditLink } from '../../components/ResourceLinks.tsx'
import { AnchorLink, ButtonLink, MenuItemLink } from '../../components/RouterLink.tsx'
import { PageSkeleton, TableSkeleton } from '../../components/Skeletons.tsx'
import { StatusIndicator } from '../../components/StatusIndicator.tsx'
import { TableToolbarAction } from '../../components/TableRefresh.tsx'
import {
  getSiteSegmentsGetSuspenseQueryOptions,
  getSiteSegmentContactsListQueryOptions,
  useSiteSegmentsArchive,
  useSiteSegmentsUnarchive,
} from '../../generated/site-orval/site-segments/site-segments.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as newBroadcastRoute } from '../../routes/workspaces/$workspaceId/broadcasts/new.tsx'
import { Route as segmentsDuplicateRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/duplicate.tsx'
import { Route as segmentsEditRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/edit.tsx'
import {
  Route as segmentsDetailRoute,
  TABS,
} from '../../routes/workspaces/$workspaceId/segments/$segmentId/index.tsx'
import { Route as segmentsRoute } from '../../routes/workspaces/$workspaceId/segments/index.tsx'
import { withPage } from '../../searchSchemas.ts'
import { contactProfile } from '../../utils/contactProfile.ts'
import { contactsFilterQuery, segmentContactsListParams } from '../../utils/listParams.ts'
import { isOneOf } from '../../utils/oneOf.ts'
import { can } from '../../utils/permissions.ts'
import { workspaceOptions } from '../../utils/workspace.ts'
import { SegmentAds } from './SegmentAds.tsx'
import { SegmentErasure, SegmentErasureMenuItem } from './SegmentErasure.tsx'
import { SegmentOverview } from './SegmentOverview.tsx'
import { SegmentUses } from './SegmentUses.tsx'
import { SegmentVersions } from './SegmentVersions.tsx'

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
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { workspaceId, segmentId } = segmentsDetailRoute.useParams()
  const routeSearch = segmentsDetailRoute.useSearch()
  const { tab } = routeSearch
  const navigate = useNavigate()
  const { data: segment } = useSuspenseQuery(
    getSiteSegmentsGetSuspenseQueryOptions(workspaceId, segmentId),
  )
  const { data: workspace } = useQuery(workspaceOptions(workspaceId))
  const [exportOpened, { open: openExport, close: closeExport }] = useDisclosure(false)
  const [erasureOpened, { open: openErasure, close: closeErasure }] = useDisclosure(false)
  const canErase = can(workspace, 'contacts:erase')
  const erasurePath = { workspaceId, segmentId }
  // Archive is undone by Restore, so it acts at once and is not red (ADR 0100); an archived
  // Segment is read-only, and Restore is the one action of its page (docs/standards/ui.md,
  // "Page header").

  const archive = useSiteSegmentsArchive({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.segmentArchived)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.segmentArchiveErrorTitle),
        ),
    },
  })
  const restore = useSiteSegmentsUnarchive({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.segmentRestored)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.segmentRestoreErrorTitle),
        ),
    },
  })

  return (
    // It grows into the page's free height, so an empty list's state sits in the page's middle.
    <Stack flex={1}>
      <ContactCsvExportModal
        workspaceId={workspaceId}
        segmentId={segmentId}
        filter={contactsFilterQuery(routeSearch)}
        opened={exportOpened}
        onClose={closeExport}
      />
      <PageHeader
        title={segment.name}
        rightSection={
          segment.archivedAt ? (
            <StatusIndicator type="stopped">{t(($) => $.archive.archived)}</StatusIndicator>
          ) : null
        }
        description="segments"
        trail={
          <AnchorLink to={segmentsRoute.to} params={{ workspaceId }}>
            {t(($) => $.nav.segments)}
          </AnchorLink>
        }
      >
        {segment.archivedAt ? (
          <ResourceActionsMenu label={t(($) => $.segments.actions)}>
            <Menu.Item
              leftSection={<Icon icon={IconArchiveOff} />}
              disabled={restore.isPending}
              onClick={() => restore.mutate({ workspaceId, segmentId })}
            >
              {t(($) => $.actions.unarchive)}
            </Menu.Item>
          </ResourceActionsMenu>
        ) : (
          <Group gap="xs">
            <ButtonLink to={newBroadcastRoute.to} params={{ workspaceId }} search={{ segmentId }}>
              {t(($) => $.segments.createBroadcast)}
            </ButtonLink>
            <Button.Group>
              <EditLink target={{ to: segmentsEditRoute.to, params: { workspaceId, segmentId } }} />
              <ResourceActionsChevron label={t(($) => $.segments.actions)}>
                <MenuItemLink
                  leftSection={<Icon icon={IconCopy} />}
                  to={segmentsDuplicateRoute.to}
                  params={{ workspaceId, segmentId }}
                >
                  {t(($) => $.actions.duplicate)}
                </MenuItemLink>
                <Menu.Item
                  leftSection={<Icon icon={IconArchive} />}
                  disabled={archive.isPending}
                  onClick={() => archive.mutate({ workspaceId, segmentId })}
                >
                  {t(($) => $.actions.archive)}
                </Menu.Item>
                {canErase && <SegmentErasureMenuItem path={erasurePath} onClick={openErasure} />}
              </ResourceActionsChevron>
            </Button.Group>
          </Group>
        )}
      </PageHeader>

      {canErase && (
        <QueryBoundary fallback={null} errorTitle={t(($) => $.segments.erasureStatusError)}>
          <SegmentErasure
            path={erasurePath}
            name={segment.name}
            opened={erasureOpened}
            onClose={closeErasure}
          />
        </QueryBoundary>
      )}

      {/* What the Segment is first, then its lists, one at a time: whom it matches, what uses it,
          its versions and its Ad audiences. */}
      <Tabs
        value={tab}
        // A new tab leaves the other tabs' search and pages out of the URL.
        onChange={(next) => {
          if (isOneOf(TABS, next)) {
            void navigate({ to: '.', search: { tab: next }, replace: true })
          }
        }}
        keepMounted={false}
      >
        <Tabs.List>
          <Tabs.Tab value="overview">{t(($) => $.segments.overview.title)}</Tabs.Tab>
          <Tabs.Tab value="contacts">{t(($) => $.segments.matchingContacts)}</Tabs.Tab>
          <Tabs.Tab value="uses">{t(($) => $.segments.uses.title)}</Tabs.Tab>
          <Tabs.Tab value="versions">{t(($) => $.segments.versions.title)}</Tabs.Tab>
          <Tabs.Tab value="ads">{t(($) => $.adAudiences.tab)}</Tabs.Tab>
        </Tabs.List>
        <Tabs.Panel value="overview" pt="md">
          <SegmentOverview workspaceId={workspaceId} segment={segment} />
        </Tabs.Panel>
        <Tabs.Panel value="contacts" pt="md">
          <QueryBoundary
            fallback={<TableSkeleton />}
            errorTitle={t(($) => $.alerts.loadErrorTitle)}
          >
            <SegmentContacts
              workspaceId={workspaceId}
              segmentId={segmentId}
              onExport={can(workspace, 'contacts:export') ? openExport : undefined}
            />
          </QueryBoundary>
        </Tabs.Panel>
        <Tabs.Panel value="uses" pt="md">
          <QueryBoundary
            fallback={<TableSkeleton />}
            errorTitle={t(($) => $.alerts.loadErrorTitle)}
          >
            <SegmentUses workspaceId={workspaceId} segmentId={segmentId} latest={segment.version} />
          </QueryBoundary>
        </Tabs.Panel>
        <Tabs.Panel value="versions" pt="md">
          <QueryBoundary
            fallback={<TableSkeleton />}
            errorTitle={t(($) => $.alerts.loadErrorTitle)}
          >
            <SegmentVersions
              workspaceId={workspaceId}
              segmentId={segmentId}
              latest={segment.version}
            />
          </QueryBoundary>
        </Tabs.Panel>
        <Tabs.Panel value="ads" pt="md">
          <QueryBoundary
            fallback={<TableSkeleton />}
            errorTitle={t(($) => $.alerts.loadErrorTitle)}
          >
            <SegmentAds
              workspace={workspace}
              segment={{
                workspaceId,
                segmentId,
                version: segment.version,
                archived: Boolean(segment.archivedAt),
              }}
            />
          </QueryBoundary>
        </Tabs.Panel>
      </Tabs>
    </Stack>
  )
}

// The Contacts the Segment matches, a numbered page at a time, ascending by id, with the Segment's
// member count as the total (ADR 0342). The page and the search are the route's, which preloads
// the list. Membership is live, so a Contact that joins or leaves while the pages are read can
// shift a page; the CSV export is the stable full read.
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
  const search = segmentsDetailRoute.useSearch()

  return (
    <PagedTable
      onPageChange={(next) => void navigate({ to: '.', search: withPage(next) })}
      options={getSiteSegmentContactsListQueryOptions(
        workspaceId,
        segmentId,
        segmentContactsListParams(search),
      )}
      search={search}
      searchField={
        <>
          <DataGrid.GlobalFilter placeholder={t(($) => $.contacts.searchNameOrEmail)} />
          <ChannelFilter channel={search.channel} states={search.channelState ?? []} />
        </>
      }
      columnVisibility={{ channel: false, channelState: false }}
      loadErrorTitle={t(($) => $.alerts.loadErrorTitle)}
      collection={t(($) => $.segments.matchingContacts)}
      empty={{ title: t(($) => $.segments.noMatchingContacts) }}
      rowClick={{ link: (record) => contactProfile(workspaceId, record.id) }}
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
        {
          id: 'channel',
          accessorFn: () => undefined,
          header: t(($) => $.contacts.channelFilter.channel),
          filterFn: selectFilterFn,
        },
        {
          id: 'channelState',
          accessorFn: () => undefined,
          header: t(($) => $.contacts.channelFilter.state),
          filterFn: selectFilterFn,
        },
      ]}
    />
  )
}
