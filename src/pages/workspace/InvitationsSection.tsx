import { EmptyState, Button, Menu, Modal, Stack } from '@mantine/core'
import { IconBan } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../components/DataTable.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { TableSkeleton } from '../../components/Skeletons.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteInvitationsCreateMutation,
  siteInvitationsDeleteMutation,
  siteInvitationsListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  SiteCreateInvitationInput,
  SiteWorkspaceResource,
} from '../../generated/site/types.gen.ts'
import { zSiteCreateInvitationInput, zSiteInvitableRole } from '../../generated/site/zod.gen.ts'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { can } from '../../utils/permissions.ts'
import { OneTimeSecret } from './OneTimeSecret.tsx'

const INVITABLE_ROLES = zSiteInvitableRole.options

const blankInvitation: SiteCreateInvitationInput = { email: '', role: 'member' }

export function InviteMemberModal({
  workspaceId,
  onClose,
}: {
  workspaceId: string
  onClose: () => void
}) {
  const { t } = useTranslation()
  const [inviteUrl, setInviteUrl] = useState<string | null>(null)

  return (
    <Modal opened onClose={onClose} title={t(($) => $.settings.members.invite)}>
      {inviteUrl ? (
        <OneTimeSecret title={t(($) => $.settings.members.inviteUrlNotice)} value={inviteUrl} />
      ) : (
        <InviteForm workspaceId={workspaceId} onInvited={setInviteUrl} />
      )}
    </Modal>
  )
}

// InviteForm sends the address as typed: the server trims it and judges it (ADR 0206).
function InviteForm({
  workspaceId,
  onInvited,
}: {
  workspaceId: string
  onInvited: (inviteUrl: string) => void
}) {
  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: blankInvitation,
    validators: {
      onDynamic: zSiteCreateInvitationInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useResourceMutation({
    mutation: siteInvitationsCreateMutation(),
    errorTitle: t(($) => $.settings.members.inviteError),
    form,
    onDone: (data) => onInvited(data.inviteUrl),
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(body: SiteCreateInvitationInput) {
    await mutation.mutateAsync({ path: { workspaceId }, body })
  }

  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <Stack>
        <form.AppField name="email">
          {(field) => (
            <field.TextField
              label={t(($) => $.settings.members.emailLabel)}
              type="email"
              withAsterisk
              data-autofocus
            />
          )}
        </form.AppField>
        <form.AppField name="role">
          {(field) => (
            <field.SelectField
              label={t(($) => $.settings.members.roleLabel)}
              allowDeselect={false}
              data={INVITABLE_ROLES}
            />
          )}
        </form.AppField>
        <Button type="submit" loading={mutation.isPending}>
          {t(($) => $.settings.members.invite)}
        </Button>
      </Stack>
    </SaveForm>
  )
}

export function InvitationsSection({ workspace }: { workspace: SiteWorkspaceResource }) {
  const workspaceId = workspace.id
  const { t } = useTranslation()
  const canManage = can(workspace, 'members:manage')

  const onRevoke = useDeleteResource({
    mutation: siteInvitationsDeleteMutation(),
    workspaceId,
    successMessage: t(($) => $.settings.members.revoked),
    errorTitle: t(($) => $.settings.members.revokeError),
    title: t(($) => $.settings.members.revokeConfirmTitle),
    consequence: t(($) => $.settings.members.revokeConfirmDescription),
  })

  return (
    <QueryBoundary fallback={<TableSkeleton />} errorTitle={t(($) => $.settings.members.loadError)}>
      <InvitationsTable workspaceId={workspaceId} canManage={canManage} onRevoke={onRevoke} />
    </QueryBoundary>
  )
}

function InvitationsTable({
  workspaceId,
  canManage,
  onRevoke,
}: {
  workspaceId: string
  canManage: boolean
  onRevoke: (id: string) => void
}) {
  const { t } = useTranslation()
  const { formatDate } = useFormat()
  const listOptions = siteInvitationsListOptions({ path: { workspaceId } })
  const { data: invites } = useSuspenseQuery(listOptions)
  return (
    <DataTable
      searchPlaceholder={t(($) => $.contacts.searchPlaceholder)}
      refreshQueryKey={listOptions.queryKey}
      rowClick="none"
      data={invites}
      columns={[
        {
          accessorKey: 'email',
          header: t(($) => $.settings.members.emailLabel),
        },
        {
          accessorKey: 'role',
          header: t(($) => $.settings.members.roleLabel),
        },
        {
          accessorKey: 'expiresAt',
          header: t(($) => $.settings.members.expires),
          cell: ({ row: { original: record } }) => formatDate(record.expiresAt),
        },
        {
          id: 'actions',
          header: '',
          meta: { type: 'actions' },
          cell: ({ row: { original: record } }) =>
            canManage ? (
              <RowActionsMenu>
                <Menu.Item
                  leftSection={<IconBan size={16} />}
                  color="red"
                  onClick={() => onRevoke(record.id)}
                >
                  {t(($) => $.settings.members.revoke)}
                </Menu.Item>
              </RowActionsMenu>
            ) : null,
        },
      ]}
      emptyState={<EmptyState title={t(($) => $.settings.members.invitationsEmpty)} />}
    />
  )
}
