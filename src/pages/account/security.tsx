import { Alert, Badge, Button, Code, Group, QRCode, SimpleGrid, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { z } from 'zod'

import { CopyTextButton } from '../../components/CopyTextButton.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteSecondFactorConfirmEnrollmentMutation,
  siteSecondFactorDisableMutation,
  siteSecondFactorGetStatusOptions,
  siteSecondFactorRegenerateRecoveryCodesMutation,
  siteSecondFactorStartEnrollmentMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  SiteSecondFactorEnrollment,
  SiteSecondFactorStartInput,
  SiteSecondFactorStatus,
} from '../../generated/site/types.gen.ts'
import {
  zSiteRecoveryCodesInput,
  zSiteSecondFactorConfirmInput,
  zSiteSecondFactorDisableInput,
  zSiteSecondFactorStartInput,
} from '../../generated/site/zod.gen.ts'
import { useActionModal } from '../../hooks/useActionModal.tsx'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as securityRoute } from '../../routes/account/security.tsx'
import { FormActions } from './FormActions.tsx'
import { LinkedIdentities } from './LinkedIdentities.tsx'
import { Passkeys } from './Passkeys.tsx'
import { ProofGate, ProofPasswordField } from './ProofGate.tsx'
import { proofPassword } from './proofPassword.ts'

