import { Badge, EmptyState, Group, Text } from '@mantine/core'
import { IconEye, IconPlug, IconPlus } from '@tabler/icons-react'
import { useSuspenseQueries } from '@tanstack/react-query'
import { linkOptions, Outlet } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../../components/DataTable.tsx'
import { Icon } from '../../../components/Icon.tsx'
import { AddButtonLink, EmptyAddLink } from '../../../components/PageHeader.tsx'
import { ProviderLogo } from '../../../components/ProviderLogo.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { MenuItemLink } from '../../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../../components/RowActionsMenu.tsx'
import { RowLink } from '../../../components/RowLink.tsx'
import { providerGroups } from '../../../components/sending-setup/providerGroups.ts'
import type { ProviderGroup } from '../../../components/sending-setup/providerGroups.ts'
import { SendingProviderLogo } from '../../../components/sending-setup/ProviderHeader.tsx'
import { useChannelLabels } from '../../../components/sending-setup/useChannelLabels.ts'
import { TableSkeleton } from '../../../components/Skeletons.tsx'
import { StatusIndicator } from '../../../components/StatusIndicator.tsx'
import type { SiteWorkspaceResource } from '../../../generated/site-orval/models.ts'
import {
  getSiteConnectionsListSuspenseQueryOptions,
  getSiteConnectionsCatalogSuspenseQueryOptions,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { getSiteIntegrationsListSuspenseQueryOptions } from '../../../generated/site-orval/site-integrations/site-integrations.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { Route as newRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers/new.tsx'
import { Route as providerRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId.tsx'
import { Route as newAccountRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/new.tsx'
import { formatList } from '../../../utils/list.ts'
import { can } from '../../../utils/permissions.ts'
import { SettingsFrame } from './SettingsFrame.tsx'

// Settings → Sending providers: one row per Provider the Workspace sends through (ADR 0319), and the
// catalog Add provider opens.
export function SendingProvidersPage() {
  const { workspaceId } = Route.useParams()
  const { t } = useTranslation()
  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={t(($) => $.settings.sendingProviders.title)}
      description="sendingProviders"
      renderAdd={(workspace) =>
        can(workspace, 'integrations:manage') && (
          <AddButtonLink
            label={t(($) => $.settings.sendingProviders.addProvider)}
            to={newRoute.to}
            params={{ workspaceId }}
            search
          />
        )
      }
    >
      {(workspace) => (
        <>
          <QueryBoundary
            fallback={<TableSkeleton />}
            errorTitle={t(($) => $.settings.integrations.loadError)}
          >
            <ProvidersTable workspace={workspace} />
          </QueryBoundary>
          <Outlet />
        </>
      )}
    </SettingsFrame>
  )
}

// The height of a row's text, so a logo does not make the row taller.
const ROW_LOGO = 20

function ProvidersTable({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  const channelLabels = useChannelLabels()
  const workspaceId = workspace.id

  const sendersOptions = getSiteIntegrationsListSuspenseQueryOptions(workspaceId)
  const [{ data: connections }, { data: catalog }, { data: senders }] = useSuspenseQueries({
    queries: [
      getSiteConnectionsListSuspenseQueryOptions(workspaceId),
      getSiteConnectionsCatalogSuspenseQueryOptions(workspaceId),
      sendersOptions,
    ],
  })
  const canManage = can(workspace, 'integrations:manage')
  const groups = providerGroups(connections, catalog, senders)
  const link = (group: ProviderGroup) =>
    linkOptions({ to: providerRoute.to, params: { workspaceId, providerId: group.providerId } })
  return (
    <DataTable
      data={groups}
      getRowId={(group) => group.providerId}
      rowClick={{ link }}
      refreshQueryKey={sendersOptions.queryKey}
      refreshAlsoQueryKeys={[
        getSiteConnectionsListSuspenseQueryOptions(workspaceId).queryKey,
        getSiteConnectionsCatalogSuspenseQueryOptions(workspaceId).queryKey,
      ]}
      emptyState={
        <EmptyState title={t(($) => $.settings.sendingProviders.empty)}>
          {canManage && (
            <EmptyState.Actions>
              <EmptyAddLink
                label={t(($) => $.settings.sendingProviders.addProvider)}
                to={newRoute.to}
                params={{ workspaceId }}
                search
              />
            </EmptyState.Actions>
          )}
        </EmptyState>
      }
      columns={[
        {
          id: 'name',
          header: t(($) => $.settings.sendingProviders.columns.provider),
          accessorFn: (group) => group.name,
          cell: ({ row: { original: group } }) => (
            <Group gap="xs" wrap="nowrap">
              <ProviderMark workspaceId={workspaceId} group={group} />
              <Group gap="xs">
                <RowLink link={link(group)}>{group.name}</RowLink>
                {group.builtIn && (
                  <Badge variant="light" color="gray" size="xs">
                    {t(($) => $.settings.sendingProviders.builtIn)}
                  </Badge>
                )}
              </Group>
            </Group>
          ),
        },
        {
          id: 'channels',
          header: t(($) => $.settings.sendingProviders.channels),
          accessorFn: (group) =>
            formatList(group.channels.map((channel) => channelLabels[channel])),
        },
        {
          id: 'accounts',
          header: t(($) => $.settings.sendingProviders.accounts),
          cell: ({ row: { original: group } }) =>
            group.builtIn ? (
              '-'
            ) : (
              <>
                <Text size="sm">{group.accounts.length}</Text>
                {group.paused > 0 && (
                  <Text size="xs" c="dimmed">
                    {t(($) => $.settings.sendingProviders.pausedCount, { count: group.paused })}
                  </Text>
                )}
              </>
            ),
        },
        {
          id: 'senders',
          header: t(($) => $.settings.sendingProviders.senders),
          accessorFn: (group) => group.senders.length,
        },
        {
          id: 'status',
          header: t(($) => $.settings.sendingProviders.columns.status),
          cell: ({ row: { original: group } }) => <GroupStatus group={group} />,
        },
        {
          id: 'actions',
          header: t(($) => $.table.actions),
          meta: { type: 'actions' },
          cell: ({ row: { original: group } }) => (
            <RowActionsMenu>
              <MenuItemLink {...link(group)} leftSection={<Icon icon={IconEye} />}>
                {t(($) => $.settings.sendingProviders.open)}
              </MenuItemLink>
              {canManage && !group.builtIn && (
                <MenuItemLink
                  leftSection={<Icon icon={IconPlus} />}
                  to={newAccountRoute.to}
                  params={{ workspaceId, providerId: group.providerId }}
                >
                  {t(($) => $.settings.sendingProviders.addNoun, {
                    noun:
                      group.provider?.accountNoun ??
                      t(($) => $.settings.sendingProviders.accountNoun),
                  })}
                </MenuItemLink>
              )}
            </RowActionsMenu>
          ),
        },
      ]}
    />
  )
}

function ProviderMark({ workspaceId, group }: { workspaceId: string; group: ProviderGroup }) {
  return group.provider ? (
    <SendingProviderLogo provider={group.provider} workspaceId={workspaceId} size={ROW_LOGO} />
  ) : (
    <ProviderLogo
      entry={undefined}
      workspaceId={workspaceId}
      fallbackIcon={IconPlug}
      size={ROW_LOGO}
    />
  )
}

// The row's one status: paused when every account is, how many need attention when some do, as the
// server reports them (ADR 0305), and otherwise fine. A Built-in provider is on once it has a sender.
function GroupStatus({ group }: { group: ProviderGroup }) {
  const { t } = useTranslation()
  if (group.builtIn) {
    return group.senders.length > 0 ? (
      <StatusIndicator type="success">
        {t(($) => $.settings.sendingProviders.status.on)}
      </StatusIndicator>
    ) : (
      <StatusIndicator type="stopped">
        {t(($) => $.settings.sendingProviders.status.off)}
      </StatusIndicator>
    )
  }
  if (group.accounts.length > 0 && group.paused === group.accounts.length) {
    return (
      <StatusIndicator type="stopped">{t(($) => $.settings.connections.paused)}</StatusIndicator>
    )
  }
  if (group.attention > 0) {
    return (
      <StatusIndicator type="warning">
        {t(($) => $.settings.sendingProviders.status.attention, { count: group.attention })}
      </StatusIndicator>
    )
  }
  return (
    <StatusIndicator type="success">
      {t(($) => $.settings.sendingProviders.status.ok)}
    </StatusIndicator>
  )
}
