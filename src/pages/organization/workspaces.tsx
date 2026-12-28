import { EmptyState, Menu, Stack, Text } from '@mantine/core'
import { IconKey, IconPlus } from '@tabler/icons-react'
import { useSuspenseQueries } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../components/DataTable.tsx'
import { Icon } from '../../components/Icon.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { ButtonLink } from '../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { TableSkeleton } from '../../components/Skeletons.tsx'
import { StatusIndicator } from '../../components/StatusIndicator.tsx'
import type { SiteOrganizationWorkspaceResource } from '../../generated/site-orval/models.ts'
import {
  getSiteOrganizationWorkspacesListSuspenseQueryOptions,
  useSiteOrganizationWorkspacesTakeOwnership,
} from '../../generated/site-orval/site-organizations/site-organizations.ts'
import { getSiteUserGetMeSuspenseQueryOptions } from '../../generated/site-orval/site-user/site-user.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useFormat } from '../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as organizationRoute } from '../../routes/organizations/$organizationId/route.tsx'
import { Route as newWorkspaceRoute } from '../../routes/workspaces/new.tsx'

function Status({ workspace }: { workspace: SiteOrganizationWorkspaceResource }) {
  const { t } = useTranslation()
  const { formatDate } = useFormat()

  if (workspace.eraseAt !== null) {
    return (
      <StatusIndicator type="stopped">
        {t(($) => $.organization.workspaces.deleted, { date: formatDate(workspace.eraseAt) })}
      </StatusIndicator>
    )
  }
  return workspace.suspendedAt === null ? (
    <StatusIndicator type="success">{t(($) => $.organization.workspaces.active)}</StatusIndicator>
  ) : (
    <StatusIndicator type="error">{t(($) => $.organization.workspaces.suspended)}</StatusIndicator>
  )
}

// Every Workspace of the Organization with who runs it. An Organization Owner who is not among a
// live one's Owners may make themself one: the role opens no Workspace's data by itself (ADR 0411).
function WorkspacesTable({ organizationId }: { organizationId: string }) {
  const { t } = useTranslation()
  const actionFeedback = useMutationFeedback()
  const confirm = useConfirmation()
  const listOptions = getSiteOrganizationWorkspacesListSuspenseQueryOptions(organizationId)
  const [{ data: me }, { data: workspaces }] = useSuspenseQueries({
    queries: [getSiteUserGetMeSuspenseQueryOptions(), listOptions],
  })
  const takeOwnership = useSiteOrganizationWorkspacesTakeOwnership({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.organization.workspaces.owned)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.organization.workspaces.takeOwnershipError),
        ),
    },
  })

  const onTakeOwnership = (workspace: SiteOrganizationWorkspaceResource) =>
    confirm({
      title: t(($) => $.organization.workspaces.takeOwnership),
      name: workspace.name,
      description: t(($) => $.organization.workspaces.takeOwnershipDescription),
      confirmLabel: t(($) => $.organization.workspaces.takeOwnership),
      onConfirm: () => takeOwnership.mutate({ organizationId, workspaceId: workspace.id }),
    })

  return (
    <DataTable
      data={workspaces}
      getRowId={(workspace) => workspace.id}
      rowClick="none"
      refreshQueryKey={listOptions.queryKey}
      columns={[
        { accessorKey: 'name', header: t(($) => $.organization.workspaces.name) },
        {
          id: 'owners',
          accessorFn: (workspace) =>
            workspace.owners.map((owner) => owner.name || owner.email).join(', '),
          header: t(($) => $.organization.workspaces.owners),
          cell: ({ row: { original: workspace } }) =>
            workspace.owners.length > 0 ? (
              <Stack gap={0}>
                {workspace.owners.map((owner) => (
                  <Text size="sm" key={owner.userId}>
                    {owner.name || owner.email}
                  </Text>
                ))}
              </Stack>
            ) : (
              <Text size="sm" c="dimmed">
                {t(($) => $.organization.workspaces.noOwners)}
              </Text>
            ),
        },
        {
          id: 'status',
          header: t(($) => $.organization.workspaces.status),
          cell: ({ row: { original: workspace } }) => <Status workspace={workspace} />,
        },
        {
          id: 'actions',
          header: '',
          meta: { type: 'actions' },
          cell: ({ row: { original: workspace } }) =>
            workspace.discardedAt === null &&
            !workspace.owners.some((owner) => owner.userId === me.id) ? (
              <RowActionsMenu>
                <Menu.Item
                  leftSection={<Icon icon={IconKey} />}
                  onClick={() => onTakeOwnership(workspace)}
                >
                  {t(($) => $.organization.workspaces.takeOwnership)}
                </Menu.Item>
              </RowActionsMenu>
            ) : null,
        },
      ]}
      emptyState={<EmptyState title={t(($) => $.organization.workspaces.empty)} />}
    />
  )
}

export function OrganizationWorkspacesPage() {
  const { t } = useTranslation()
  const { organizationId } = organizationRoute.useParams()

  return (
    <Stack>
      <PageHeader
        title={t(($) => $.organization.workspaces.title)}
        rightSection={
          <ButtonLink
            to={newWorkspaceRoute.to}
            search={{ organization: organizationId }}
            leftSection={<Icon icon={IconPlus} />}
          >
            {t(($) => $.createWorkspace.submit)}
          </ButtonLink>
        }
      />
      <QueryBoundary
        fallback={<TableSkeleton />}
        errorTitle={t(($) => $.organization.workspaces.loadError)}
      >
        <WorkspacesTable organizationId={organizationId} />
      </QueryBoundary>
    </Stack>
  )
}
