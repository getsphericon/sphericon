import { Alert, Button, Divider, EmptyState, List, Menu, Modal, Stack, Text } from '@mantine/core'
import { IconBan, IconSend } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { CopyField } from '../../components/CopyField.tsx'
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
  siteInvitationsResendMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  SiteCreateInvitationInput,
  SiteCreateInvitationsResponse,
  SiteIssuedInvitation,
  SiteWorkspaceResource,
} from '../../generated/site/types.gen.ts'
import { zSiteCreateInvitationInput, zSiteInvitableRole } from '../../generated/site/zod.gen.ts'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { can } from '../../utils/permissions.ts'
import { JoinLinkField } from './JoinLinkSection.tsx'
import { OneTimeSecret } from './OneTimeSecret.tsx'

const INVITABLE_ROLES = zSiteInvitableRole.options

// The form holds the addresses as typed in one box, which a text field can only hold as a string:
// the widget-shape exception to "no layer converts between the API and a form". They are split
// into the contract's list on send; the server trims and judges each (ADR 0206, 0317).
type InviteFormValues = Omit<SiteCreateInvitationInput, 'emails'> & { emails: string }

const blankInvitation: InviteFormValues = { emails: '', role: 'member' }

const ADDRESS_SEPARATORS = /[\s,]+/

// invitationOf is the contract's input of what the form holds: the addresses typed separated by
// commas, spaces or new lines, as the list the generated schema and the API take.
function invitationOf(value: InviteFormValues): SiteCreateInvitationInput {
  return {
    emails: value.emails.split(ADDRESS_SEPARATORS).filter((address) => address !== ''),
    role: value.role,
  }
}

export function InviteMemberModal({
  workspaceId,
  onClose,
}: {
  workspaceId: string
  onClose: () => void
}) {
  const { t } = useTranslation()
  const [result, setResult] = useState<SiteCreateInvitationsResponse | null>(null)

  return (
    <Modal opened onClose={onClose} title={t(($) => $.settings.members.invite)}>
      {result ? (
        <InviteResult result={result} />
      ) : (
        <InviteForm workspaceId={workspaceId} onInvited={setResult} />
      )}
    </Modal>
  )
}

// SkipReason says why an address was skipped. A reason this console does not know yet is shown
// as the server named it.
function SkipReason({ reason }: { reason: string }) {
  const { t } = useTranslation()
  switch (reason) {
    case 'already_member':
      return t(($) => $.settings.members.skipAlreadyMember)
    case 'deactivated_member':
      return t(($) => $.settings.members.skipDeactivatedMember)
    default:
      return reason
  }
}

// InviteResult shows every invited address with its Invitation link to copy, once, and the
// addresses skipped with the reason.
function InviteResult({ result }: { result: SiteCreateInvitationsResponse }) {
  const { t } = useTranslation()
  return (
    <Stack>
      {result.invitations.length > 0 && (
        <Alert color="yellow" title={t(($) => $.settings.members.inviteUrlsNotice)}>
          <Stack>
            {result.invitations.map((issued) => (
              <CopyField
                key={issued.resource.id}
                label={issued.resource.email}
                value={issued.inviteUrl}
              />
            ))}
          </Stack>
        </Alert>
      )}
      {result.skipped.length > 0 && (
        <Alert color="gray" title={t(($) => $.settings.members.skippedTitle)}>
          <List>
            {result.skipped.map((skipped) => (
              <List.Item key={skipped.email}>
                {skipped.email}: <SkipReason reason={skipped.reason} />
              </List.Item>
            ))}
          </List>
        </Alert>
      )}
    </Stack>
  )
}

// InviteForm sends the addresses as typed: the server trims each and judges it (ADR 0206).
function InviteForm({
  workspaceId,
  onInvited,
}: {
  workspaceId: string
  onInvited: (result: SiteCreateInvitationsResponse) => void
}) {
  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: blankInvitation,
    validators: {
      // The generated schema of the write judges the list, as it does every other form's values.
      onDynamic: ({ value }) => {
        const parsed = zSiteCreateInvitationInput.safeParse(invitationOf(value))
        return parsed.success
          ? undefined
          : { fields: Object.fromEntries(parsed.error.issues.map((i) => [i.path[0], i.message])) }
      },
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useResourceMutation({
    mutation: siteInvitationsCreateMutation(),
    errorTitle: t(($) => $.settings.members.inviteError),
    form,
    onDone: onInvited,
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(value: InviteFormValues) {
    await mutation.mutateAsync({
      path: { workspaceId },
      body: invitationOf(value),
    })
  }

  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <Stack>
        <form.AppField name="emails">
          {(field) => (
            <field.TextareaField
              label={t(($) => $.settings.members.emailsLabel)}
              description={t(($) => $.settings.members.emailsDescription)}
              autosize
              minRows={3}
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
        <Divider />
        <JoinLinkField workspaceId={workspaceId} />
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
  const [resent, setResent] = useState<SiteIssuedInvitation | null>(null)
  const resend = useResourceMutation({
    mutation: siteInvitationsResendMutation(),
    errorTitle: t(($) => $.settings.members.resendError),
    onDone: setResent,
  })
  return (
    <>
      <Modal
        opened={resent !== null}
        onClose={() => setResent(null)}
        title={t(($) => $.settings.members.resendTitle)}
      >
        {resent && (
          <Stack>
            <Text>{t(($) => $.settings.members.resendSent, { email: resent.resource.email })}</Text>
            <OneTimeSecret
              title={t(($) => $.settings.members.inviteUrlNotice)}
              value={resent.inviteUrl}
            />
          </Stack>
        )}
      </Modal>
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
                    leftSection={<IconSend size={16} />}
                    onClick={() => resend.mutate({ path: { workspaceId, id: record.id } })}
                  >
                    {t(($) => $.settings.members.resend)}
                  </Menu.Item>
                  <Menu.Item
                    leftSection={<IconBan size={16} />}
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
    </>
  )
}
