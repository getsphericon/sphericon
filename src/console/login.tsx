import {
  Alert,
  Button,
  Divider,
  Group,
  Loader,
  Paper,
  Stack,
  Text,
  ThemeIcon,
  Title,
} from '@mantine/core'
import { IconArrowLeft, IconShieldLock } from '@tabler/icons-react'
import { useNavigate } from '@tanstack/react-router'
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { ApiErrorAlert } from '../components/ApiErrorAlert.tsx'
import { AuthenticatorSetup } from '../components/AuthenticatorSetup.tsx'
import { CenteredLayout } from '../components/CenteredLayout.tsx'
import { Icon } from '../components/Icon.tsx'
import { PageHeader } from '../components/PageHeader.tsx'
import { placeRefusals, refusedBy } from '../forms/refusals.ts'
import type { Refused } from '../forms/refusals.ts'
import { SaveForm } from '../forms/SaveForm.tsx'
import { submitForm } from '../forms/submitForm.ts'
import { useAppForm } from '../forms/useAppForm.ts'
import {
  StaffLoginInput as zStaffLoginInput,
  StaffSecondFactorInput as zStaffSecondFactorInput,
} from '../generated/staff-orval/forms.ts'
import type {
  StaffEnrolment,
  StaffLoginInput,
  StaffLoginResult,
} from '../generated/staff-orval/models.ts'
import {
  useStaffSessionCreate,
  useStaffSessionSecondFactorCreate,
} from '../generated/staff-orval/staffmember-auth/staffmember-auth.ts'
import { useMutationFeedback } from '../hooks/useMutationFeedback.ts'
import { Route as consoleHomeRoute } from '../routes/console/_authed/index.tsx'

// What the password step granted: a code to enter, plus the secret to add to an
// authenticator app when the Staff member has no TOTP yet (first login).
interface CodeStep {
  challenge: string
  expiresAt: number
  enrolment: StaffEnrolment | undefined
}

export function ConsoleLoginPage() {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()

  const form = useAppForm({
    defaultValues: { email: '', password: '' },
    validators: {
      onDynamic: zStaffLoginInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, logIn(value)),
    },
  })
  const [step, setStep] = useState<CodeStep | null>(null)
  const [expired, setExpired] = useState(false)
  const loginMutation = useStaffSessionCreate({
    mutation: {
      onSuccess: (result: StaffLoginResult) => {
        form.setFieldValue('password', '', { dontValidate: true })
        setExpired(false)
        setStep({
          challenge: result.challenge,
          enrolment: result.enrolment,
          expiresAt: performance.now() + result.challengeLifetimeSeconds * 1000,
        })
      },
      onError: (error) => {
        form.setFieldValue('password', '', { dontValidate: true })
        actionFeedback.error(
          error,
          t(($) => $.console.login.errorTitle),
          form,
        )
      },
    },
  })

  // The form's submit and its mutation name each other: a function declaration is hoisted.
  async function logIn(body: StaffLoginInput) {
    await loginMutation.mutateAsync({ data: body })
  }

  if (step) {
    return (
      <StaffCodeStep
        step={step}
        startOver={() => setStep(null)}
        onExpire={() => {
          setStep(null)
          setExpired(true)
        }}
      />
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

// Each attempt owns its form and mutation observer. Back to sign in unmounts both,
// so even an identical challenge starts with a fresh field and no pending refusal.
function StaffCodeStep({
  step,
  startOver,
  onExpire,
}: {
  step: CodeStep
  startOver: () => void
  onExpire: () => void
}) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const codeForm = useAppForm({
    defaultValues: { code: '' },
    validators: {
      onDynamic: zStaffSecondFactorInput.pick({ code: true }),
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, verify(value.code)),
    },
  })

  const secondStepMutation = useStaffSessionSecondFactorCreate({
    mutation: {
      onSuccess: async () => navigate({ to: consoleHomeRoute.to }),
      onError: () => {
        codeForm.setFieldValue('code', '', { dontValidate: true })
      },
    },
  })

  useEffect(() => {
    if (secondStepMutation.isPending) {
      return undefined
    }
    const timer = setTimeout(onExpire, Math.max(0, step.expiresAt - performance.now()))
    return () => clearTimeout(timer)
  }, [step, onExpire, secondStepMutation.isPending])

  async function verify(code: string) {
    if (!secondStepMutation.isPending && /^\d{6}$/.test(code)) {
      await secondStepMutation.mutateAsync({ data: { challenge: step.challenge, code } })
    }
  }

  const { enrolment } = step
  // Reset PinInput after a refusal so a second whole-code paste fires onComplete again.
  const codeInputKey = secondStepMutation.isError ? secondStepMutation.submittedAt : 0
  return (
    <CenteredLayout maw={460}>
      <Paper withBorder radius="md" shadow="xs" px={{ base: 'xs', xs: 'xl' }} py="xl">
        <Stack gap="lg">
          <Stack align="center" gap="sm">
            <ThemeIcon variant="light" size="xl" radius="md" aria-hidden>
              <Icon icon={IconShieldLock} size={20} />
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
              <AuthenticatorSetup uri={enrolment.uri} secret={enrolment.secret} />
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
                      focusOnMount
                    />
                  )}
                </codeForm.AppField>
              </Stack>
              {secondStepMutation.isError &&
                placeRefusals(codeForm, secondStepMutation.error).unplaced && (
                  <ApiErrorAlert
                    error={secondStepMutation.error}
                    title={t(($) => $.console.login.errorTitle)}
                    fallback={t(($) => $.console.login.errorMessage)}
                  />
                )}
            </Stack>
          </SaveForm>
          <Group justify="space-between">
            <Button
              type="button"
              variant="subtle"
              leftSection={<Icon icon={IconArrowLeft} />}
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
      </Paper>
    </CenteredLayout>
  )
}
