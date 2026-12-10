import { Badge, Button, EmptyState, Group, List, Menu, Modal, Select, Stack } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useRouter } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../components/DataTable.tsx'
import { PageHeader } from '../components/PageHeader.tsx'
import { QueryBoundary } from '../components/QueryBoundary.tsx'
import { ResourceActionsMenu } from '../components/ResourceActionsMenu.tsx'
import { TableSkeleton } from '../components/Skeletons.tsx'
import {
  staffMembersDisableMutation,
  staffMembersGrantMutation,
  staffMembersListOptions,
  staffMembersRevokeMutation,
} from '../generated/staff/@tanstack/react-query.gen.ts'
import { StaffPermission } from '../generated/staff/types.gen.ts'
import type { StaffMemberResource } from '../generated/staff/types.gen.ts'
import { useConfirmation } from '../hooks/useConfirmation.tsx'
import { useResourceMutation } from '../hooks/useResourceMutation.ts'
import { useStaffAccess } from './useStaffAccess.ts'
import { useStaffPermissionLabel } from './useStaffPermissionLabel.ts'
import { useStaffTOTPRetry } from './useStaffTOTPRetry.tsx'

function MemberPermissions({ member }: { member: StaffMemberResource }) {
  const { t } = useTranslation()
  const can = useStaffAccess()
  const label = useStaffPermissionLabel()
  const [selected, setSelected] = useState<StaffPermission | null>(null)
  const ask = useConfirmation()
  const totp = useStaffTOTPRetry()
  const grant = useResourceMutation({
    mutation: staffMembersGrantMutation(),
    errorTitle: t(($) => $.console.members.grantError),
    successMessage: t(($) => $.console.members.granted),
    handleError: (error, variables) => totp.handleError(error, () => grant.mutate(variables)),
    onDone: () => setSelected(null),
  })
  const revoke = useResourceMutation({
    mutation: staffMembersRevokeMutation(),
    errorTitle: t(($) => $.console.members.revokeError),
    successMessage: t(($) => $.console.members.revoked),
  })
  const grantable =
    !member.disabledAt && can(StaffPermission.STAFF_GRANTS_GRANT)
      ? Object.values(StaffPermission).filter(
          (permission) => can(permission) && !member.permissions.includes(permission),
        )
      : []
  const canRevoke = !member.disabledAt && can(StaffPermission.STAFF_GRANTS_REVOKE)

  function revokePermission(permission: StaffPermission) {
    ask({
      title: t(($) => $.console.members.revokeTitle),
      description: t(($) => $.console.members.revokeDescription, {
        email: member.email,
        permission: label(permission),
      }),
      confirmLabel: t(($) => $.console.members.revokeAction),
      onConfirm: () => revoke.mutate({ path: { id: member.id, permission } }),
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
                    size="xs"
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
        <Group align="end">
          <Select
            label={t(($) => $.console.members.permission)}
            value={selected}
            onChange={(value) =>
              setSelected(grantable.find((permission) => permission === value) ?? null)
            }
            data={grantable.map((permission) => ({ value: permission, label: label(permission) }))}
            searchable
          />
          <Button
            disabled={selected === null || !grantable.includes(selected)}
            loading={grant.isPending}
            onClick={() => {
              if (selected !== null) {
                grant.mutate({ path: { id: member.id, permission: selected } })
              }
            }}
          >
            {t(($) => $.console.members.grant)}
          </Button>
        </Group>
      )}
      {totp.dialog}
    </Stack>
  )
}

function MemberTable() {
  const { t } = useTranslation()
  const can = useStaffAccess()
  const ask = useConfirmation()
  const totp = useStaffTOTPRetry()
  const router = useRouter()
  const listOptions = staffMembersListOptions()
  const { data, isFetching } = useSuspenseQuery(listOptions)
  const [selected, setSelected] = useState<string>()
  const member = data.items.find(({ id }) => id === selected)
  const disable = useResourceMutation({
    mutation: staffMembersDisableMutation(),
    errorTitle: t(($) => $.console.members.disableError),
    successMessage: t(($) => $.console.members.disabledSuccess),
    handleError: (error, variables) => totp.handleError(error, () => disable.mutate(variables)),
    onDone: async () => router.invalidate(),
  })

  function disableAccount(target: StaffMemberResource) {
    ask({
      title: t(($) => $.console.members.disableTitle),
      description: t(($) => $.console.members.disableDescription, { email: target.email }),
      typedName: target.email,
      confirmLabel: t(($) => $.console.members.disable),
      onConfirm: () => disable.mutate({ path: { id: target.id } }),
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
              <Badge color={item.disabledAt ? 'gray' : 'green'} variant="light">
                {item.disabledAt
                  ? t(($) => $.console.members.disabled)
                  : t(($) => $.console.members.enabled)}
              </Badge>
            ),
          },
          {
            id: 'permissions',
            header: t(($) => $.console.members.permissions),
            cell: ({ row: { original: item } }) => (
              <Button
                aria-label={t(($) => $.console.members.permissionsFor, { email: item.email })}
                variant="subtle"
                size="xs"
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
              !item.disabledAt && can(StaffPermission.STAFF_MEMBERS_DISABLE) ? (
                <ResourceActionsMenu
                  label={t(($) => $.console.members.rowActions, { email: item.email })}
                >
                  <Menu.Item
                    color="red"
                    disabled={disable.isPending}
                    onClick={() => disableAccount(item)}
                  >
                    {t(($) => $.console.members.disable)}
                  </Menu.Item>
                </ResourceActionsMenu>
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
      {can(StaffPermission.STAFF_MEMBERS_READ) && (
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
