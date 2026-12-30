import { Group, Skeleton, Text } from '@mantine/core'
import { IconActivity, IconSettings } from '@tabler/icons-react'
import { linkOptions, Outlet } from '@tanstack/react-router'
import type { LinkOptions } from '@tanstack/react-router'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../../components/DataTable.tsx'
import { Icon } from '../../../components/Icon.tsx'
import { AddButtonLink } from '../../../components/PageHeader.tsx'
import { RelativeTime } from '../../../components/RelativeTime.tsx'
import { MenuItemLink } from '../../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../../components/RowActionsMenu.tsx'
import { RowLink } from '../../../components/RowLink.tsx'
import { StatusIndicator } from '../../../components/StatusIndicator.tsx'
import { useWebsiteActivity, websiteActivityOptions } from '../../../hooks/useWebsiteActivity.ts'
import { Route as liveEventsRoute } from '../../../routes/workspaces/$workspaceId/live-events.tsx'
import { Route as dataSourcesRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources.tsx'
import { Route as newSourceRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/new.tsx'
import { Route as mobileRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/mobile.tsx'
import { Route as websiteRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/website.tsx'
import { OwnSourceLogo } from './DataSourceLogo.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

// Settings → Data sources: where the data of the Workspace's own site and apps comes from. An outside
// service is among the Integrations (ADR 0422).
export function DataSourcesPage() {
  const { workspaceId } = dataSourcesRoute.useParams()
  const { t } = useTranslation()

  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={t(($) => $.settings.dataSources.title)}
      description="dataSources"
      renderAdd={() => (
        <AddButtonLink
          label={t(($) => $.settings.dataSources.add)}
          to={newSourceRoute.to}
          params={{ workspaceId }}
          search
        />
      )}
    >
      {(workspace) => (
        <>
          <DataSourcesTable workspaceId={workspace.id} />
          <Outlet />
        </>
      )}
    </SettingsFrame>
  )
}

interface DataSource {
  id: string
  name: string
  logo: ReactNode
  link: LinkOptions
  status: ReactNode
  lastActivity: ReactNode
  liveEventsSource?: string
}

// The height of a row's text, so a logo does not make the row taller.
const ROW_LOGO = 20

function DataSourcesTable({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const path = { workspaceId }
  const website: DataSource = {
    id: 'website',
    name: t(($) => $.settings.dataSources.website),
    logo: <OwnSourceLogo source="website" size={ROW_LOGO} />,
    link: linkOptions({ to: websiteRoute.to, params: path }),
    status: <WebsiteStatus workspaceId={workspaceId} />,
    lastActivity: <WebsiteLastActivity workspaceId={workspaceId} />,
    liveEventsSource: 'browser',
  }
  // Mobile apps send to the same collect endpoint as the browser tracker, and an event does not say
  // which of the two it came from, so the row has no activity of its own.
  const mobile: DataSource = {
    id: 'mobile',
    name: t(($) => $.settings.dataSources.mobileApp),
    logo: <OwnSourceLogo source="mobile" size={ROW_LOGO} />,
    link: linkOptions({ to: mobileRoute.to, params: path }),
    status: '-',
    lastActivity: '-',
  }
  return (
    <DataTable
      data={[website, mobile]}
      getRowId={(source) => source.id}
      rowClick={{ link: (source) => source.link }}
      refreshQueryKey={websiteActivityOptions(workspaceId).queryKey}
      columns={[
        {
          accessorKey: 'name',
          header: t(($) => $.settings.dataSources.columns.source),
          cell: ({ row: { original: source } }) => (
            <Group gap="xs" wrap="nowrap">
              {source.logo}
              <RowLink link={source.link}>{source.name}</RowLink>
            </Group>
          ),
        },
        {
          id: 'lastActivity',
          header: t(($) => $.settings.dataSources.lastActivity),
          cell: ({ row }): ReactNode => row.original.lastActivity,
        },
        {
          id: 'status',
          header: t(($) => $.settings.dataSources.columns.status),
          cell: ({ row }): ReactNode => row.original.status,
        },
        {
          id: 'actions',
          header: t(($) => $.table.actions),
          meta: { type: 'actions' },
          cell: ({ row: { original: source } }) => (
            <RowActionsMenu>
              <MenuItemLink {...source.link} leftSection={<Icon icon={IconSettings} />}>
                {t(($) => $.settings.dataSources.openSetup)}
              </MenuItemLink>
              {source.liveEventsSource && (
                <MenuItemLink
                  leftSection={<Icon icon={IconActivity} />}
                  to={liveEventsRoute.to}
                  params={path}
                  search={{ source: source.liveEventsSource }}
                >
                  {t(($) => $.liveEvents.title)}
                </MenuItemLink>
              )}
            </RowActionsMenu>
          ),
        },
      ]}
    />
  )
}

function WebsiteStatus({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const activity = useWebsiteActivity(workspaceId)
  if (activity.isPending) {
    return <Skeleton height={20} width={120} />
  }
  if (activity.isError) {
    return (
      <Text size="sm" c="dimmed">
        {t(($) => $.settings.installStatusUnavailable)}
      </Text>
    )
  }
  return activity.data.items.length > 0 ? (
    <StatusIndicator type="success">
      {t(($) => $.settings.dataSources.websiteReceiving)}
    </StatusIndicator>
  ) : (
    <StatusIndicator type="pending" details={[t(($) => $.settings.installStatusWaiting)]}>
      {t(($) => $.settings.dataSources.websiteQuiet)}
    </StatusIndicator>
  )
}

function WebsiteLastActivity({ workspaceId }: { workspaceId: string }) {
  const activity = useWebsiteActivity(workspaceId)
  const [latest] = activity.data?.items ?? []
  return latest ? <RelativeTime value={latest.receivedAt} /> : '-'
}
