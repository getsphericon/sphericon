import { Box, Button, EmptyState, Group, List, Menu, Select, Stack, Modal } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { CloseGuard } from '../components/CloseGuard.tsx'
import { DataTable } from '../components/DataTable.tsx'
import { PageHeader } from '../components/PageHeader.tsx'
import { QueryBoundary } from '../components/QueryBoundary.tsx'
import { RowActionsMenu } from '../components/RowActionsMenu.tsx'
import { TableSkeleton } from '../components/Skeletons.tsx'
import { StatusIndicator } from '../components/StatusIndicator.tsx'
import { StaffPermission } from '../generated/staff-orval/models.ts'
import type { StaffMemberResource } from '../generated/staff-orval/models.ts'
import {
  getStaffMembersListSuspenseQueryOptions,
  useStaffMembersGrant,
  useStaffMembersRevoke,
  useStaffMembersDisable,
} from '../generated/staff-orval/staff-members/staff-members.ts'
import { useConfirmation } from '../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../hooks/useMutationFeedback.ts'
import { useStaffAccess } from './useStaffAccess.ts'
import { useStaffPermissionLabel } from './useStaffPermissionLabel.ts'
import { useStaffTOTPRetry } from './useStaffTOTPRetry.tsx'

function MemberPermissions({ member }: { member: StaffMemberResource }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const can = useStaffAccess()
  const label = useStaffPermissionLabel()
  const [selected, setSelected] = useState<StaffPermission | null>(null)
  const ask = useConfirmation()
  const totp = useStaffTOTPRetry()
  const grant = useStaffMembersGrant({
    mutation: {
      onSuccess: () => {
        actionFeedback.success(t(($) => $.console.members.granted))
        setSelected(null)
      },
      onError: (error, variables) => {
        if (!totp.handleError(error, () => grant.mutate(variables))) {
          actionFeedback.error(
            error,
            t(($) => $.console.members.grantError),
          )
        }
      },
    },
  })
  const revoke = useStaffMembersRevoke({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.console.members.revoked)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.console.members.revokeError),
        ),
    },
  })
  const grantable =
    !member.disabledAt && can(StaffPermission.staff_grantsgrant)
      ? Object.values(StaffPermission).filter(
          (permission) => can(permission) && !member.permissions.includes(permission),
        )
      : []
  // A pick that stopped being grantable is no pick.
  const chosen = grantable.find((permission) => permission === selected)
  const canRevoke = !member.disabledAt && can(StaffPermission.staff_grantsrevoke)

  function revokePermission(permission: StaffPermission) {
    ask({
      title: t(($) => $.console.members.revokeTitle),
      // The record is one member's permission: the row is the permission, on that member's dialog.
      name: `${member.email} · ${label(permission)}`,
      description: t(($) => $.console.members.revokeDescription),
      confirmLabel: t(($) => $.console.members.revokeAction),
      onConfirm: () => revoke.mutate({ memberId: member.id, permission }),
    })
  }

  return (
    <Stack>
      {member.permissions.length > 0 ? (
        <List spacing="xs" size="sm">
          {member.permissions.map((permission) => (
            <List.Item key={permission}>
              <Group gap="xs">
                {label(permission)}
                {canRevoke && (
                  <Button
                    aria-label={t(($) => $.console.members.revoke, {
                      permission: label(permission),
                    })}
                    variant="subtle"
                    size="compact-sm"
                    disabled={revoke.isPending}
                    onClick={() => revokePermission(permission)}
                  >
                    {t(($) => $.console.members.revokeAction)}
                  </Button>
                )}
              </Group>
            </List.Item>
          ))}
        </List>
      ) : (
        <EmptyState title={t(($) => $.console.members.noPermissions)} />
      )}
      {grantable.length > 0 && (
        <Select
          label={t(($) => $.console.members.permission)}
          value={selected}
          onChange={(value) =>
            setSelected(grantable.find((permission) => permission === value) ?? null)
          }
          data={grantable.map((permission) => ({ value: permission, label: label(permission) }))}
          searchable
          inputContainer={(input) => (
            <Group gap="xs" wrap="nowrap">
              <Box flex={1}>{input}</Box>
              <Button
                disabled={!chosen}
                loading={grant.isPending}
                onClick={() => {
                  if (chosen) {
                    grant.mutate({ memberId: member.id, permission: chosen })
                  }
                }}
              >
                {t(($) => $.console.members.grant)}
              </Button>
            </Group>
          )}
        />
      )}
      {/* A permission picked and not granted is what closing the dialog would drop. */}
      <CloseGuard unsaved={chosen !== undefined && !grant.isPending} />
      {totp.dialog}
    </Stack>
  )
}

