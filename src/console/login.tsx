import {
  Alert,
  Button,
  Divider,
  Group,
  Loader,
  Paper,
  QRCode,
  Stack,
  Text,
  ThemeIcon,
  Title,
} from '@mantine/core'
import { IconArrowLeft, IconShieldLock } from '@tabler/icons-react'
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
    onError: () => {
      codeForm.setFieldValue('code', '')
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
    secondStepMutation.reset()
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
      <CenteredLayout maw={460}>
        <Paper withBorder radius="md" shadow="xs" px={{ base: 'xs', xs: 'xl' }} py="xl">
          <Stack gap="lg">
            <Stack align="center" gap="sm">
              <ThemeIcon variant="light" size="xl" radius="md" aria-hidden>
                <IconShieldLock size={24} />
              </ThemeIcon>
              <Title order={1} ta="center">
                {enrolment
                  ? t(($) => $.console.login.enrolmentTitle)
                  : t(($) => $.console.login.secondStepTitle)}
              </Title>
              {enrolment && (
                <Text size="sm" ta="center">
                  {t(($) => $.console.login.enrolmentDescription)}
                </Text>
              )}
            </Stack>

            {enrolment && (
              <Stack gap="md">
                <Group justify="center">
                  <QRCode value={enrolment.uri} aria-label={t(($) => $.console.login.qrAlt)} />
                </Group>
                <CopyField label={t(($) => $.console.login.secretLabel)} value={enrolment.secret} />
                <Divider />
              </Stack>
            )}

            <SaveForm form={codeForm} pending={secondStepMutation.isPending}>
              <Stack gap="md">
                <Stack align="center" gap="xs">
                  <Text size="sm" ta="center">
                    {t(($) => $.console.login.secondStepDescription)}
                  </Text>
                  <codeForm.AppField name="code">
                    {(field) => (
                      <field.OneTimeCodeField
                        key={codeInputKey}
                        label={t(($) => $.console.login.codeLabel)}
                        hideLabel
                        gap="xs"
                        onComplete={() => void submitForm(codeForm)}
                        inputRef={firstDigit}
                      />
                    )}
                  </codeForm.AppField>
                </Stack>
                {secondStepMutation.isError && (
                  <Alert role="alert" color="red">
                    {apiErrorMessage(
                      secondStepMutation.error,
                      t(($) => $.console.login.errorMessage),
                    )}
                  </Alert>
                )}
                <Group justify="space-between">
                  <Button
                    type="button"
                    variant="subtle"
                    leftSection={<IconArrowLeft size={16} aria-hidden />}
                    onClick={startOver}
                  >
                    {t(($) => $.console.login.startOver)}
                  </Button>
                  <Group component="output" gap="xs">
                    {secondStepMutation.isPending && (
                      <>
                        <Loader size="xs" aria-hidden />
                        <Text size="sm">{t(($) => $.console.login.verifying)}</Text>
                      </>
                    )}
                  </Group>
                </Group>
              </Stack>
            </SaveForm>
          </Stack>
        </Paper>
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
