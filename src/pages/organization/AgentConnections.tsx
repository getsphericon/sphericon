import { EmptyState, Menu, Stack, Title } from '@mantine/core'
import { IconPlugConnectedX } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../components/DataTable.tsx'
import { Icon } from '../../components/Icon.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { TableSkeleton } from '../../components/Skeletons.tsx'
import {
  getSiteOrganizationAgentConnectionsListSuspenseQueryOptions,
  useSiteOrganizationAgentConnectionsRevoke,
} from '../../generated/site-orval/site-organizations/site-organizations.ts'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'

function AgentConnectionsTable({ organizationId }: { organizationId: string }) {
  const { t } = useTranslation()
  const { formatDate } = useFormat()
  const actionFeedback = useMutationFeedback()
  const listOptions = getSiteOrganizationAgentConnectionsListSuspenseQueryOptions(organizationId)
  const { data: connections } = useSuspenseQuery(listOptions)
  const revokeMutation = useSiteOrganizationAgentConnectionsRevoke({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.organization.agents.error),
        ),
    },
  })
  const disconnect = useDeleteResource({
    title: t(($) => $.organization.agents.confirmTitle),
    consequence: t(($) => $.organization.agents.confirmDescription),
    confirmLabel: t(($) => $.organization.agents.disconnect),
    remove: (agentConnectionId) => revokeMutation.mutate({ organizationId, agentConnectionId }),
  })

  return (
    <DataTable
      searchPlaceholder={t(($) => $.table.searchName)}
      refreshQueryKey={listOptions.queryKey}
      rowClick="none"
      data={connections}
      getRowId={(connection) => connection.id}
      columns={[
        // The application names itself: shown as text.
        { accessorKey: 'name', header: t(($) => $.settings.tokens.nameLabel) },
        {
          accessorKey: 'userName',
          header: t(($) => $.organization.agents.connectedBy),
          cell: ({ row: { original: connection } }) =>
            `${connection.userName} (${connection.userEmail})`,
        },
        {
          accessorKey: 'createdAt',
          header: t(($) => $.organization.agents.connected),
          cell: ({ row: { original: connection } }) => formatDate(connection.createdAt),
        },
        {
          id: 'actions',
          header: '',
          meta: { align: 'end' },
          cell: ({ row: { original: connection } }) => (
            <RowActionsMenu>
              <Menu.Item
                leftSection={<Icon icon={IconPlugConnectedX} />}
                onClick={() => disconnect(connection.id, { typedName: connection.name })}
              >
                {t(($) => $.organization.agents.disconnect)}
              </Menu.Item>
            </RowActionsMenu>
          ),
        },
      ]}
      emptyState={<EmptyState title={t(($) => $.organization.agents.empty)} />}
    />
  )
}

// AgentConnections is the agents connected to the Organization (ADR 0412). Every Organization Owner
// sees and disconnects each, with no Membership in a Workspace.
export function AgentConnections({ organizationId }: { organizationId: string }) {
  const { t } = useTranslation()
  return (
    <Stack>
      <Title order={2}>{t(($) => $.organization.agents.title)}</Title>
      <QueryBoundary
        fallback={<TableSkeleton />}
        errorTitle={t(($) => $.organization.agents.loadError)}
      >
        <AgentConnectionsTable organizationId={organizationId} />
      </QueryBoundary>
    </Stack>
  )
}
