import { EmptyState, Button, Group, Menu, Modal, Stack } from '@mantine/core'
import { IconBan } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../components/DataTable.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { TableSkeleton } from '../../components/Skeletons.tsx'
import { TableRefresh } from '../../components/TableRefresh.tsx'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { showFieldErrors } from '../../forms/showFieldErrors.ts'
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
import type { FieldColumn } from '../../utils/tableColumns.ts'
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
        <OneTimeSecret
          title={t(($) => $.settings.members.inviteUrlNotice)}
          value={inviteUrl}
          copySize="compact-sm"
        />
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
    validators: { onChange: zSiteCreateInvitationInput },
    onSubmit: ({ value }) => save(value),
  })
  const mutation = useResourceMutation({
    mutation: siteInvitationsCreateMutation(),
    errorTitle: t(($) => $.settings.members.inviteError),
    form: { showFieldErrors: (error) => showFieldErrors(form, error) },
    onDone: (data) => onInvited(data.inviteUrl),
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  function save(body: SiteCreateInvitationInput) {
    mutation.mutate({ path: { workspaceId }, body })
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
    <Stack>
      <TableRefresh queryKey={siteInvitationsListOptions({ path: { workspaceId } }).queryKey} />
      <QueryBoundary
        fallback={<TableSkeleton />}
        errorTitle={t(($) => $.settings.members.loadError)}
      >
        <InvitationsTable workspaceId={workspaceId} canManage={canManage} onRevoke={onRevoke} />
      </QueryBoundary>
    </Stack>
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
  const { data: invites } = useSuspenseQuery(siteInvitationsListOptions({ path: { workspaceId } }))
  return (
    <DataTable
      minHeight={invites.length > 0 ? 0 : 200}
      withTableBorder
      records={invites}
      idAccessor="id"
      columns={[
        {
          accessor: 'email',
          title: t(($) => $.settings.members.emailLabel),
        } satisfies FieldColumn<(typeof invites)[number]>,
        {
          accessor: 'role',
          title: t(($) => $.settings.members.roleLabel),
        } satisfies FieldColumn<(typeof invites)[number]>,
        {
          accessor: 'expiresAt',
          title: t(($) => $.settings.members.expires),
          render: (record) => formatDate(record.expiresAt),
        },
        {
          accessor: 'actions',
          title: '',
          render: (record) =>
            canManage ? (
              <Group justify="flex-end">
                <RowActionsMenu>
                  <Menu.Item
                    leftSection={<IconBan size={16} />}
                    color="red"
                    onClick={() => onRevoke(record.id)}
                  >
                    {t(($) => $.settings.members.revoke)}
                  </Menu.Item>
                </RowActionsMenu>
              </Group>
            ) : null,
        },
      ]}
      emptyState={<EmptyState title={t(($) => $.settings.members.invitationsEmpty)} />}
    />
  )
}
