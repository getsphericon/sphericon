import { Anchor, Box, Button, EmptyState, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { CopyField } from '../../../components/CopyField.tsx'
import { DataTable } from '../../../components/DataTable.tsx'
import { PageHeader } from '../../../components/PageHeader.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { ScopesBadge } from '../../../components/ScopesBadge.tsx'
import { TableSkeleton } from '../../../components/Skeletons.tsx'
import { TableRefresh } from '../../../components/TableRefresh.tsx'
import {
  siteAgentConnectionsDeleteMutation,
  siteAgentConnectionsListOptions,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteWorkspaceResource } from '../../../generated/site/types.gen.ts'
import { useDeleteResource } from '../../../hooks/useDeleteResource.ts'
import { useFormat } from '../../../hooks/useFormat.ts'
import { Route as aiAgentsRoute } from '../../../routes/workspaces/$workspaceId/settings/ai-agents.tsx'
import { DOCS_URL } from '../../../utils/docs.ts'
import { can } from '../../../utils/permissions.ts'
import { SettingsFrame } from './SettingsFrame.tsx'

// The guide with the Bearer token setup the app does not repeat.
const MCP_GUIDE_URL = `${DOCS_URL}/guide/mcp`

// McpSection tells how to connect an AI agent over MCP: the endpoint to paste into a connector
// and what approving it does. Any member may approve one (ADR 0061).
function McpSection({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  const url = `${workspace.mcpUrl.replace(/\/$/, '')}/mcp`

  return (
    <Box>
      <Text variant="description" c="dimmed" size="sm" mb="sm">
        {t(($) => $.settings.aiAgents.description)}
      </Text>
      <CopyField maw={480} value={url} aria-label={t(($) => $.settings.aiAgents.addressLabel)} />
      <Text variant="description" size="sm" mt="md">
        {t(($) => $.settings.aiAgents.approveNote)}
      </Text>
      <Anchor href={MCP_GUIDE_URL} target="_blank" rel="noreferrer" size="sm" mt="xs">
        {t(($) => $.settings.aiAgents.guideLink)}
      </Anchor>
    </Box>
  )
}

// AgentConnectionsSection lists the Agent connections the caller may see (their own, or everyone's with
// members:manage, which the server decides) and revokes one. They are not API tokens and are not
// listed with them.
function AgentConnectionsSection({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()

  return (
    <Box>
      <PageHeader order={4} title={t(($) => $.settings.agentConnections.title)} />
      <Text variant="description" c="dimmed" size="sm" mb="sm">
        {can(workspace, 'members:manage')
          ? t(($) => $.settings.agentConnections.descriptionManager)
          : t(($) => $.settings.agentConnections.description)}
      </Text>
      <Stack>
        <TableRefresh
          queryKey={
            siteAgentConnectionsListOptions({ path: { workspaceId: workspace.id } }).queryKey
          }
        />
        <QueryBoundary
          fallback={<TableSkeleton />}
          errorTitle={t(($) => $.settings.agentConnections.loadError)}
        >
          <AgentConnectionsTable workspaceId={workspace.id} />
        </QueryBoundary>
      </Stack>
    </Box>
  )
}

function AgentConnectionsTable({ workspaceId }: { workspaceId: string }) {
  const { formatDate } = useFormat()
  const { t } = useTranslation()
  const { data: records } = useSuspenseQuery(
    siteAgentConnectionsListOptions({ path: { workspaceId } }),
  )
  const revoke = useDeleteResource({
    mutation: siteAgentConnectionsDeleteMutation(),
    workspaceId,
    errorTitle: t(($) => $.settings.agentConnections.revokeError),
    title: t(($) => $.settings.agentConnections.revokeConfirmTitle),
    consequence: t(($) => $.settings.agentConnections.revokeConfirmDescription),
    confirmLabel: t(($) => $.settings.agentConnections.revoke),
  })
  const onRevoke = ({ id, name }: { id: string; name: string }) => revoke(id, name)

  return (
    <DataTable
      rowClick="none"
      data={records}
      columns={[
        {
          accessorKey: 'name',
          header: t(($) => $.settings.agentConnections.agent),
        },
        {
          accessorKey: 'userName',
          header: t(($) => $.settings.agentConnections.user),
          cell: ({ row: { original: record } }) => `${record.userName} (${record.userEmail})`,
        },
        {
          accessorKey: 'scopes',
          header: t(($) => $.settings.agentConnections.scopes),
          cell: ({ row: { original: record } }) => <ScopesBadge scopes={record.scopes} />,
        },
        {
          accessorKey: 'createdAt',
          header: t(($) => $.settings.agentConnections.created),
          cell: ({ row: { original: record } }) => formatDate(record.createdAt),
        },
        {
          id: 'actions',
          header: '',
          // A text button, wider than the grid's 80px actions column.
          meta: { align: 'end' },
          cell: ({ row: { original: record } }) => (
            <Button
              size="xs"
              variant="subtle"
              color="red"
              onClick={() => onRevoke(record)}
              aria-label={t(($) => $.settings.agentConnections.revokeLabel, { name: record.name })}
            >
              {t(($) => $.settings.agentConnections.revoke)}
            </Button>
          ),
        },
      ]}
      emptyState={<EmptyState title={t(($) => $.settings.agentConnections.empty)} />}
    />
  )
}

export function AiAgentsPage() {
  const { t } = useTranslation()
  const { workspaceId } = aiAgentsRoute.useParams()

  return (
    <SettingsFrame workspaceId={workspaceId} title={t(($) => $.settings.nav.aiAgents)}>
      {(workspace) => (
        <Stack>
          <McpSection workspace={workspace} />
          <AgentConnectionsSection workspace={workspace} />
        </Stack>
      )}
    </SettingsFrame>
  )
}