function MemberTable() {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const can = useStaffAccess()
  const ask = useConfirmation()
  const totp = useStaffTOTPRetry()
  const listOptions = getStaffMembersListSuspenseQueryOptions()
  const { data, isFetching } = useSuspenseQuery(listOptions)
  const [selected, setSelected] = useState<string>()
  const member = data.items.find(({ id }) => id === selected)
  const disable = useStaffMembersDisable({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.console.members.disabledSuccess)),
      onError: (error, variables) => {
        if (!totp.handleError(error, () => disable.mutate(variables))) {
          actionFeedback.error(
            error,
            t(($) => $.console.members.disableError),
          )
        }
      },
    },
  })

  function disableAccount(target: StaffMemberResource) {
    ask({
      title: t(($) => $.console.members.disableTitle),
      description: t(($) => $.console.members.disableDescription),
      typedName: target.email,
      confirmLabel: t(($) => $.console.members.disable),
      onConfirm: () => disable.mutate({ memberId: target.id }),
    })
  }

  return (
    <>
      <DataTable
        refreshQueryKey={listOptions.queryKey}
        withTableBorder
        loading={isFetching}
        loadingVariant="bar"
        data={data.items}
        rowClick="none"
        getRowId={(item) => item.id}
        columns={[
          { accessorKey: 'email', header: t(($) => $.console.login.emailLabel) },
          {
            id: 'status',
            header: t(($) => $.console.members.status),
            cell: ({ row: { original: item } }) => (
              <StatusIndicator type={item.disabledAt ? 'stopped' : 'success'}>
                {item.disabledAt
                  ? t(($) => $.console.members.disabled)
                  : t(($) => $.console.members.enabled)}
              </StatusIndicator>
            ),
          },
          {
            id: 'permissions',
            header: t(($) => $.console.members.permissions),
            cell: ({ row: { original: item } }) => (
              <Button
                aria-label={t(($) => $.console.members.permissionsFor, { email: item.email })}
                variant="subtle"
                size="compact-sm"
                onClick={() => setSelected(item.id)}
              >
                {t(($) => $.console.members.permissions)}
              </Button>
            ),
          },
          {
            id: 'actions',
            header: t(($) => $.table.actions),
            cell: ({ row: { original: item } }) =>
              !item.disabledAt && can(StaffPermission.staff_membersdisable) ? (
                <RowActionsMenu>
                  <Menu.Item disabled={disable.isPending} onClick={() => disableAccount(item)}>
                    {t(($) => $.console.members.disable)}
                  </Menu.Item>
                </RowActionsMenu>
              ) : null,
          },
        ]}
        emptyState={<EmptyState title={t(($) => $.console.members.empty)} />}
      />
      <Modal
        opened={member !== undefined}
        onClose={() => setSelected(undefined)}
        title={member && t(($) => $.console.members.permissionsFor, { email: member.email })}
      >
        {member && <MemberPermissions key={member.id} member={member} />}
      </Modal>
      {totp.dialog}
    </>
  )
}

export function ConsoleMembersPage() {
  const { t } = useTranslation()
  const can = useStaffAccess()

  return (
    <Stack>
      <PageHeader title={t(($) => $.console.members.title)} />
      {can(StaffPermission.staff_membersread) && (
        <QueryBoundary
          fallback={<TableSkeleton />}
          errorTitle={t(($) => $.console.members.loadError)}
        >
          <MemberTable />
        </QueryBoundary>
      )}
    </Stack>
  )
}
