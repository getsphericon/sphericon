import { Group, EmptyState, Menu, Select } from '@mantine/core'
import { IconShieldOff, IconTrash, IconUserCheck, IconUserMinus } from '@tabler/icons-react'
import { useSuspenseQueries } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../components/DataTable.tsx'
import { Icon } from '../../components/Icon.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { TableSkeleton } from '../../components/Skeletons.tsx'
import { StatusIndicator } from '../../components/StatusIndicator.tsx'
import { SiteMembershipRole as zSiteMembershipRole } from '../../generated/site-orval/forms.ts'
import type {
  SiteMembershipResource,
  SiteWorkspaceResource,
} from '../../generated/site-orval/models.ts'
import {
  getSiteMembershipsListSuspenseQueryOptions,
  useSiteMembershipsUpdate,
  useSiteMembershipsDeactivate,
  useSiteMembershipsDelete,
  useSiteMembershipsReactivate,
  useSiteMembershipsResetSecondFactor,
} from '../../generated/site-orval/site-memberships/site-memberships.ts'
import { getSiteUserGetMeSuspenseQueryOptions } from '../../generated/site-orval/site-user/site-user.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { useRoleLabels } from '../../hooks/useRoleLabels.ts'
import { can } from '../../utils/permissions.ts'

const MEMBER_ROLES = zSiteMembershipRole.options

export function MembersSection({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  return (
    <QueryBoundary fallback={<TableSkeleton />} errorTitle={t(($) => $.settings.members.loadError)}>
      <MembersTable workspace={workspace} />
    </QueryBoundary>
  )
}

// What a confirmation calls a member: a User may have no name, and then their row shows the address.
const nameOf = (member: SiteMembershipResource) => member.name || member.email

function MembersTable({ workspace }: { workspace: SiteWorkspaceResource }) {
  const actionFeedback = useMutationFeedback()

  const workspaceId = workspace.id
  const { t } = useTranslation()
  const roleLabels = useRoleLabels()
  const confirm = useConfirmation()
  const canManage = can(workspace, 'members:manage')
  const canResetSecondFactor = can(workspace, 'second_factor:manage')
  const listOptions = getSiteMembershipsListSuspenseQueryOptions(workspaceId)
  const [{ data: me }, { data: members }] = useSuspenseQueries({
    queries: [getSiteUserGetMeSuspenseQueryOptions(), listOptions],
  })

  const roleMutation = useSiteMembershipsUpdate({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.settings.members.roleUpdated)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.members.roleUpdateError),
        ),
    },
  })

  // Deactivation keeps the Membership and takes the access away; the member comes back by a
  // Reactivation, so it takes the simple confirmation (ADR 0318).
  const deactivateMutation = useSiteMembershipsDeactivate({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.settings.members.deactivated)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.members.deactivateError),
        ),
    },
  })
  // A member who made the Workspace's Join link ends it with their access: the dialog says so (ADR 0354).
  const withJoinLinkNote = (description: string, member: SiteMembershipResource) =>
    member.hasJoinLink
      ? `${description} ${t(($) => $.settings.members.joinLinkWillEnd)}`
      : description
  const onDeactivate = (member: SiteMembershipResource) =>
    confirm({
      title: t(($) => $.settings.members.deactivateConfirmTitle),
      name: nameOf(member),
      description: withJoinLinkNote(
        t(($) => $.settings.members.deactivateConfirmDescription),
        member,
      ),
      confirmLabel: t(($) => $.settings.members.deactivate),
      onConfirm: () => deactivateMutation.mutate({ workspaceId, membershipId: member.id }),
    })

  const deleteForGoodMutation = useSiteMembershipsDelete({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.settings.members.deletedForGood)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.members.deleteForGoodError),
        ),
    },
  })
  const onDeleteForGood = (member: SiteMembershipResource) =>
    confirm({
      title: t(($) => $.settings.members.deleteForGoodConfirmTitle),
      name: nameOf(member),
      description: withJoinLinkNote(
        t(($) => $.settings.members.deleteForGoodConfirmDescription),
        member,
      ),
      onConfirm: () => deleteForGoodMutation.mutate({ workspaceId, membershipId: member.id }),
    })

  const reactivateMutation = useSiteMembershipsReactivate({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.settings.members.reactivated)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.members.reactivateError),
        ),
    },
  })

  const resetMutation = useSiteMembershipsResetSecondFactor({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.settings.members.secondFactorReset)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.members.resetSecondFactorError),
        ),
    },
  })

  const onResetSecondFactor = (member: SiteMembershipResource) =>
    confirm({
      title: t(($) => $.settings.members.resetSecondFactorConfirmTitle),
      name: nameOf(member),
      description: t(($) => $.settings.members.resetSecondFactorConfirmDescription),
      confirmLabel: t(($) => $.settings.members.resetSecondFactorConfirm),
      onConfirm: () => resetMutation.mutate({ workspaceId, membershipId: member.id }),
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
                <StatusIndicator type="stopped">
                  {t(($) => $.settings.members.deactivatedBadge)}
                </StatusIndicator>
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
            const changing =
              roleMutation.isPending && roleMutation.variables.membershipId === record.id
            return (
              <Select
                size="xs"
                w={160}
                aria-label={t(($) => $.settings.members.roleLabel)}
                allowDeselect={false}
                data={MEMBER_ROLES.map((role) => ({ value: role, label: roleLabels[role] }))}
                value={changing ? roleMutation.variables.data.role : record.role}
                disabled={changing}
                loading={changing}
                onChange={(value) => {
                  if (value && value !== record.role) {
                    roleMutation.mutate({
                      workspaceId,
                      membershipId: record.id,
                      data: { role: value },
                    })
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
                    leftSection={<Icon icon={IconUserCheck} />}
                    onClick={() =>
                      reactivateMutation.mutate({ workspaceId, membershipId: record.id })
                    }
                  >
                    {t(($) => $.settings.members.reactivate)}
                  </Menu.Item>
                  <Menu.Divider />
                  <Menu.Item
                    leftSection={<Icon icon={IconTrash} />}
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
                    leftSection={<Icon icon={IconShieldOff} />}
                    color="orange"
                    onClick={() => onResetSecondFactor(record)}
                  >
                    {t(($) => $.settings.members.resetSecondFactor)}
                  </Menu.Item>
                ) : null}
                {canManage ? (
                  <Menu.Item
                    leftSection={<Icon icon={IconUserMinus} />}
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
