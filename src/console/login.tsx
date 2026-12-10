import { Alert, Anchor, Button, Group, Loader, QRCode, Stack, Text } from '@mantine/core'
import { useMutation } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { CenteredLayout } from '../components/CenteredLayout.tsx'
import { CopyField } from '../components/CopyField.tsx'
import { PageHeader } from '../components/PageHeader.tsx'
import { SaveForm } from '../forms/SaveForm.tsx'
import { submitForm } from '../forms/submitForm.ts'
import { useAppForm } from '../forms/useAppForm.ts'
import {
  staffAuthLoginMutation,
  staffAuthSecondFactorMutation,
} from '../generated/staff/@tanstack/react-query.gen.ts'
import type {
  StaffEnrolment,
  StaffLoginInput,
  StaffLoginResult,
} from '../generated/staff/types.gen.ts'
import { useApiErrorMessage } from '../hooks/useApiErrorMessage.ts'
import { useNotify } from '../hooks/useNotify.ts'
import { Route as consoleHomeRoute } from '../routes/console/_authed/index.tsx'

// What the password step granted: a code to enter, plus the secret to add to an
// authenticator app when the Staff member has no TOTP yet (first login).
interface CodeStep {
  challenge: string
  expiresAt: number
  enrolment: StaffEnrolment | undefined
}

export function ConsoleLoginPage() {
  const { t } = useTranslation()
  const notify = useNotify()
  const navigate = useNavigate()
  const apiErrorMessage = useApiErrorMessage()

  const form = useAppForm({
    defaultValues: { email: '', password: '' },
    onSubmit: ({ value }) => logIn(value),
  })
  const [step, setStep] = useState<CodeStep | null>(null)
  const [expired, setExpired] = useState(false)
  const firstDigit = useRef<HTMLInputElement>(null)
  const codeForm = useAppForm({
    defaultValues: { code: '' },
    onSubmit: ({ value }) => verify(value.code),
  })

  const showError = (error: unknown) => {
    notify({
      outcome: 'error',
      title: t(($) => $.console.login.errorTitle),
      message: apiErrorMessage(
        error,
        t(($) => $.console.login.errorMessage),
      ),
    })
  }

  const loginMutation = useMutation({
    ...staffAuthLoginMutation(),
    onSuccess: (result: StaffLoginResult) => {
      form.setFieldValue('password', '')
      setExpired(false)
      setStep({
        challenge: result.challenge,
        enrolment: result.enrolment,
        expiresAt: performance.now() + result.challengeLifetimeSeconds * 1000,
      })
    },
    onError: (error) => {
      form.setFieldValue('password', '')
      showError(error)
    },
  })

  const secondStepMutation = useMutation({
    ...staffAuthSecondFactorMutation(),
    onSuccess: async () => navigate({ to: consoleHomeRoute.to }),
    onError: (error) => {
      codeForm.setFieldValue('code', '')
      showError(error)
    },
  })

  useEffect(() => {
    if (step && !secondStepMutation.isPending) {
      firstDigit.current?.focus()
    }
  }, [step, secondStepMutation.isPending])

  useEffect(() => {
    if (!step || secondStepMutation.isPending) {
      return undefined
    }
    const timer = setTimeout(
      () => {
        setStep(null)
        setExpired(true)
        codeForm.reset()
      },
      Math.max(0, step.expiresAt - performance.now()),
    )
    return () => clearTimeout(timer)
  }, [step, codeForm, secondStepMutation.isPending])

  // Each form's submit and its mutation name each other: a function declaration is hoisted.
  function logIn(body: StaffLoginInput) {
    loginMutation.mutate({ body })
  }
  function verify(code: string) {
    if (step && !secondStepMutation.isPending && /^\d{6}$/.test(code)) {
      secondStepMutation.mutate({ body: { challenge: step.challenge, code } })
    }
  }

  const startOver = () => {
    setStep(null)
    codeForm.reset()
  }

  if (step) {
    const { enrolment } = step
    // Reset PinInput after a refusal so a second whole-code paste fires onComplete again.
    const codeInputKey = secondStepMutation.isError ? secondStepMutation.submittedAt : 0
    return (
      <CenteredLayout maw={400}>
        <PageHeader
          title={
            enrolment
              ? t(($) => $.console.login.enrolmentTitle)
              : t(($) => $.console.login.secondStepTitle)
          }
        />
        <Text size="sm" c="dimmed">
          {enrolment
            ? t(($) => $.console.login.enrolmentDescription)
            : t(($) => $.console.login.secondStepDescription)}
        </Text>

        {enrolment ? (
          <Stack align="center" gap="xs">
            <QRCode value={enrolment.uri} aria-label={t(($) => $.console.login.qrAlt)} />
            <CopyField label={t(($) => $.console.login.secretLabel)} value={enrolment.secret} />
          </Stack>
        ) : null}

        <SaveForm form={codeForm} pending={secondStepMutation.isPending}>
          <Stack>
            <codeForm.AppField name="code">
              {(field) => (
                <field.OneTimeCodeField
                  key={codeInputKey}
                  label={t(($) => $.console.login.codeLabel)}
                  onComplete={() => void submitForm(codeForm)}
                  inputRef={firstDigit}
                />
              )}
            </codeForm.AppField>
            <Group justify="space-between" align="center">
              <Anchor component="button" type="button" size="sm" onClick={startOver}>
                {t(($) => $.console.login.startOver)}
              </Anchor>
              {secondStepMutation.isPending && (
                <Group component="output" gap="xs">
                  <Loader size="xs" />
                  <Text size="sm">{t(($) => $.console.login.verifying)}</Text>
                </Group>
              )}
            </Group>
          </Stack>
        </SaveForm>
      </CenteredLayout>
    )
  }

  return (
    <CenteredLayout maw={400}>
      <PageHeader title={t(($) => $.console.login.title)} />
      {expired && (
        <Alert role="alert" color="yellow">
          {t(($) => $.console.login.expired)}
        </Alert>
      )}

      <SaveForm form={form} pending={loginMutation.isPending}>
        <Stack>
          <form.AppField name="email">
            {(field) => (
              <field.TextField
                label={t(($) => $.console.login.emailLabel)}
                type="email"
                autoComplete="username"
                required
              />
            )}
          </form.AppField>
          <form.AppField name="password">
            {(field) => (
              <field.PasswordField
                label={t(($) => $.console.login.passwordLabel)}
                autoComplete="current-password"
                required
              />
            )}
          </form.AppField>
          <Group justify="flex-end">
            <Button type="submit" loading={loginMutation.isPending}>
              {t(($) => $.console.login.submitButton)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
    </CenteredLayout>
  )
}
