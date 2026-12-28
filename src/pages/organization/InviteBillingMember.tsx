import { Alert, Button, Stack, Text } from '@mantine/core'
import { useIsMutating } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { CopyField } from '../../components/CopyField.tsx'
import { RoutedDialog } from '../../components/RoutedDialog.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { SiteCreateOrganizationBillingMemberInput as zSiteCreateOrganizationBillingMemberInput } from '../../generated/site-orval/forms.ts'
import type { SiteCreateOrganizationBillingMemberResponse } from '../../generated/site-orval/models.ts'
import {
  getSiteOrganizationBillingMembersCreateMutationKey,
  useSiteOrganizationBillingMembersCreate,
} from '../../generated/site-orval/site-organization-billing-members/site-organization-billing-members.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as peopleRoute } from '../../routes/organizations/$organizationId/people.tsx'
import { Route as inviteRoute } from '../../routes/organizations/$organizationId/people/billing-member.tsx'

// What an invite of one address came to: its link to copy, or the role given at once.
type Sent = SiteCreateOrganizationBillingMemberResponse & { email: string }

// InviteBillingMemberModal makes the holder of one address a Billing member (ADR 0411), over the
// people list at an address of its own (ADR 0348). A new link stays in its state, shown once.
export function InviteBillingMemberModal() {
  const { t } = useTranslation()
  const { organizationId } = inviteRoute.useParams()
  const [sent, setSent] = useState<Sent | null>(null)
  // The link is shown once, so the dialog stays until the invitation is answered.
  const pending =
    useIsMutating({ mutationKey: getSiteOrganizationBillingMembersCreateMutationKey() }) > 0

  return (
    <RoutedDialog
      list={peopleRoute.to}
      title={t(($) => $.organization.people.inviteBilling)}
      pending={pending}
      // Once sent, closing replaces the entry: Back does not return to the form.
      sent={sent !== null}
    >
      {() =>
        sent ? (
          <Result sent={sent} />
        ) : (
          <BillingMemberForm organizationId={organizationId} onSent={setSent} />
        )
      }
    </RoutedDialog>
  )
}

function Result({ sent }: { sent: Sent }) {
  const { t } = useTranslation()
  return sent.invitation === null ? (
    <Text>{t(($) => $.organization.people.billingGiven, { email: sent.email })}</Text>
  ) : (
    <Alert color="yellow" title={t(($) => $.settings.members.inviteUrlNotice)}>
      <CopyField label={sent.invitation.email} value={sent.invitation.inviteUrl} />
    </Alert>
  )
}

function BillingMemberForm({
  organizationId,
  onSent,
}: {
  organizationId: string
  onSent: (sent: Sent) => void
}) {
  const actionFeedback = useMutationFeedback()
  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { email: '' },
    validators: {
      onDynamic: zSiteCreateOrganizationBillingMemberInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value.email)),
    },
  })
  const mutation = useSiteOrganizationBillingMembersCreate({
    mutation: {
      onSuccess: (result, { data }) => onSent({ ...result, email: data.email }),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.organization.people.inviteError),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(email: string) {
    await mutation.mutateAsync({ organizationId, data: { email } })
  }

  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <Stack>
        <form.AppField name="email">
          {(field) => (
            <field.TextField
              label={t(($) => $.organization.people.billingEmailLabel)}
              description={t(($) => $.organization.people.billingDescription)}
              type="email"
              withAsterisk
              data-autofocus
            />
          )}
        </form.AppField>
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
