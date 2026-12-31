import { Button, Code, Group, Modal, SimpleGrid, Stack, Switch, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import type { ReactElement } from 'react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { AuthenticatorSetup } from '../../components/AuthenticatorSetup.tsx'
import { CopyTextButton } from '../../components/CopyTextButton.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { ProofGate, ProofPasswordField } from '../../components/ProofGate.tsx'
import { FormActions } from '../../forms/FormActions.tsx'
import { placeRefusals, refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  SiteSecondFactorConfirmInput as zSiteSecondFactorConfirmInput,
  SiteRecoveryCodesInput as zSiteRecoveryCodesInput,
  SiteSecondFactorDisableInput as zSiteSecondFactorDisableInput,
} from '../../generated/site-orval/forms.ts'
import type {
  SiteSecondFactorEnrollment,
  SiteSecondFactorStartInput,
} from '../../generated/site-orval/models.ts'
import {
  getSiteSecondFactorGetStatusSuspenseQueryOptions,
  useSiteSecondFactorConfirmEnrollment,
  useSiteSecondFactorRegenerateRecoveryCodes,
  useSiteSecondFactorStartEnrollment,
  useSiteSecondFactorDisable,
} from '../../generated/site-orval/site-second-factor/site-second-factor.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as securityRoute } from '../../routes/account/security.tsx'
import { LinkedIdentities } from './LinkedIdentities.tsx'
import { Passkeys } from './Passkeys.tsx'
import { SecurityBlock, SecurityRow, SecurityRows, SecuritySection } from './SecuritySection.tsx'

// RecoveryCodes shows a fresh set once: the server never returns them again.
function RecoveryCodes({ codes, onDone }: { codes: string[]; onDone: () => void }) {
  const { t } = useTranslation()
  return (
    <Stack>
      <Text variant="description">{t(($) => $.security.recoveryCodesHint)}</Text>
      <SimpleGrid cols={2} spacing="xs">
        {codes.map((code) => (
          <Code key={code} fz="sm" ta="center">
            {code}
          </Code>
        ))}
      </SimpleGrid>
      <Group justify="flex-end">
        <CopyTextButton
          value={codes.join('\n')}
          label={t(($) => $.security.copyCodes)}
          copiedLabel={t(($) => $.security.copied)}
        />
        <Button onClick={onDone}>{t(($) => $.security.savedCodes)}</Button>
      </Group>
    </Stack>
  )
}

// useRecoveryCodes runs the two mutations that issue Recovery codes, Confirm enrollment and
// Regenerate, and keeps the fresh set in the section's state, not in the modal's forms: a modal
// closed while its mutation is pending must not lose a set the server never returns again.
function useRecoveryCodes() {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const [codes, setCodes] = useState<string[] | null>(null)
  // Success belongs to the section. Only the submitting modal knows which fields
  // are still mounted when a refusal arrives.
  const confirm = useSiteSecondFactorConfirmEnrollment({
    mutation: {
      onSuccess: (data) => {
        setCodes(data.codes)
        actionFeedback.success(t(($) => $.security.enabledMessage))
      },
    },
  })
  const regenerate = useSiteSecondFactorRegenerateRecoveryCodes({
    mutation: {
      onSuccess: (data) => setCodes(data.codes),
    },
  })
  return { codes, dismiss: () => setCodes(null), confirm, regenerate }
}

// The proof given when an enrollment started, which its confirmation carries again.
type Proof = SiteSecondFactorStartInput

type CodeMutations = ReturnType<typeof useRecoveryCodes>

// Enrollment shows the pending secret (QR code and key) and confirms it with a
// code from the authenticator app and the proof given when it started. The section runs the
// confirmation and shows the Recovery codes it returns in the same modal.
function Enrollment({
  enrollment,
  proof,
  confirm,
  onCancel,
}: {
  enrollment: SiteSecondFactorEnrollment
  proof: Proof
  confirm: CodeMutations['confirm']
  onCancel: () => void
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { code: '' },
    validators: {
      onDynamic: zSiteSecondFactorConfirmInput.pick({ code: true }),
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, submitCode(value.code)),
    },
  })

  async function submitCode(code: string) {
    // A newer enrollment can confirm before this one settles. TanStack drops
    // per-call callbacks in that case, so handle this attempt's own promise.
    try {
      await confirm.mutateAsync({ data: { ...proof, code, enrollmentId: enrollment.enrollmentId } })
    } catch (error) {
      if (placeRefusals(form, error).fields.code) {
        form.setFieldValue('code', '', { dontValidate: true })
      }
      actionFeedback.error(
        error,
        t(($) => $.security.confirmErrorTitle),
        form,
      )
      throw error
    }
  }

  // The section's confirmation may still be pending for an earlier enrollment, which this one's
  // Start replaced: only a confirmation of this one makes the button wait.
  const confirming =
    confirm.isPending && confirm.variables.data.enrollmentId === enrollment.enrollmentId

  return (
    <Stack>
      <Text variant="description">{t(($) => $.security.scanHint)}</Text>
      <AuthenticatorSetup uri={enrollment.otpauthUri} secret={enrollment.secret} />
      <SaveForm form={form} pending={confirming}>
        <Stack>
          <form.AppField name="code">
            {(field) => (
              <field.OneTimeCodeField label={t(($) => $.security.codeLabel)} focusOnMount />
            )}
          </form.AppField>
          <FormActions
            submitLabel={t(($) => $.security.confirmButton)}
            loading={confirming}
            onCancel={onCancel}
          />
        </Stack>
      </SaveForm>
    </Stack>
  )
}