// RecoveryCodes shows a fresh set once: the server never returns them again.
function RecoveryCodes({ codes, onDone }: { codes: string[]; onDone: () => void }) {
  const { t } = useTranslation()
  return (
    <Alert color="yellow" title={t(($) => $.security.recoveryCodesTitle)}>
      <Stack>
        <Text size="sm">{t(($) => $.security.recoveryCodesHint)}</Text>
        <SimpleGrid cols={{ base: 1, xs: 2 }} spacing="xs">
          {codes.map((code) => (
            <Code key={code}>{code}</Code>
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
    </Alert>
  )
}

// useRecoveryCodes runs the two mutations that issue Recovery codes, Confirm enrollment and
// Regenerate, and keeps the fresh set in the page's state. The modals that ask for the codes only
// call `mutate`: a confirmed Second factor refetches the status, which replaces the setup modal
// with the Enabled state before the codes arrive (useResourceMutation invalidates, then runs
// onDone), and a modal closed while its mutation is pending must not lose a set the server never
// returns again.
function useRecoveryCodes() {
  const { t } = useTranslation()
  const [codes, setCodes] = useState<string[] | null>(null)
  const confirm = useResourceMutation({
    mutation: siteSecondFactorConfirmEnrollmentMutation(),
    // The Workspaces carry the grace deadline of a Two-factor requirement, which
    // a confirmed Second factor lifts.
    successMessage: t(($) => $.security.enabledMessage),
    errorTitle: t(($) => $.security.confirmErrorTitle),
    onDone: (data) => setCodes(data.codes),
  })
  const regenerate = useResourceMutation({
    mutation: siteSecondFactorRegenerateRecoveryCodesMutation(),
    errorTitle: t(($) => $.security.regenerateErrorTitle),
    onDone: (data) => setCodes(data.codes),
  })
  return { codes, dismiss: () => setCodes(null), codeMutations: { confirm, regenerate } }
}

// The proof given when an enrollment started, which its confirmation carries again.
type Proof = SiteSecondFactorStartInput

// The page's mutations that issue Recovery codes, handed down to the modals that run them. They
// live in the page, not in the modals' forms, so a refusal of theirs is a toast.
type CodeMutations = ReturnType<typeof useRecoveryCodes>['codeMutations']

// Enrollment shows the pending secret (QR code and key) and confirms it with a
// code from the authenticator app and the proof given when it started. The page runs the
// confirmation and shows the Recovery codes it returns.
function Enrollment({
  enrollment,
  proof,
  confirm,
}: {
  enrollment: SiteSecondFactorEnrollment
  proof: Proof
  confirm: CodeMutations['confirm']
}) {
  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { code: '' },
    validators: { onChange: z.object({ code: zSiteSecondFactorConfirmInput.shape.code.min(1) }) },
    onSubmit: ({ value }) =>
      confirm.mutate({ body: { ...proof, ...value, enrollmentId: enrollment.enrollmentId } }),
  })
  // The page's confirmation may still be pending for an earlier enrollment, which this one's
  // Start replaced: only a confirmation of this one makes the button wait.
  const confirming =
    confirm.isPending && confirm.variables.body.enrollmentId === enrollment.enrollmentId

  return (
    <SaveForm form={form} pending={confirming}>
      <Stack>
        <Text size="sm">{t(($) => $.security.scanHint)}</Text>
        <QRCode value={enrollment.otpauthUri} aria-label={t(($) => $.security.qrAlt)} />
        <Text size="sm">{t(($) => $.security.keyHint)}</Text>
        <Group gap="xs">
          <Code>{enrollment.secret}</Code>
          <CopyTextButton
            value={enrollment.secret}
            variant="subtle"
            label={t(($) => $.security.copyKey)}
            copiedLabel={t(($) => $.security.copied)}
          />
        </Group>
        <form.AppField name="code">
          {(field) => <field.OneTimeCodeField label={t(($) => $.security.codeLabel)} />}
        </form.AppField>
        <Group justify="flex-end">
          <Button type="submit" loading={confirming}>
            {t(($) => $.security.confirmButton)}
          </Button>
        </Group>
      </Stack>
    </SaveForm>
  )
}

// SetUp enrolls the Second factor inside its modal: the proof first (the password, or nothing
// for a User with no password), then the pending secret to scan and confirm. Both enrollment
// steps require the proof, so a hijacked session cannot enroll.
function SetUp({
  passwordless,
  codeMutations,
  onCancel,
}: {
  passwordless: boolean
  codeMutations: CodeMutations
  onCancel: () => void
}) {
  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { currentPassword: '' },
    validators: {
      onChange: zSiteSecondFactorStartInput.extend({
        currentPassword: proofPassword(
          zSiteSecondFactorStartInput.shape.currentPassword,
          passwordless,
        ),
      }),
    },
    onSubmit: ({ value }) => save(value),
  })
  const [started, setStarted] = useState<{
    enrollment: SiteSecondFactorEnrollment
    proof: Proof
  } | null>(null)
  const start = useResourceMutation({
    mutation: siteSecondFactorStartEnrollmentMutation(),
    errorTitle: t(($) => $.security.startErrorTitle),
    form,
    onDone: (data, variables) => setStarted({ enrollment: data, proof: variables.body }),
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  function save(body: Proof) {
    start.mutate({ body })
  }

  if (started) {
    return (
      <Enrollment
        enrollment={started.enrollment}
        proof={started.proof}
        confirm={codeMutations.confirm}
      />
    )
  }
  return (
    <SaveForm form={form} pending={start.isPending}>
      <Stack>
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

// Disabled is the state without a Second factor: the setup opens in a modal, which the
// confirmed status replaces with Enabled.
function Disabled({
  passwordless,
  codeMutations,
}: {
  passwordless: boolean
  codeMutations: CodeMutations
}) {
  const { t } = useTranslation()
  const setUp = useActionModal(
    t(($) => $.security.setUpButton),
    (close) => <SetUp passwordless={passwordless} codeMutations={codeMutations} onCancel={close} />,
  )
  return (
    <Stack>
      <Text size="sm" c="dimmed">
        {t(($) => $.security.offDescription)}
      </Text>
      <Group justify="flex-end">
        <Button onClick={setUp.open}>{t(($) => $.security.setUpButton)}</Button>
      </Group>
      {setUp.modal}
    </Stack>
  )
}

// Regenerate replaces the Recovery codes once the proof is given; the page runs it and shows
// the fresh set.
function Regenerate({
  passwordless,
  regenerate,
  onCancel,
}: {
  passwordless: boolean
  regenerate: CodeMutations['regenerate']
  onCancel: () => void
}) {
  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { currentPassword: '' },
    validators: {
      onChange: zSiteRecoveryCodesInput.extend({
        currentPassword: proofPassword(zSiteRecoveryCodesInput.shape.currentPassword, passwordless),
      }),
    },
    onSubmit: ({ value }) => regenerate.mutate({ body: value }),
  })

  return (
    <SaveForm form={form} pending={regenerate.isPending}>
      <Stack>
        <Text size="sm">{t(($) => $.security.regenerateDescription)}</Text>
        <form.AppField name="currentPassword">
          {() => <ProofPasswordField passwordless={passwordless} data-autofocus />}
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
  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { currentPassword: '', code: '' },
    validators: {
      onChange: zSiteSecondFactorDisableInput.extend({
        currentPassword: proofPassword(
          zSiteSecondFactorDisableInput.shape.currentPassword,
          passwordless,
        ),
        code: zSiteSecondFactorDisableInput.shape.code.min(1),
      }),
    },
    onSubmit: ({ value }) => save(value),
  })
  const disable = useResourceMutation({
    mutation: siteSecondFactorDisableMutation(),
    successMessage: t(($) => $.security.disabledMessage),
    errorTitle: t(($) => $.security.disableErrorTitle),
    form,
    onDone: onClose,
  })
  function save(body: typeof form.state.values) {
    disable.mutate({ body })
  }

  return (
    <SaveForm form={form} pending={disable.isPending}>
      <Stack>
        <form.AppField name="currentPassword">
          {() => <ProofPasswordField passwordless={passwordless} data-autofocus />}
        </form.AppField>
        <form.AppField name="code">
          {(field) => <field.OneTimeCodeField label={t(($) => $.security.codeLabel)} recovery />}
        </form.AppField>
        <FormActions
          submitLabel={t(($) => $.security.disableButton)}
          destructive
          loading={disable.isPending}
          onCancel={onClose}
        />
      </Stack>
    </SaveForm>
  )
}

