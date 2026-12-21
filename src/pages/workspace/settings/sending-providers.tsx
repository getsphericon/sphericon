import { Badge, Button, EmptyState, Group, Text } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconEye, IconPlug, IconPlus } from '@tabler/icons-react'
import { useSuspenseQueries } from '@tanstack/react-query'
import { linkOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../../components/DataTable.tsx'
import { AddButton } from '../../../components/PageHeader.tsx'
import { ProviderLogo } from '../../../components/ProviderLogo.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { MenuItemLink } from '../../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../../components/RowActionsMenu.tsx'
import { RowLink } from '../../../components/RowLink.tsx'
import { ProviderCatalogModal } from '../../../components/sending-setup/ProviderCatalogModal.tsx'
import { providerGroups } from '../../../components/sending-setup/providerGroups.ts'
import type { ProviderGroup } from '../../../components/sending-setup/providerGroups.ts'
import { SendingProviderLogo } from '../../../components/sending-setup/ProviderHeader.tsx'
import { TableSkeleton } from '../../../components/Skeletons.tsx'
import type { SiteWorkspaceResource } from '../../../generated/site-orval/models.ts'
import {
  getSiteConnectionsListSuspenseQueryOptions,
  getSiteConnectionsCatalogSuspenseQueryOptions,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { getSiteIntegrationsListSuspenseQueryOptions } from '../../../generated/site-orval/site-integrations/site-integrations.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { Route as providerRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId.tsx'
import { Route as newAccountRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/new.tsx'
import { formatList } from '../../../utils/list.ts'
import { can } from '../../../utils/permissions.ts'
import { SettingsFrame } from './SettingsFrame.tsx'
import { useChannelLabels } from './useChannelLabels.ts'

// Settings → Sending providers: one row per Provider the Workspace sends through (ADR 0319), and the
// catalog Add provider opens.
export function SendingProvidersPage() {
  const { workspaceId } = Route.useParams()
  const { setup } = Route.useSearch()
  const navigate = Route.useNavigate()
  const { t } = useTranslation()
  const [opened, { open, close }] = useDisclosure()
  function closeCatalog() {
    close()
    if (setup) {
      void navigate({ search: (previous) => ({ ...previous, setup: undefined }), replace: true })
    }
  }
  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={t(($) => $.settings.sendingProviders.title)}
      renderAdd={(workspace) =>
        can(workspace, 'integrations:manage') && (
          <AddButton label={t(($) => $.settings.sendingProviders.addProvider)} onClick={open} />
        )
      }
    >
      {(workspace) => (
        <QueryBoundary
          fallback={<TableSkeleton />}
          errorTitle={t(($) => $.settings.integrations.loadError)}
        >
          <ProvidersTable workspace={workspace} onAdd={open} />
          {(opened || setup) && can(workspace, 'integrations:manage') && (
            <ProviderCatalogModal
              workspaceId={workspace.id}
              {...(setup && { channel: setup })}
              onClose={closeCatalog}
            />
          )}
        </QueryBoundary>
      )}
    </SettingsFrame>
  )
}

// The height of a row's text, so a logo does not make the row taller.
const ROW_LOGO = 20

function ProvidersTable({
  workspace,
  onAdd,
}: {
  workspace: SiteWorkspaceResource
  onAdd: () => void
}) {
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
      striped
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
              <Button variant="default" onClick={onAdd}>
                {t(($) => $.settings.sendingProviders.addProvider)}
              </Button>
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
              '–'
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
              <MenuItemLink {...link(group)} leftSection={<IconEye size={16} />}>
                {t(($) => $.settings.sendingProviders.open)}
              </MenuItemLink>
              {canManage && !group.builtIn && (
                <MenuItemLink
                  leftSection={<IconPlus size={16} />}
                  to={newAccountRoute.to}
                  params={{ workspaceId, providerId: group.providerId }}
                >
                  {t(($) => $.settings.sendingProviders.addNoun, {
                    noun: group.provider?.accountNoun ?? 'account',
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
      <Badge variant="light" color="green">
        {t(($) => $.settings.sendingProviders.status.on)}
      </Badge>
    ) : (
      <Badge variant="light" color="gray">
        {t(($) => $.settings.sendingProviders.status.off)}
      </Badge>
    )
  }
  if (group.accounts.length > 0 && group.paused === group.accounts.length) {
    return (
      <Badge variant="light" color="yellow">
        {t(($) => $.settings.connections.paused)}
      </Badge>
    )
  }
  if (group.attention > 0) {
    return (
      <Badge variant="light" color="orange" w="max-content">
        {t(($) => $.settings.sendingProviders.status.attention, { count: group.attention })}
      </Badge>
    )
  }
  return (
    <Badge variant="light" color="green">
      {t(($) => $.settings.sendingProviders.status.ok)}
    </Badge>
  )
}