// SetUp enrolls the Second factor: the proof first (the password, or nothing for a User with no
// password), then the pending secret to scan and confirm. Both enrollment steps require the proof,
// so a hijacked session cannot enroll.
function SetUp({
  passwordless,
  confirm,
  onCancel,
}: {
  passwordless: boolean
  confirm: CodeMutations['confirm']
  onCancel: () => void
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { currentPassword: '' },
    validators: {
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const [started, setStarted] = useState<{
    enrollment: SiteSecondFactorEnrollment
    proof: Proof
  } | null>(null)
  const start = useSiteSecondFactorStartEnrollment({
    mutation: {
      onSuccess: (data, variables) => setStarted({ enrollment: data, proof: variables.data }),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.security.startErrorTitle),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(body: Proof) {
    await start.mutateAsync({ data: body })
  }

  if (started) {
    return (
      <Enrollment
        enrollment={started.enrollment}
        proof={started.proof}
        confirm={confirm}
        onCancel={onCancel}
      />
    )
  }
  return (
    <SaveForm form={form} pending={start.isPending}>
      <Stack>
        <Text variant="description">{t(($) => $.security.setUpDescription)}</Text>
        <form.AppField name="currentPassword">
          {() => <ProofPasswordField passwordless={passwordless} data-autofocus />}
        </form.AppField>
        <FormActions
          submitLabel={t(($) => $.actions.continue)}
          loading={start.isPending}
          onCancel={onCancel}
        />
      </Stack>
    </SaveForm>
  )
}

// Regenerate replaces the Recovery codes with the proof and a code; the section runs it and shows
// the fresh set in the same modal.
function Regenerate({
  passwordless,
  regenerate,
  onCancel,
}: {
  passwordless: boolean
  regenerate: CodeMutations['regenerate']
  onCancel: () => void
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { currentPassword: '', code: '' },
    validators: {
      // As in Disable: a User with no password holds it blank.
      onDynamic: zSiteRecoveryCodesInput.pick({ currentPassword: true, code: true }).required(),
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  // As in Enrollment: the form knows whether a refusal still has its field to show at. Once the dialog
  // is closed it has none, and the refusal shows as a toast.
  async function save(body: typeof form.state.values) {
    try {
      await regenerate.mutateAsync({ data: body })
    } catch (error) {
      actionFeedback.error(
        error,
        t(($) => $.security.regenerateErrorTitle),
        form,
      )
      throw error
    }
  }

  return (
    <SaveForm form={form} pending={regenerate.isPending}>
      <Stack>
        <Text variant="description">{t(($) => $.security.regenerateDescription)}</Text>
        <form.AppField name="currentPassword">
          {() => <ProofPasswordField passwordless={passwordless} data-autofocus />}
        </form.AppField>
        <form.AppField name="code">
          {(field) => <field.OneTimeCodeField label={t(($) => $.security.codeLabel)} recovery />}
        </form.AppField>
        <FormActions
          submitLabel={t(($) => $.security.regenerateButton)}
          loading={regenerate.isPending}
          onCancel={onCancel}
        />
      </Stack>
    </SaveForm>
  )
}

// Disable turns the Second factor off with the proof and a code.
function Disable({ passwordless, onClose }: { passwordless: boolean; onClose: () => void }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { currentPassword: '', code: '' },
    validators: {
      // The form holds the password blank for a User who has none, as the server reads it:
      // `required()` types the contract's optional field as the form holds it and adds no check.
      onDynamic: zSiteSecondFactorDisableInput
        .pick({ currentPassword: true, code: true })
        .required(),
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const disable = useSiteSecondFactorDisable({
    mutation: {
      onSuccess: () => {
        actionFeedback.success(t(($) => $.security.disabledMessage))
        return onClose()
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.security.disableErrorTitle),
          form,
        ),
    },
  })
  async function save(body: typeof form.state.values) {
    await disable.mutateAsync({ data: body })
  }

  return (
    <SaveForm form={form} pending={disable.isPending}>
      <Stack>
        <Text variant="description">{t(($) => $.security.disableDescription)}</Text>
        <form.AppField name="currentPassword">
          {() => <ProofPasswordField passwordless={passwordless} data-autofocus />}
        </form.AppField>
        <form.AppField name="code">
          {(field) => <field.OneTimeCodeField label={t(($) => $.security.codeLabel)} recovery />}
        </form.AppField>
        <FormActions
          submitLabel={t(($) => $.security.disableButton)}
          loading={disable.isPending}
          onCancel={onClose}
        />
      </Stack>
    </SaveForm>
  )
}

// The step of the Second factor its modal holds.
type Step = 'enable' | 'disable' | 'regenerate'

// TwoFactor is the User's Second factor (ADR 0020): a switch that turns it on or off, each in the
// section's modal, and while it is on the Recovery codes left with the way to new ones. The modal
// is the section's own, not a state's, so the status the confirmation refetches does not close it:
// it goes from the step to the fresh Recovery codes, and opens with them when the step was closed
// while its mutation was pending.
function TwoFactor() {
  const { t } = useTranslation()
  const status = useSuspenseQuery(getSiteSecondFactorGetStatusSuspenseQueryOptions()).data
  const [step, setStep] = useState<Step | null>(null)
  const { codes, dismiss, confirm, regenerate } = useRecoveryCodes()
  const close = () => setStep(null)

  // Each step asks for the proof first (ProofGate): a User with no password whose proof is too old
  // to count gets the way to a fresh one in its place.
  const steps: Record<Step, { title: string; form: (passwordless: boolean) => ReactElement }> = {
    enable: {
      title: t(($) => $.security.setUpTitle),
      form: (passwordless) => (
        <SetUp passwordless={passwordless} confirm={confirm} onCancel={close} />
      ),
    },
    disable: {
      title: t(($) => $.security.disableTitle),
      form: (passwordless) => <Disable passwordless={passwordless} onClose={close} />,
    },
    regenerate: {
      title: t(($) => $.security.regenerateTitle),
      form: (passwordless) => (
        <Regenerate passwordless={passwordless} regenerate={regenerate} onCancel={close} />
      ),
    },
  }
  // What the modal shows: the fresh Recovery codes over any step, or the step.
  function view(): { title: string; body: ReactElement } | null {
    if (codes) {
      return {
        title: t(($) => $.security.recoveryCodesTitle),
        body: (
          <RecoveryCodes
            codes={codes}
            onDone={() => {
              dismiss()
              close()
            }}
          />
        ),
      }
    }
    if (step) {
      return {
        title: steps[step].title,
        body: (
          <ProofGate
            standing={status}
            hint={t(($) => $.security.providerLoginHint)}
            returnTo={securityRoute.to}
          >
            {steps[step].form}
          </ProofGate>
        ),
      }
    }
    return null
  }
  const shown = view()
  // The codes are shown once: only "I have saved them" closes them, not a stray click or Escape.
  const closable = codes === null

  return (
    <SecurityBlock title={t(($) => $.security.twoFactorTitle)}>
      <SecurityRows
        rows={[
          <Switch
            key="app"
            label={t(($) => $.security.appLabel)}
            description={t(($) => $.security.appDescription)}
            checked={status.enabled}
            // The switch shows the stored status: its click opens the step that changes it.
            onChange={() => setStep(status.enabled ? 'disable' : 'enable')}
          />,
          status.enabled ? (
            <SecurityRow
              key="codes"
              label={t(($) => $.security.recoveryCodesLabel)}
              description={t(($) => $.security.codesRemaining, {
                count: status.recoveryCodesRemaining,
              })}
            >
              <Button variant="default" size="compact-sm" onClick={() => setStep('regenerate')}>
                {t(($) => $.security.regenerateButton)}
              </Button>
            </SecurityRow>
          ) : null,
        ]}
      />
      <Modal
        opened={shown !== null}
        onClose={close}
        title={shown?.title}
        withCloseButton={closable}
        closeOnClickOutside={closable}
        closeOnEscape={closable}
      >
        {shown?.body}
      </Modal>
    </SecurityBlock>
  )
}

// SecurityPage holds the ways the User signs in: the Second factor, the Passkeys and the linked
// provider accounts, each a section that loads on its own.
export function SecurityPage() {
  const { t } = useTranslation()
  // Why linking a provider account did not succeed, set by the server's callback.
  const { error: linkError } = securityRoute.useSearch()

  return (
    <Stack gap={0}>
      <PageHeader title={t(($) => $.security.title)} />
      <Stack gap="xl">
        <SecuritySection title={t(($) => $.security.twoFactorTitle)}>
          <TwoFactor />
        </SecuritySection>
        <Passkeys />
        <LinkedIdentities linkError={linkError} />
      </Stack>
    </Stack>
  )
}
