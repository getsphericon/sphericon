import {
  Box,
  EmptyState,
  Alert,
  Button,
  Code,
  Group,
  Menu,
  Modal,
  Select,
  Stack,
  TextInput,
} from '@mantine/core'
import { useForm } from '@mantine/form'
import { useDisclosure } from '@mantine/hooks'
import { useSuspenseQuery } from '@tanstack/react-query'
import { DataTable } from 'mantine-datatable'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { CopyTextButton } from '../../components/CopyTextButton.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { TableSkeleton } from '../../components/Skeletons.tsx'
import {
  siteInvitationsCreateMutation,
  siteInvitationsDeleteMutation,
  siteInvitationsListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  SiteCreateInvitationInput,
  SiteWorkspaceResource,
} from '../../generated/site/types.gen.ts'
import { zSiteInvitableRole } from '../../generated/site/zod.gen.ts'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as destinationRoute } from '../../routes/workspaces/$workspaceId/settings/team.tsx'
import { can } from '../../utils/permissions.ts'
import type { FieldColumn } from '../../utils/tableColumns.ts'

const INVITABLE_ROLES = zSiteInvitableRole.options

export function InvitationsSection({ workspace }: { workspace: SiteWorkspaceResource }) {
  const workspaceId = workspace.id
  const { t } = useTranslation()
  const [inviteUrl, setInviteUrl] = useState<string | null>(null)
  const [inviteOpened, { open: openInvite, close }] = useDisclosure(false)
  const closeInvite = () => {
    close()
    setInviteUrl(null)
  }
  const canManage = can(workspace, 'members:manage')

  const form = useForm<SiteCreateInvitationInput>({
    initialValues: { email: '', role: 'member' },
  })

  const inviteMutation = useResourceMutation({
    mutation: siteInvitationsCreateMutation(),
    errorTitle: t(($) => $.settings.members.inviteError),
    onDone: (data) => {
      setInviteUrl(data.inviteUrl)
      form.reset()
    },
  })

  const onRevoke = useDeleteResource({
    mutation: siteInvitationsDeleteMutation(),
    workspaceId,
    successMessage: t(($) => $.settings.members.revoked),
    errorTitle: t(($) => $.settings.members.revokeError),
    title: t(($) => $.settings.members.revokeConfirmTitle),
    consequence: t(($) => $.settings.members.revokeConfirmDescription),
  })

  return (
    <Box>
      <Group justify="space-between" mb="sm">
        <AnchorLink to={destinationRoute.to} params={{ workspaceId }}>
          {t(($) => $.settings.members.membersTitle)}
        </AnchorLink>
        {canManage ? (
          <Button size="xs" onClick={openInvite}>
            {t(($) => $.settings.members.invite)}
          </Button>
        ) : null}
      </Group>

      <QueryBoundary
        fallback={<TableSkeleton />}
        errorTitle={t(($) => $.settings.members.loadError)}
      >
        <InvitationsTable workspaceId={workspaceId} canManage={canManage} onRevoke={onRevoke} />
      </QueryBoundary>

      <Modal
        opened={inviteOpened}
        onClose={closeInvite}
        title={t(($) => $.settings.members.invite)}
      >
        {inviteUrl ? (
          <Alert color="yellow" title={t(($) => $.settings.members.inviteUrlNotice)}>
            <Group align="center" gap="sm" wrap="nowrap">
              <Code>{inviteUrl}</Code>
              <CopyTextButton value={inviteUrl} size="compact-sm" />
            </Group>
          </Alert>
        ) : (
          <form
            onSubmit={form.onSubmit((values) =>
              inviteMutation.mutate({
                path: { workspaceId },
                body: { email: values.email.trim(), role: values.role },
              }),
            )}
          >
            <Stack>
              <TextInput
                label={t(($) => $.settings.members.emailLabel)}
                type="email"
                required
                data-autofocus
                {...form.getInputProps('email')}
              />
              <Select
                label={t(($) => $.settings.members.roleLabel)}
                allowDeselect={false}
                data={INVITABLE_ROLES}
                {...form.getInputProps('role')}
              />
              <Button type="submit" loading={inviteMutation.isPending}>
                {t(($) => $.settings.members.invite)}
              </Button>
            </Stack>
          </form>
        )}
      </Modal>
    </Box>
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
                  <Menu.Item color="red" onClick={() => onRevoke(record.id)}>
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