// Enabled is the state with a Second factor: regenerate the Recovery codes or disable it, each
// in a modal. The page puts the fresh codes in place of this state, its modals with it.
function Enabled({
  status,
  passwordless,
  codeMutations,
}: {
  status: SiteSecondFactorStatus
  passwordless: boolean
  codeMutations: CodeMutations
}) {
  const { t } = useTranslation()
  const regenerate = useActionModal(
    t(($) => $.security.regenerateTitle),
    (close) => (
      <Regenerate
        passwordless={passwordless}
        regenerate={codeMutations.regenerate}
        onCancel={close}
      />
    ),
  )
  const disable = useActionModal(
    t(($) => $.security.disableTitle),
    (close) => <Disable passwordless={passwordless} onClose={close} />,
  )

  return (
    <Stack>
      <Text size="sm">
        {t(($) => $.security.codesRemaining, { count: status.recoveryCodesRemaining })}
      </Text>
      <Group justify="flex-end">
        <Button variant="light" onClick={regenerate.open}>
          {t(($) => $.security.regenerateButton)}
        </Button>
        <Button color="red" variant="light" onClick={disable.open}>
          {t(($) => $.security.disableButton)}
        </Button>
      </Group>
      {regenerate.modal}
      {disable.modal}
    </Stack>
  )
}

// SecurityBody reads the Second factor's status and shows it behind the proof its steps need
// (ProofGate): for a User with no password whose proof is too old to count, the way to a fresh one
// comes first. The page's boundary shows the load and its failure.
function SecurityBody({ codeMutations }: { codeMutations: CodeMutations }) {
  const { t } = useTranslation()
  const status = useSuspenseQuery(siteSecondFactorGetStatusOptions()).data
  return (
    <ProofGate standing={status} hint={t(($) => $.security.providerLoginHint)}>
      {(passwordless) =>
        status.enabled ? (
          <Enabled status={status} passwordless={passwordless} codeMutations={codeMutations} />
        ) : (
          <Disabled passwordless={passwordless} codeMutations={codeMutations} />
        )
      }
    </ProofGate>
  )
}

// StatusBadge says whether the Second factor is on; it shows nothing until the status loads.
function StatusBadge() {
  const { t } = useTranslation()
  const status = useSuspenseQuery(siteSecondFactorGetStatusOptions()).data
  return (
    <Badge color={status.enabled ? 'teal' : 'gray'} variant="light">
      {status.enabled ? t(($) => $.security.on) : t(($) => $.security.off)}
    </Badge>
  )
}

// SecurityPage is the User's Second factor (ADR 0020): enroll an authenticator
// app, see the Recovery codes once, regenerate them, or disable the factor.
export function SecurityPage() {
  const { t } = useTranslation()
  // Why linking a provider account did not succeed, set by the server's callback.
  const { error: linkError } = securityRoute.useSearch()
  const { codes, dismiss, codeMutations } = useRecoveryCodes()

  return (
    <Stack maw={420}>
      <PageHeader title={t(($) => $.security.title)} />
      <PageHeader
        order={4}
        title={t(($) => $.security.twoFactorTitle)}
        rightSection={
          // The body's boundary below reports the load and its failure once.
          <QueryBoundary
            fallback={null}
            errorTitle={t(($) => $.security.loadErrorTitle)}
            renderError={() => null}
          >
            <StatusBadge />
          </QueryBoundary>
        }
      />

      {codes ? (
        <RecoveryCodes codes={codes} onDone={dismiss} />
      ) : (
        <QueryBoundary
          fallback={<BlockSkeleton />}
          errorTitle={t(($) => $.security.loadErrorTitle)}
        >
          <SecurityBody codeMutations={codeMutations} />
        </QueryBoundary>
      )}

      <Passkeys />

      <LinkedIdentities linkError={linkError} />
    </Stack>
  )
}
