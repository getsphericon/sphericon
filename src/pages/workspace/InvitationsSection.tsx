import {
  Alert,
  Button,
  Divider,
  EmptyState,
  List,
  Menu,
  Modal,
  Radio,
  Stack,
  Text,
} from '@mantine/core'
import { IconBan, IconSend } from '@tabler/icons-react'
import { useIsMutating, useSuspenseQuery } from '@tanstack/react-query'
import { compact } from 'es-toolkit'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { z } from 'zod'

import { CopyField } from '../../components/CopyField.tsx'
import { DataTable } from '../../components/DataTable.tsx'
import { Icon } from '../../components/Icon.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RoutedDialog } from '../../components/RoutedDialog.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { TableSkeleton } from '../../components/Skeletons.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  SiteCreateInvitationInput as zSiteCreateInvitationInput,
  SiteInvitableRole as zSiteInvitableRole,
} from '../../generated/site-orval/forms.ts'
import type {
  SiteCreateInvitationsResponse,
  SiteIssuedInvitation,
  SiteWorkspaceResource,
} from '../../generated/site-orval/models.ts'
import {
  getSiteInvitationsListSuspenseQueryOptions,
  getSiteInvitationsCreateMutationKey,
  useSiteInvitationsCreate,
  useSiteInvitationsDelete,
  useSiteInvitationsResend,
} from '../../generated/site-orval/site-invitations/site-invitations.ts'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { useRoleLabels } from '../../hooks/useRoleLabels.ts'
import { i18n } from '../../i18n.ts'
import { Route as listRoute } from '../../routes/workspaces/$workspaceId/settings/team/invitations.tsx'
import { Route as newRoute } from '../../routes/workspaces/$workspaceId/settings/team/invitations/new.tsx'
import { can } from '../../utils/permissions.ts'
import { workspaceOptions } from '../../utils/workspace.ts'
import { JoinLinkField } from './JoinLinkSection.tsx'
import { OneTimeSecret } from './OneTimeSecret.tsx'

const INVITABLE_ROLES = zSiteInvitableRole.options

// The form holds the addresses as typed in one box, which a text field can only hold as a string:
// the widget-shape exception to "no layer converts between the API and a form". The form's schema
// is the generated schema of the write with that one field read through its split, so the form's
// issues come out under the fields they name; the same split makes the body on send. The server
// trims and judges each address (ADR 0206, 0317).
const ADDRESS_SEPARATORS = /[\s,]+/

const addressesOf = (typed: string) => compact(typed.split(ADDRESS_SEPARATORS))

// An issue of the split list about one address comes out at `emails[i]`, a name no field renders,
// so it would show nowhere: it is read back onto the field itself, naming the address by its
// position, the way a refused write's `emails[i]` lands on it. The list's own issues (none given,
// too many) are at the field already.
const inviteSchema = zSiteCreateInvitationInput.extend({
  emails: z.string().transform((typed, ctx) => {
    const parsed = zSiteCreateInvitationInput.shape.emails.safeParse(addressesOf(typed))
    if (parsed.success) {
      return parsed.data
    }
    for (const issue of parsed.error.issues) {
      const [position] = issue.path
      ctx.addIssue({
        code: 'custom',
        message:
          typeof position === 'number'
            ? i18n.t(($) => $.settings.members.addressInvalid, {
                position: position + 1,
                reason: issue.message,
              })
            : issue.message,
      })
    }
    return z.NEVER
  }),
})

type InviteFormValues = z.input<typeof inviteSchema>

const blankInvitation: InviteFormValues = { emails: '', role: 'member' }

// NewInvitationModal is the form of Invitations over their tab, at an address of its own
// (ADR 0348). The new links stay in its state, shown once.
export function NewInvitationModal() {
  const { t } = useTranslation()
  const { workspaceId } = newRoute.useParams()
  const { data: workspace } = useSuspenseQuery(workspaceOptions(workspaceId))
  const [result, setResult] = useState<SiteCreateInvitationsResponse | null>(null)
  // The links are shown once, so the dialog stays until the invitations are answered.
  const pending = useIsMutating({ mutationKey: getSiteInvitationsCreateMutationKey() }) > 0

  return (
    <RoutedDialog
      list={listRoute.to}
      title={t(($) => $.settings.members.invite)}
      allowed={can(workspace, 'members:manage')}
      pending={pending}
      // Once sent, closing replaces the entry: Back does not return to the form.
      sent={result !== null}
    >
      {() =>
        result ? (
          <InviteResult result={result} />
        ) : (
          <InviteForm workspaceId={workspaceId} onInvited={setResult} />
        )
      }
    </RoutedDialog>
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
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const roleLabels = useRoleLabels()
  const form = useAppForm({
    defaultValues: blankInvitation,
    validators: {
      onDynamic: inviteSchema,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useSiteInvitationsCreate({
    mutation: {
      onSuccess: onInvited,
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.members.inviteError),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(value: InviteFormValues) {
    await mutation.mutateAsync({
      workspaceId,
      data: { emails: addressesOf(value.emails), role: value.role },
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
            <field.RadioGroupField label={t(($) => $.settings.members.roleLabel)} withBlockChildren>
              <Stack gap="xs">
                {INVITABLE_ROLES.map((role) => (
                  <Radio key={role} value={role} label={roleLabels[role]} />
                ))}
              </Stack>
            </field.RadioGroupField>
          )}
        </form.AppField>
        <Button type="submit" loading={mutation.isPending}>
          {t(($) => $.settings.members.invite)}
        </Button>
        <Divider />
        <JoinLinkField workspaceId={workspaceId} />
      </Stack>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={mutation.isPending} />
      </form.AppForm>
    </SaveForm>
  )
}

export function InvitationsSection({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  return (
    <QueryBoundary fallback={<TableSkeleton />} errorTitle={t(($) => $.settings.members.loadError)}>
      <InvitationsTable workspace={workspace} />
    </QueryBoundary>
  )
}

function InvitationsTable({ workspace }: { workspace: SiteWorkspaceResource }) {
  const actionFeedback = useMutationFeedback()

  const workspaceId = workspace.id
  const { t } = useTranslation()
  const roleLabels = useRoleLabels()
  const canManage = can(workspace, 'members:manage')
  const { formatDate } = useFormat()
  const listOptions = getSiteInvitationsListSuspenseQueryOptions(workspaceId)
  const { data: invites } = useSuspenseQuery(listOptions)
  const [resent, setResent] = useState<SiteIssuedInvitation | null>(null)
  const resend = useSiteInvitationsResend({
    mutation: {
      onSuccess: setResent,
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.members.resendError),
        ),
    },
  })
  const revokeMutation = useSiteInvitationsDelete({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.settings.members.revoked)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.members.revokeError),
        ),
    },
  })
  const onRevoke = useDeleteResource({
    title: t(($) => $.settings.members.revokeConfirmTitle),
    consequence: t(($) => $.settings.members.revokeConfirmDescription),
    confirmLabel: t(($) => $.settings.members.revoke),
    remove: (id) => revokeMutation.mutate({ workspaceId, invitationId: id }),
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
            cell: ({ row: { original: record } }) => roleLabels[record.role],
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
                    leftSection={<Icon icon={IconSend} />}
                    onClick={() => resend.mutate({ workspaceId, invitationId: record.id })}
                  >
                    {t(($) => $.settings.members.resend)}
                  </Menu.Item>
                  <Menu.Item
                    leftSection={<Icon icon={IconBan} />}
                    onClick={() => onRevoke(record.id, { name: record.email })}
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
