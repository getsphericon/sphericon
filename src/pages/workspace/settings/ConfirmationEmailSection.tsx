import { DataList, Stack, Text, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { Setting } from '../../../components/Setting.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { FormActions } from '../../../forms/FormActions.tsx'
import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { useAppForm } from '../../../forms/useAppForm.ts'
import { SiteUpdateConfirmationEmailInput as zSiteUpdateConfirmationEmailInput } from '../../../generated/site-orval/forms.ts'
import type { SiteConfirmationEmail } from '../../../generated/site-orval/models.ts'
import {
  getSiteWorkspacesGetConfirmationEmailSuspenseQueryOptions,
  useSiteWorkspacesSetConfirmationEmail,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { confirmationEmailAnchor } from '../../../utils/settingAnchors.ts'

// The confirmation email as the form holds it: its update's input, which the read is (ADR 0206).
// A blank name, subject or other text shows, and goes out as, its default.
type ConfirmationEmailValues = z.input<typeof zSiteUpdateConfirmationEmailInput>

// The confirmation email's form (ADR 0013), set up by an Owner or Admin. Its fields are one setting:
// the update needs the From address whichever field changes.
function ConfirmationEmailForm({
  workspaceId,
  onClose,
}: {
  workspaceId: string
  onClose: () => void
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()

  const { data: email } = useSuspenseQuery(
    getSiteWorkspacesGetConfirmationEmailSuspenseQueryOptions(workspaceId),
  )
  const values: ConfirmationEmailValues = email
  const form = useAppForm({
    defaultValues: values,
    validators: {
      onDynamic: zSiteUpdateConfirmationEmailInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useSiteWorkspacesSetConfirmationEmail({
    mutation: {
      onSuccess: () => {
        actionFeedback.success(t(($) => $.settings.saved))
        return onClose()
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.confirmationEmail.saveErrorTitle),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(value: ConfirmationEmailValues) {
    await mutation.mutateAsync({
      workspaceId,
      data: value,
    })
  }

  return (
    <>
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <Text variant="description" size="sm" c="dimmed">
            {t(($) => $.settings.confirmationEmail.description)}
          </Text>
          <form.AppField name="fromEmail">
            {(field) => (
              <field.TextField
                type="email"
                label={t(($) => $.settings.confirmationEmail.fromEmailLabel)}
                description={t(($) => $.settings.confirmationEmail.fromEmailDescription)}
                withAsterisk
                data-autofocus
              />
            )}
          </form.AppField>
          <form.AppField name="fromName">
            {(field) => (
              <field.TextField
                label={t(($) => $.settings.confirmationEmail.fromNameLabel)}
                placeholder={email.defaults.fromName}
              />
            )}
          </form.AppField>
          <form.AppField name="subject">
            {(field) => (
              <field.TextField
                label={t(($) => $.settings.confirmationEmail.subjectLabel)}
                placeholder={email.defaults.subject}
              />
            )}
          </form.AppField>
          <form.AppField name="intro">
            {(field) => (
              <field.TextareaField
                label={t(($) => $.settings.confirmationEmail.introLabel)}
                placeholder={email.defaults.intro}
                autosize
                minRows={3}
              />
            )}
          </form.AppField>
          <form.AppField name="buttonLabel">
            {(field) => (
              <field.TextField
                label={t(($) => $.settings.confirmationEmail.buttonLabelLabel)}
                placeholder={email.defaults.buttonLabel}
              />
            )}
          </form.AppField>
          <form.AppField name="closing">
            {(field) => (
              <field.TextareaField
                label={t(($) => $.settings.confirmationEmail.closingLabel)}
                placeholder={email.defaults.closing}
                autosize
                minRows={2}
              />
            )}
          </form.AppField>
          <FormActions onCancel={onClose} loading={mutation.isPending} />
        </Stack>
      </SaveForm>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={mutation.isPending} />
      </form.AppForm>
    </>
  )
}

// What the confirmation email sends: its sender, subject, introduction, button label and closing
// line, a blank one as its default, which is what goes out.
function ConfirmationEmailLines({ email }: { email: SiteConfirmationEmail }) {
  return (
    <Stack gap={0}>
      <Text size="sm">{`${email.fromName || email.defaults.fromName} <${email.fromEmail}>`}</Text>
      <Text size="sm">{email.subject || email.defaults.subject}</Text>
      <Text size="sm">{email.intro || email.defaults.intro}</Text>
      <Text size="sm">{email.buttonLabel || email.defaults.buttonLabel}</Text>
      <Text size="sm">{email.closing || email.defaults.closing}</Text>
    </Stack>
  )
}

// ConfirmationEmailSection is the confirmation email of the Workspace (ADR 0013), for an Owner or
// Admin, who set it up.
export function ConfirmationEmailSection({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  return (
    <Stack gap="xs" id={confirmationEmailAnchor}>
      <Title order={2}>{t(($) => $.settings.confirmationEmail.title)}</Title>
      <Text variant="description" size="sm" c="dimmed">
        {t(($) => $.settings.confirmationEmail.preferenceLink)}
      </Text>
      <QueryBoundary
        fallback={<BlockSkeleton />}
        errorTitle={t(($) => $.settings.confirmationEmail.loadError)}
      >
        <ConfirmationEmail workspaceId={workspaceId} />
      </QueryBoundary>
    </Stack>
  )
}

function ConfirmationEmail({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const { data: email } = useSuspenseQuery(
    getSiteWorkspacesGetConfirmationEmailSuspenseQueryOptions(workspaceId),
  )
  return (
    <DataList labelWidth="max-content">
      <Setting
        label={t(($) => $.settings.confirmationEmail.title)}
        value={email.fromEmail === '' ? null : <ConfirmationEmailLines email={email} />}
        editLabel={t(($) => $.settings.confirmationEmail.edit)}
        errorTitle={t(($) => $.settings.confirmationEmail.loadError)}
        renderForm={(close) => <ConfirmationEmailForm workspaceId={workspaceId} onClose={close} />}
      />
    </DataList>
  )
}
