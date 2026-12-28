import { DataList, Stack, Switch, Text, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useId } from 'react'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { InlineHint } from '../../../components/InlineHint.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { Setting } from '../../../components/Setting.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { FormActions } from '../../../forms/FormActions.tsx'
import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { useAppForm } from '../../../forms/useAppForm.ts'
import { SiteUpdateConfirmationEmailInput as zSiteUpdateConfirmationEmailInput } from '../../../generated/site-orval/forms.ts'
import type {
  SiteConfirmationEmail,
  SiteSetConfirmedOptInInput,
  SiteWorkspaceResource,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteWorkspacesGetConfirmedOptInSuspenseQueryOptions,
  useSiteWorkspacesSetConfirmedOptIn,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { can } from '../../../utils/permissions.ts'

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

  const { data } = useSuspenseQuery(
    getSiteWorkspacesGetConfirmedOptInSuspenseQueryOptions(workspaceId),
  )
  const email = data.confirmationEmail
  const values: ConfirmationEmailValues = email
  const form = useAppForm({
    defaultValues: values,
    validators: {
      onDynamic: zSiteUpdateConfirmationEmailInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useSiteWorkspacesSetConfirmedOptIn({
    mutation: {
      onSuccess: () => {
        actionFeedback.success(t(($) => $.settings.saved))
        return onClose()
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.confirmedOptIn.saveErrorTitle),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(value: ConfirmationEmailValues) {
    await mutation.mutateAsync({
      workspaceId,
      data: { enabled: data.enabled, confirmationEmail: value },
    })
  }

  return (
    <>
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <Text variant="description" size="sm" c="dimmed">
            {t(($) => $.settings.confirmedOptIn.emailDescription)}
          </Text>
          <form.AppField name="fromEmail">
            {(field) => (
              <field.TextField
                type="email"
                label={t(($) => $.settings.confirmedOptIn.fromEmailLabel)}
                description={t(($) => $.settings.confirmedOptIn.fromEmailDescription)}
                withAsterisk
                data-autofocus
              />
            )}
          </form.AppField>
          <form.AppField name="fromName">
            {(field) => (
              <field.TextField
                label={t(($) => $.settings.confirmedOptIn.fromNameLabel)}
                placeholder={email.defaults.fromName}
              />
            )}
          </form.AppField>
          <form.AppField name="subject">
            {(field) => (
              <field.TextField
                label={t(($) => $.settings.confirmedOptIn.subjectLabel)}
                placeholder={email.defaults.subject}
              />
            )}
          </form.AppField>
          <form.AppField name="intro">
            {(field) => (
              <field.TextareaField
                label={t(($) => $.settings.confirmedOptIn.introLabel)}
                placeholder={email.defaults.intro}
                autosize
                minRows={3}
              />
            )}
          </form.AppField>
          <form.AppField name="buttonLabel">
            {(field) => (
              <field.TextField
                label={t(($) => $.settings.confirmedOptIn.buttonLabelLabel)}
                placeholder={email.defaults.buttonLabel}
              />
            )}
          </form.AppField>
          <form.AppField name="closing">
            {(field) => (
              <field.TextareaField
                label={t(($) => $.settings.confirmedOptIn.closingLabel)}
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

// The confirmation email and, after it, the switch that needs it, for an Owner or Admin: the page
// reads in the order it is set up. Turning the switch on asks them to affirm that the list they can
// email now consented, which is what grandfathers it (ADR 0013).
function ConfirmedOptInSettings({ workspace }: { workspace: SiteWorkspaceResource }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const confirm = useConfirmation()
  const mutation = useSiteWorkspacesSetConfirmedOptIn({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.settings.confirmedOptIn.saved)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.confirmedOptIn.errorTitle),
        ),
    },
  })
  const { data } = useSuspenseQuery(
    getSiteWorkspacesGetConfirmedOptInSuspenseQueryOptions(workspace.id),
  )
  const email = data.confirmationEmail
  const setUp = email.fromEmail !== ''
  const enabled = data.enabled
  const blocked = !enabled && !setUp
  const reasonId = useId()
  const set = (body: SiteSetConfirmedOptInInput) =>
    mutation.mutate({ workspaceId: workspace.id, data: body })

  return (
    <Stack gap="lg">
      <DataList labelWidth="max-content">
        <Setting
          label={t(($) => $.settings.confirmedOptIn.emailTitle)}
          value={setUp ? <ConfirmationEmailLines email={email} /> : null}
          editLabel={t(($) => $.settings.confirmedOptIn.editEmail)}
          errorTitle={t(($) => $.settings.confirmedOptIn.loadError)}
          renderForm={(close) => (
            <ConfirmationEmailForm workspaceId={workspace.id} onClose={close} />
          )}
        />
      </DataList>
      <Text size="sm">{t(($) => $.settings.confirmedOptIn.preferenceLink)}</Text>
      <Stack gap="xs">
        <Switch
          label={t(($) => $.settings.confirmedOptIn.switchLabel)}
          checked={enabled}
          // Turning it off is always offered; on needs the confirmation email (409 otherwise).
          disabled={mutation.isPending || blocked}
          // The reason it is off is not the switch's description, which says what it is, and
          // Mantine's label holds that description: it would join the switch's name.
          aria-describedby={blocked ? reasonId : undefined}
          onChange={(event) => {
            if (event.currentTarget.checked) {
              confirm({
                title: t(($) => $.settings.confirmedOptIn.affirmTitle),
                description: t(($) => $.settings.confirmedOptIn.affirmDescription),
                confirmLabel: t(($) => $.settings.confirmedOptIn.affirmConfirm),
                onConfirm: () => set({ enabled: true }),
              })
            } else if (data.consentStatementRequiredWithoutConfirmedOptIn) {
              // Turning it off can make the Consent statement required (ADR 0268): the same
              // dialog states it, and only when it is needed.
              confirm({
                title: t(($) => $.settings.confirmedOptIn.stateTitle),
                description: t(($) => $.settings.confirmedOptIn.stateDescription),
                confirmLabel: t(($) => $.settings.confirmedOptIn.stateConfirm),
                onConfirm: () => set({ enabled: false, statesConsent: true }),
              })
            } else {
              set({ enabled: false })
            }
          }}
        />
        {blocked ? (
          <InlineHint id={reasonId}>{t(($) => $.settings.confirmedOptIn.emailRequired)}</InlineHint>
        ) : null}
      </Stack>
    </Stack>
  )
}

// ConfirmedOptInSection holds the Workspace's confirmed opt-in policy (ADR 0013). Every member sees
// whether it is on; an Owner or Admin turns it on or off and sets up the confirmation email.
export function ConfirmedOptInSection({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  return (
    <Stack gap="xs">
      <Title order={2}>{t(($) => $.settings.confirmedOptIn.title)}</Title>
      <Text variant="description" size="sm" c="dimmed">
        {t(($) => $.settings.confirmedOptIn.description)}
      </Text>
      {can(workspace, 'workspace:update') ? (
        <QueryBoundary
          fallback={<BlockSkeleton />}
          errorTitle={t(($) => $.settings.confirmedOptIn.loadError)}
        >
          <ConfirmedOptInSettings workspace={workspace} />
        </QueryBoundary>
      ) : (
        <Text size="sm">
          {workspace.requireConfirmedOptIn
            ? t(($) => $.settings.confirmedOptIn.on)
            : t(($) => $.settings.confirmedOptIn.off)}
        </Text>
      )}
    </Stack>
  )
}
