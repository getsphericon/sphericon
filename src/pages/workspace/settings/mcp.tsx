import {
  ActionIcon,
  Anchor,
  Box,
  Button,
  CopyButton,
  EmptyState,
  Stack,
  Text,
  TextInput,
  Title,
  Tooltip,
} from '@mantine/core'
import { IconCheck, IconCopy } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../../components/DataTable.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { ScopesBadge } from '../../../components/ScopesBadge.tsx'
import { TableSkeleton } from '../../../components/Skeletons.tsx'
import { TableRefresh } from '../../../components/TableRefresh.tsx'
import {
  siteConnectionsDeleteMutation,
  siteConnectionsListOptions,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteWorkspaceResource } from '../../../generated/site/types.gen.ts'
import { useDeleteResource } from '../../../hooks/useDeleteResource.ts'
import { useFormat } from '../../../hooks/useFormat.ts'
import { Route as mcpRoute } from '../../../routes/workspaces/$workspaceId/settings/mcp.tsx'
import { DOCS_URL } from '../../../utils/docs.ts'
import { can } from '../../../utils/permissions.ts'
import type { FieldColumn } from '../../../utils/tableColumns.ts'
import { SettingsFrame } from './SettingsFrame.tsx'

// The guide with the Bearer token setup the app does not repeat.
const MCP_GUIDE_URL = `${DOCS_URL}/guide/mcp`

// McpSection tells how to connect an AI agent: the endpoint to paste into a connector
// and what approving it does. Any member may approve one (ADR 0061).
function McpSection({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  const url = `${workspace.mcpUrl.replace(/\/$/, '')}/mcp`

  return (
    <Box>
      <Text c="dimmed" size="sm" mb="sm">
        {t(($) => $.settings.mcp.description)}
      </Text>
      <TextInput
        readOnly
        maw={480}
        value={url}
        aria-label={t(($) => $.settings.mcp.addressLabel)}
        rightSection={
          <CopyButton value={url}>
            {({ copied, copy }) => (
              <Tooltip label={copied ? t(($) => $.settings.copied) : t(($) => $.settings.copy)}>
                <ActionIcon
                  variant="subtle"
                  color={copied ? 'teal' : 'gray'}
                  onClick={copy}
                  aria-label={t(($) => $.settings.copy)}
                >
                  {copied ? <IconCheck size={16} /> : <IconCopy size={16} />}
                </ActionIcon>
              </Tooltip>
            )}
          </CopyButton>
        }
      />
      <Text size="sm" mt="md">
        {t(($) => $.settings.mcp.approveNote)}
      </Text>
      <Anchor href={MCP_GUIDE_URL} target="_blank" rel="noreferrer" size="sm" mt="xs">
        {t(($) => $.settings.mcp.guideLink)}
      </Anchor>
    </Box>
  )
}

// ConnectionsSection lists the Connections the caller may see (their own, or everyone's with
// members:manage, which the server decides) and revokes one. They are not API tokens and are not
// listed with them.
function ConnectionsSection({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()

  return (
    <Box>
      <Title order={4} mb="xs">
        {t(($) => $.settings.connections.title)}
      </Title>
      <Text c="dimmed" size="sm" mb="sm">
        {can(workspace, 'members:manage')
          ? t(($) => $.settings.connections.descriptionManager)
          : t(($) => $.settings.connections.description)}
      </Text>
      <Stack>
        <TableRefresh
          queryKey={siteConnectionsListOptions({ path: { workspaceId: workspace.id } }).queryKey}
        />
        <QueryBoundary
          fallback={<TableSkeleton />}
          errorTitle={t(($) => $.settings.connections.loadError)}
        >
          <ConnectionsTable workspaceId={workspace.id} />
        </QueryBoundary>
      </Stack>
    </Box>
  )
}

function ConnectionsTable({ workspaceId }: { workspaceId: string }) {
  const { formatDate } = useFormat()
  const { t } = useTranslation()
  const { data: records } = useSuspenseQuery(siteConnectionsListOptions({ path: { workspaceId } }))
  const revoke = useDeleteResource({
    mutation: siteConnectionsDeleteMutation(),
    workspaceId,
    errorTitle: t(($) => $.settings.connections.revokeError),
    title: t(($) => $.settings.connections.revokeConfirmTitle),
    consequence: t(($) => $.settings.connections.revokeConfirmDescription),
    confirmLabel: t(($) => $.settings.connections.revoke),
  })
  const onRevoke = ({ id, name }: { id: string; name: string }) => revoke(id, name)

  return (
    <DataTable
      rowClick="none"
      minHeight={records.length === 0 ? 160 : 0}
      withTableBorder
      records={records}
      idAccessor="id"
      columns={[
        {
          accessor: 'name',
          title: t(($) => $.settings.connections.application),
        } satisfies FieldColumn<(typeof records)[number]>,
        {
          accessor: 'userName',
          title: t(($) => $.settings.connections.user),
          render: (record) => `${record.userName} (${record.userEmail})`,
        },
        {
          accessor: 'scopes',
          title: t(($) => $.settings.connections.scopes),
          render: (record) => <ScopesBadge scopes={record.scopes} />,
        },
        {
          accessor: 'createdAt',
          title: t(($) => $.settings.connections.created),
          render: (record) => formatDate(record.createdAt),
        },
        {
          accessor: 'actions',
          title: '',
          textAlign: 'right',
          render: (record) => (
            <Button
              size="xs"
              variant="subtle"
              color="red"
              onClick={() => onRevoke(record)}
              aria-label={t(($) => $.settings.connections.revokeLabel, { name: record.name })}
            >
              {t(($) => $.settings.connections.revoke)}
            </Button>
          ),
        },
      ]}
      emptyState={<EmptyState title={t(($) => $.settings.connections.empty)} />}
    />
  )
}

export function McpPage() {
  const { t } = useTranslation()
  const { workspaceId } = mcpRoute.useParams()

  return (
    <SettingsFrame workspaceId={workspaceId} title={t(($) => $.settings.nav.mcp)}>
      {(workspace) => (
        <Stack>
          <McpSection workspace={workspace} />
          <ConnectionsSection workspace={workspace} />
        </Stack>
      )}
    </SettingsFrame>
  )
}
