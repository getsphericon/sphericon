import { EmptyState, Group, Menu, Select, Stack } from '@mantine/core'
import { IconShieldOff, IconUserMinus } from '@tabler/icons-react'
import { useSuspenseQueries } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../components/DataTable.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { TableSkeleton } from '../../components/Skeletons.tsx'
import { TableRefresh } from '../../components/TableRefresh.tsx'
import {
  siteMembershipsDeleteMutation,
  siteMembershipsListOptions,
  siteMembershipsResetSecondFactorMutation,
  siteMembershipsUpdateMutation,
  siteUserGetMeOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteMembershipRole, SiteWorkspaceResource } from '../../generated/site/types.gen.ts'
import { zSiteMembershipRole } from '../../generated/site/zod.gen.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { can } from '../../utils/permissions.ts'
import type { FieldColumn } from '../../utils/tableColumns.ts'

const MEMBER_ROLES = zSiteMembershipRole.options
export function MembersSection({ workspace }: { workspace: SiteWorkspaceResource }) {
  const workspaceId = workspace.id
  const { t } = useTranslation()
  const confirmRemove = useConfirmation()
  const canManage = can(workspace, 'members:manage')
  const canResetSecondFactor = can(workspace, 'second_factor:manage')

  const roleMutation = useResourceMutation({
    mutation: siteMembershipsUpdateMutation(),
    successMessage: t(($) => $.settings.members.roleUpdated),
    errorTitle: t(($) => $.settings.members.roleUpdateError),
  })

  const onRemove = useDeleteResource({
    mutation: siteMembershipsDeleteMutation(),
    workspaceId,
    successMessage: t(($) => $.settings.members.removed),
    errorTitle: t(($) => $.settings.members.removeError),
    title: t(($) => $.settings.members.removeConfirmTitle),
    consequence: t(($) => $.settings.members.removeConfirmDescription),
  })

  const resetMutation = useResourceMutation({
    mutation: siteMembershipsResetSecondFactorMutation(),
    successMessage: t(($) => $.settings.members.secondFactorReset),
    errorTitle: t(($) => $.settings.members.resetSecondFactorError),
  })

  const onResetSecondFactor = (id: string) =>
    confirmRemove({
      title: t(($) => $.settings.members.resetSecondFactorConfirmTitle),
      description: t(($) => $.settings.members.resetSecondFactorConfirmDescription),
      confirmLabel: t(($) => $.settings.members.resetSecondFactorConfirm),
      destructive: true,
      onConfirm: () => resetMutation.mutate({ path: { workspaceId, id } }),
    })

  return (
    <Stack>
      <TableRefresh queryKey={siteMembershipsListOptions({ path: { workspaceId } }).queryKey} />
      <QueryBoundary
        fallback={<TableSkeleton />}
        errorTitle={t(($) => $.settings.members.loadError)}
      >
        <MembersTable
          workspaceId={workspaceId}
          canManage={canManage}
          canResetSecondFactor={canResetSecondFactor}
          roleChange={
            roleMutation.isPending
              ? { id: roleMutation.variables.path.id, role: roleMutation.variables.body.role }
              : null
          }
          onChangeRole={(id, role) =>
            roleMutation.mutate({ path: { workspaceId, id }, body: { role } })
          }
          onResetSecondFactor={onResetSecondFactor}
          onRemove={onRemove}
        />
      </QueryBoundary>
    </Stack>
  )
}
function MembersTable({
  workspaceId,
  canManage,
  canResetSecondFactor,
  roleChange,
  onChangeRole,
  onResetSecondFactor,
  onRemove,
}: {
  workspaceId: string
  canManage: boolean
  canResetSecondFactor: boolean
  // The Role change being saved, if any.
  roleChange: { id: string; role: SiteMembershipRole } | null
  onChangeRole: (id: string, role: SiteMembershipRole) => void
  onResetSecondFactor: (id: string) => void
  onRemove: (id: string) => void
}) {
  const { t } = useTranslation()
  const [{ data: me }, { data: members }] = useSuspenseQueries({
    queries: [siteUserGetMeOptions(), siteMembershipsListOptions({ path: { workspaceId } })],
  })

  return (
    <DataTable
      rowClick="none"
      minHeight={members.length > 0 ? 0 : 200}
      withTableBorder
      records={members}
      idAccessor="id"
      columns={[
        {
          accessor: 'name',
          title: t(($) => $.settings.members.nameHeader),
        } satisfies FieldColumn<(typeof members)[number]>,
        {
          accessor: 'email',
          title: t(($) => $.settings.members.emailLabel),
        } satisfies FieldColumn<(typeof members)[number]>,
        {
          accessor: 'role',
          title: t(($) => $.settings.members.roleLabel),
          render: (record) => {
            if (!canManage) {
              return record.role
            }
            // While the change is saved the row shows the chosen Role, locked, with a loader.
            const changing = roleChange?.id === record.id
            return (
              <Select
                size="xs"
                w={130}
                aria-label={t(($) => $.settings.members.roleLabel)}
                allowDeselect={false}
                data={MEMBER_ROLES}
                value={changing ? roleChange.role : record.role}
                disabled={changing}
                loading={changing}
                onChange={(value) => {
                  if (value && value !== record.role) {
                    onChangeRole(record.id, value)
                  }
                }}
              />
            )
          },
        },
        {
          accessor: 'source',
          title: t(($) => $.settings.members.sourceLabel),
          render: ({ source }) => t(($) => $.settings.members.source[source]),
        },
        {
          accessor: 'actions',
          title: '',
          render: (record) => {
            const canReset = canResetSecondFactor && record.userId !== me.id
            return canManage || canReset ? (
              <Group justify="flex-end">
                <RowActionsMenu>
                  {canReset ? (
                    <Menu.Item
                      leftSection={<IconShieldOff size={16} />}
                      color="orange"
                      onClick={() => onResetSecondFactor(record.id)}
                    >
                      {t(($) => $.settings.members.resetSecondFactor)}
                    </Menu.Item>
                  ) : null}
                  {canManage ? (
                    <Menu.Item
                      leftSection={<IconUserMinus size={16} />}
                      color="red"
                      onClick={() => onRemove(record.id)}
                    >
                      {t(($) => $.settings.members.remove)}
                    </Menu.Item>
                  ) : null}
                </RowActionsMenu>
              </Group>
            ) : null
          },
        },
      ]}
      emptyState={<EmptyState title={t(($) => $.settings.members.membersEmpty)} />}
    />
  )
}
