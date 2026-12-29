import { Anchor, Badge, Box, EmptyState, Group, Menu, Stack, Text } from '@mantine/core'
import { IconBan } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { CopyField } from '../../../components/CopyField.tsx'
import { DataTable } from '../../../components/DataTable.tsx'
import { Icon } from '../../../components/Icon.tsx'
import { OwnAgentConnections } from '../../../components/OrganizationAgentConnections.tsx'
import { PageHeader } from '../../../components/PageHeader.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RowActionsMenu } from '../../../components/RowActionsMenu.tsx'
import { ScopesBadge } from '../../../components/ScopesBadge.tsx'
import { TableSkeleton } from '../../../components/Skeletons.tsx'
import { PersonalScope } from '../../../generated/site-orval/models.ts'
import type { SiteWorkspaceResource } from '../../../generated/site-orval/models.ts'
import {
  getSiteAgentConnectionsListSuspenseQueryOptions,
  useSiteAgentConnectionsDelete,
} from '../../../generated/site-orval/site-agent-connections/site-agent-connections.ts'
import { useDeleteResource } from '../../../hooks/useDeleteResource.ts'
import { useFormat } from '../../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { Route as aiAgentsRoute } from '../../../routes/workspaces/$workspaceId/settings/ai-agents.tsx'
import { docsLink } from '../../../utils/docs.ts'
import { can } from '../../../utils/permissions.ts'
import { RevokeAllCredentials } from '../RevokeAllCredentials.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

// The guide with the Bearer token setup the app does not repeat.
const MCP_GUIDE_URL = docsLink('guide-mcp')

// McpSection tells how to connect an AI agent over MCP: the endpoint to paste into a connector
// and what connecting it does. Any member may connect one (ADR 0061).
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
        {t(($) => $.settings.aiAgents.connectNote)}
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
      <PageHeader order={2} title={t(($) => $.settings.agentConnections.title)}>
        <RevokeAllCredentials />
      </PageHeader>
      <Text variant="description" c="dimmed" size="sm" mb="sm">
        {can(workspace, 'members:manage')
          ? t(($) => $.settings.agentConnections.descriptionManager)
          : t(($) => $.settings.agentConnections.description)}
      </Text>
      <QueryBoundary
        fallback={<TableSkeleton />}
        errorTitle={t(($) => $.settings.agentConnections.loadError)}
      >
        <AgentConnectionsTable workspaceId={workspace.id} />
      </QueryBoundary>
    </Box>
  )
}

function AgentConnectionsTable({ workspaceId }: { workspaceId: string }) {
  const actionFeedback = useMutationFeedback()

  const { formatDate } = useFormat()
  const { t } = useTranslation()
  const listOptions = getSiteAgentConnectionsListSuspenseQueryOptions(workspaceId)
  const { data: records } = useSuspenseQuery(listOptions)
  const revokeMutation = useSiteAgentConnectionsDelete({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.agentConnections.revokeError),
        ),
    },
  })
  const revoke = useDeleteResource({
    title: t(($) => $.settings.agentConnections.revokeConfirmTitle),
    consequence: t(($) => $.settings.agentConnections.revokeConfirmDescription),
    confirmLabel: t(($) => $.settings.agentConnections.revoke),
    remove: (id) => revokeMutation.mutate({ workspaceId, agentConnectionId: id }),
  })

  return (
    <DataTable
      refreshQueryKey={listOptions.queryKey}
      rowClick="none"
      data={records}
      columns={[
        {
          accessorKey: 'name',
          header: t(($) => $.settings.agentConnections.agent),
        },
        {
          id: 'userName',
          header: t(($) => $.settings.agentConnections.user),
          accessorFn: (record) => `${record.userName} (${record.userEmail})`,
        },
        {
          accessorKey: 'scopes',
          header: t(($) => $.settings.agentConnections.scopes),
          cell: ({ row: { original: record } }) => (
            <Group gap="xs">
              <ScopesBadge scopes={record.scopes} />
              {/* What it may send without asking anyone (ADR 0365); revoking it takes this back. */}
              {record.scopes.includes(PersonalScope['mcp:persistent_approval']) ? (
                <Badge variant="light" color="yellow">
                  {t(($) => $.settings.agentConnections.persistentApproval)}
                </Badge>
              ) : null}
            </Group>
          ),
        },
        {
          accessorKey: 'createdAt',
          header: t(($) => $.settings.agentConnections.created),
          cell: ({ row: { original: record } }) => formatDate(record.createdAt),
        },
        {
          id: 'actions',
          header: '',
          meta: { align: 'end' },
          cell: ({ row: { original: record } }) => (
            <RowActionsMenu>
              <Menu.Item
                leftSection={<Icon icon={IconBan} />}
                onClick={() => revoke(record.id, { typedName: record.name })}
              >
                {t(($) => $.settings.agentConnections.revoke)}
              </Menu.Item>
            </RowActionsMenu>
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
          <OwnAgentConnections />
        </Stack>
      )}
    </SettingsFrame>
  )
}
