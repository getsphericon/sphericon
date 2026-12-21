import { Badge, Group, EmptyState, Menu, Select } from '@mantine/core'
import { IconShieldOff, IconTrash, IconUserCheck, IconUserMinus } from '@tabler/icons-react'
import { useSuspenseQueries } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../components/DataTable.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { TableSkeleton } from '../../components/Skeletons.tsx'
import {
  siteMembershipsDeactivateMutation,
  siteMembershipsDeleteMutation,
  siteMembershipsListOptions,
  siteMembershipsReactivateMutation,
  siteMembershipsResetSecondFactorMutation,
  siteMembershipsUpdateMutation,
  siteUserGetMeOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  SiteMembershipResource,
  SiteMembershipRole,
  SiteWorkspaceResource,
} from '../../generated/site/types.gen.ts'
import { zSiteMembershipRole } from '../../generated/site/zod.gen.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { can } from '../../utils/permissions.ts'

const MEMBER_ROLES = zSiteMembershipRole.options
export function MembersSection({ workspace }: { workspace: SiteWorkspaceResource }) {
  const workspaceId = workspace.id
  const { t } = useTranslation()
  const confirm = useConfirmation()
  const canManage = can(workspace, 'members:manage')
  const canResetSecondFactor = can(workspace, 'second_factor:manage')

  const roleMutation = useResourceMutation({
    mutation: siteMembershipsUpdateMutation(),
    successMessage: t(($) => $.settings.members.roleUpdated),
    errorTitle: t(($) => $.settings.members.roleUpdateError),
  })

  // Deactivation keeps the Membership and takes the access away; the member comes back by a
  // Reactivation, so it takes the simple confirmation (ADR 0318).
  const deactivateMutation = useResourceMutation({
    mutation: siteMembershipsDeactivateMutation(),
    successMessage: t(($) => $.settings.members.deactivated),
    errorTitle: t(($) => $.settings.members.deactivateError),
  })
  // A member who made the Workspace's Join link ends it with their access: the dialog says so (ADR 0325).
  const withJoinLinkNote = (description: string, member: SiteMembershipResource) =>
    member.hasJoinLink
      ? `${description} ${t(($) => $.settings.members.joinLinkWillEnd)}`
      : description
  const onDeactivate = (member: SiteMembershipResource) =>
    confirm({
      title: t(($) => $.settings.members.deactivateConfirmTitle),
      description: withJoinLinkNote(
        t(($) => $.settings.members.deactivateConfirmDescription),
        member,
      ),
      confirmLabel: t(($) => $.settings.members.deactivate),
      onConfirm: () =>
        deactivateMutation.mutate({ path: { workspaceId, membershipId: member.id } }),
    })

  const deleteForGoodMutation = useResourceMutation({
    mutation: siteMembershipsDeleteMutation(),
    successMessage: t(($) => $.settings.members.deletedForGood),
    errorTitle: t(($) => $.settings.members.deleteForGoodError),
  })
  const onDeleteForGood = (member: SiteMembershipResource) =>
    confirm({
      title: t(($) => $.settings.members.deleteForGoodConfirmTitle),
      description: withJoinLinkNote(
        t(($) => $.settings.members.deleteForGoodConfirmDescription),
        member,
      ),
      onConfirm: () =>
        deleteForGoodMutation.mutate({ path: { workspaceId, membershipId: member.id } }),
    })

  const reactivateMutation = useResourceMutation({
    mutation: siteMembershipsReactivateMutation(),
    successMessage: t(($) => $.settings.members.reactivated),
    errorTitle: t(($) => $.settings.members.reactivateError),
  })

  const resetMutation = useResourceMutation({
    mutation: siteMembershipsResetSecondFactorMutation(),
    successMessage: t(($) => $.settings.members.secondFactorReset),
    errorTitle: t(($) => $.settings.members.resetSecondFactorError),
  })

  const onResetSecondFactor = (id: string) =>
    confirm({
      title: t(($) => $.settings.members.resetSecondFactorConfirmTitle),
      description: t(($) => $.settings.members.resetSecondFactorConfirmDescription),
      confirmLabel: t(($) => $.settings.members.resetSecondFactorConfirm),
      onConfirm: () => resetMutation.mutate({ path: { workspaceId, membershipId: id } }),
    })

  return (
    <QueryBoundary fallback={<TableSkeleton />} errorTitle={t(($) => $.settings.members.loadError)}>
      <MembersTable
        workspaceId={workspaceId}
        canManage={canManage}
        canResetSecondFactor={canResetSecondFactor}
        roleChange={
          roleMutation.isPending
            ? {
                id: roleMutation.variables.path.membershipId,
                role: roleMutation.variables.body.role,
              }
            : null
        }
        onChangeRole={(id, role) =>
          roleMutation.mutate({ path: { workspaceId, membershipId: id }, body: { role } })
        }
        onResetSecondFactor={onResetSecondFactor}
        onDeactivate={onDeactivate}
        onReactivate={(id) =>
          reactivateMutation.mutate({ path: { workspaceId, membershipId: id } })
        }
        onDeleteForGood={onDeleteForGood}
      />
    </QueryBoundary>
  )
}
function MembersTable({
  workspaceId,
  canManage,
  canResetSecondFactor,
  roleChange,
  onChangeRole,
  onResetSecondFactor,
  onDeactivate,
  onReactivate,
  onDeleteForGood,
}: {
  workspaceId: string
  canManage: boolean
  canResetSecondFactor: boolean
  // The Role change being saved, if any.
  roleChange: { id: string; role: SiteMembershipRole } | null
  onChangeRole: (id: string, role: SiteMembershipRole) => void
  onResetSecondFactor: (id: string) => void
  onDeactivate: (member: SiteMembershipResource) => void
  onReactivate: (id: string) => void
  onDeleteForGood: (member: SiteMembershipResource) => void
}) {
  const { t } = useTranslation()
  const listOptions = siteMembershipsListOptions({ path: { workspaceId } })
  const [{ data: me }, { data: members }] = useSuspenseQueries({
    queries: [siteUserGetMeOptions(), listOptions],
  })

  return (
    <DataTable
      searchPlaceholder={t(($) => $.contacts.searchNameOrEmail)}
      refreshQueryKey={listOptions.queryKey}
      rowClick="none"
      data={members}
      columns={[
        {
          accessorKey: 'name',
          header: t(($) => $.settings.members.nameHeader),
          cell: ({ row: { original: record } }) =>
            record.deactivatedAt === null ? (
              record.name
            ) : (
              <Group gap="xs">
                {record.name}
                <Badge color="gray" variant="light">
                  {t(($) => $.settings.members.deactivatedBadge)}
                </Badge>
              </Group>
            ),
        },
        {
          accessorKey: 'email',
          header: t(($) => $.settings.members.emailLabel),
        },
        {
          accessorKey: 'role',
          header: t(($) => $.settings.members.roleLabel),
          cell: ({ row: { original: record } }) => {
            // A Deactivated member's Role cannot be changed.
            if (!canManage || record.deactivatedAt !== null) {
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
          accessorKey: 'source',
          header: t(($) => $.settings.members.sourceLabel),
          cell: ({ row: { original: record } }) =>
            t(($) => $.settings.members.source[record.source]),
        },
        {
          id: 'actions',
          header: '',
          meta: { type: 'actions' },
          cell: ({ row: { original: record } }) => {
            if (record.deactivatedAt !== null) {
              return canManage ? (
                <RowActionsMenu>
                  <Menu.Item
                    leftSection={<IconUserCheck size={16} />}
                    onClick={() => onReactivate(record.id)}
                  >
                    {t(($) => $.settings.members.reactivate)}
                  </Menu.Item>
                  <Menu.Divider />
                  <Menu.Item
                    leftSection={<IconTrash size={16} />}
                    onClick={() => onDeleteForGood(record)}
                  >
                    {t(($) => $.settings.members.deleteForGood)}
                  </Menu.Item>
                </RowActionsMenu>
              ) : null
            }
            const canReset = canResetSecondFactor && record.userId !== me.id
            return canManage || canReset ? (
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
                    onClick={() => onDeactivate(record)}
                  >
                    {t(($) => $.settings.members.deactivate)}
                  </Menu.Item>
                ) : null}
              </RowActionsMenu>
            ) : null
          },
        },
      ]}
      emptyState={<EmptyState title={t(($) => $.settings.members.membersEmpty)} />}
    />
  )
}
