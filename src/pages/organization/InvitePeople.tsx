import { Alert, Button, Fieldset, List, Stack, Text } from '@mantine/core'
import { useIsMutating, useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { z } from 'zod'

import { CopyField } from '../../components/CopyField.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RoutedDialog } from '../../components/RoutedDialog.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { addressesOf, typedAddresses } from '../../forms/addresses.ts'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  SiteCreateOrganizationInvitationInput as zSiteCreateOrganizationInvitationInput,
  SiteInvitableRole as zSiteInvitableRole,
} from '../../generated/site-orval/forms.ts'
import type {
  SiteCreateOrganizationInvitationsResponse,
  SiteOrganizationWorkspaceResource,
} from '../../generated/site-orval/models.ts'
import {
  getSiteOrganizationInvitationsCreateMutationKey,
  useSiteOrganizationInvitationsCreate,
} from '../../generated/site-orval/site-organization-invitations/site-organization-invitations.ts'
import { getSiteOrganizationWorkspacesListSuspenseQueryOptions } from '../../generated/site-orval/site-organizations/site-organizations.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { useRoleLabels } from '../../hooks/useRoleLabels.ts'
import { i18n } from '../../i18n.ts'
import { Route as peopleRoute } from '../../routes/organizations/$organizationId/people.tsx'
import { Route as inviteRoute } from '../../routes/organizations/$organizationId/people/new.tsx'

const INVITABLE_ROLES = zSiteInvitableRole.options

// The form holds a Role or none for each Workspace offered; the body names those with one.
const inviteSchema = zSiteCreateOrganizationInvitationInput.extend({
  emails: typedAddresses(zSiteCreateOrganizationInvitationInput.shape.emails),
  workspaces: z
    .array(
      zSiteCreateOrganizationInvitationInput.shape.workspaces.element.extend({
        role: zSiteInvitableRole.nullable(),
      }),
    )
    .refine((places) => places.some((place) => place.role !== null), {
      error: () => i18n.t(($) => $.organization.people.workspaceRequired),
    }),
})

type InviteFormValues = z.input<typeof inviteSchema>

// InvitePeopleModal invites several addresses into several Workspaces at once, over the people list
// at an address of its own (ADR 0348, 0411). The new links stay in its state, shown once.
export function InvitePeopleModal() {
  const { t } = useTranslation()
  const { organizationId } = inviteRoute.useParams()
  const [result, setResult] = useState<SiteCreateOrganizationInvitationsResponse | null>(null)
  // The links are shown once, so the dialog stays until the invitations are answered.
  const pending =
    useIsMutating({ mutationKey: getSiteOrganizationInvitationsCreateMutationKey() }) > 0

  return (
    <RoutedDialog
      list={peopleRoute.to}
      title={t(($) => $.organization.people.invite)}
      pending={pending}
      // Once sent, closing replaces the entry: Back does not return to the form.
      sent={result !== null}
    >
      {() =>
        result ? (
          <InviteResult result={result} />
        ) : (
          <QueryBoundary
            fallback={<BlockSkeleton />}
            errorTitle={t(($) => $.organization.people.inviteError)}
          >
            <OfferedWorkspaces organizationId={organizationId} onInvited={setResult} />
          </QueryBoundary>
        )
      }
    </RoutedDialog>
  )
}

function InviteResult({ result }: { result: SiteCreateOrganizationInvitationsResponse }) {
  const { t } = useTranslation()
  return (
    <Stack>
      {result.invitations.length > 0 && (
        <Alert color="yellow" title={t(($) => $.settings.members.inviteUrlsNotice)}>
          <Stack>
            {result.invitations.map((issued) => (
              <CopyField key={issued.id} label={issued.email} value={issued.inviteUrl} />
            ))}
          </Stack>
        </Alert>
      )}
      {result.skipped.length > 0 && (
        <Alert color="gray" title={t(($) => $.settings.members.skippedTitle)}>
          <List>
            {result.skipped.map((skipped) => (
              <List.Item key={`${skipped.email} ${skipped.workspaceId}`}>
                {skipped.reason === 'deactivated_member'
                  ? t(($) => $.organization.people.skippedDeactivated, {
                      email: skipped.email,
                      workspace: skipped.workspaceName,
                    })
                  : t(($) => $.organization.people.skippedMember, {
                      email: skipped.email,
                      workspace: skipped.workspaceName,
                    })}
              </List.Item>
            ))}
          </List>
        </Alert>
      )}
    </Stack>
  )
}

// A suspended or deleted Workspace takes no new member, so it is not offered.
function OfferedWorkspaces({
  organizationId,
  onInvited,
}: {
  organizationId: string
  onInvited: (result: SiteCreateOrganizationInvitationsResponse) => void
}) {
  const { t } = useTranslation()
  const { data: workspaces } = useSuspenseQuery(
    getSiteOrganizationWorkspacesListSuspenseQueryOptions(organizationId),
  )
  const offered = workspaces.filter(
    ({ suspendedAt, discardedAt }) => suspendedAt === null && discardedAt === null,
  )
  return offered.length === 0 ? (
    <Text>{t(($) => $.organization.people.noWorkspaces)}</Text>
  ) : (
    <InviteForm organizationId={organizationId} workspaces={offered} onInvited={onInvited} />
  )
}

function InviteForm({
  organizationId,
  workspaces,
  onInvited,
}: {
  organizationId: string
  workspaces: SiteOrganizationWorkspaceResource[]
  onInvited: (result: SiteCreateOrganizationInvitationsResponse) => void
}) {
  const actionFeedback = useMutationFeedback()
  const { t } = useTranslation()
  const roleLabels = useRoleLabels()
  const roles = INVITABLE_ROLES.map((role) => ({ value: role, label: roleLabels[role] }))
  const blank: InviteFormValues = {
    emails: '',
    workspaces: workspaces.map(({ id }) => ({ workspaceId: id, role: null })),
  }
  const form = useAppForm({
    defaultValues: blank,
    validators: {
      onDynamic: inviteSchema,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useSiteOrganizationInvitationsCreate({
    mutation: {
      onSuccess: onInvited,
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.organization.people.inviteError),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(value: InviteFormValues) {
    await mutation.mutateAsync({
      organizationId,
      data: {
        emails: addressesOf(value.emails),
        workspaces: value.workspaces.flatMap(({ workspaceId, role }) =>
          role === null ? [] : [{ workspaceId, role }],
        ),
      },
    })
  }

  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <Stack>
        <form.AppField name="emails">
          {(field) => (
            <field.TextareaField
              label={t(($) => $.settings.members.emailsLabel)}
              description={t(($) => $.organization.people.emailsDescription)}
              autosize
              minRows={3}
              withAsterisk
              data-autofocus
            />
          )}
        </form.AppField>
        <Fieldset legend={t(($) => $.organization.people.workspacesColumn)}>
          <Stack gap="xs">
            {workspaces.map((workspace, index) => (
              <form.AppField key={workspace.id} name={`workspaces[${index}].role`}>
                {(field) => (
                  <field.SelectField
                    label={workspace.name}
                    placeholder={t(($) => $.organization.people.notInvited)}
                    data={roles}
                    clearable
                  />
                )}
              </form.AppField>
            ))}
            <form.AppField name="workspaces" mode="array">
              {(field) => <field.ErrorText />}
            </form.AppField>
          </Stack>
        </Fieldset>
        <Button type="submit" loading={mutation.isPending}>
          {t(($) => $.settings.members.invite)}
        </Button>
      </Stack>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={mutation.isPending} />
      </form.AppForm>
    </SaveForm>
  )
}
