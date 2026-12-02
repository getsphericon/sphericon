import { Anchor, Button, Code, Group, Image, Stack, Text, TextInput } from '@mantine/core'
import { useForm } from '@mantine/form'
import { useMutation } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { CenteredLayout } from '../components/CenteredLayout.tsx'
import { OneTimeCodeInput } from '../components/OneTimeCodeInput.tsx'
import { PageHeader } from '../components/PageHeader.tsx'
import { PasswordField } from '../components/PasswordField.tsx'
import {
  staffAuthLoginMutation,
  staffAuthSecondFactorMutation,
} from '../generated/staff/@tanstack/react-query.gen.ts'
import type { StaffEnrolment, StaffLoginResult } from '../generated/staff/types.gen.ts'
import { useApiErrorMessage } from '../hooks/useApiErrorMessage.ts'
import { useNotify } from '../hooks/useNotify.ts'
import { Route as consoleHomeRoute } from '../routes/console/_authed/index.tsx'

// What the password step granted: a code to enter, plus the secret to add to an
// authenticator app when the Staff member has no TOTP yet (first login).
interface CodeStep {
  challenge: string
  enrolment: StaffEnrolment | undefined
}

export function ConsoleLoginPage() {
  const { t } = useTranslation()
  const notify = useNotify()
  const navigate = useNavigate()
  const apiErrorMessage = useApiErrorMessage()

  const form = useForm({ initialValues: { email: '', password: '' } })
  const codeForm = useForm({ initialValues: { code: '' } })
  const [step, setStep] = useState<CodeStep | null>(null)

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
      setStep({ challenge: result.challenge, enrolment: result.enrolment })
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

  const startOver = () => {
    setStep(null)
    codeForm.reset()
    form.setFieldValue('password', '')
  }

  if (step) {
    const { challenge, enrolment } = step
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
            <Image
              src={enrolment.qrCode}
              alt={t(($) => $.console.login.qrAlt)}
              w={200}
              h={200}
              fit="contain"
            />
            <Text size="sm" c="dimmed">
              {t(($) => $.console.login.secretLabel)}
            </Text>
            <Code>{enrolment.secret}</Code>
          </Stack>
        ) : null}

        <form
          onSubmit={codeForm.onSubmit((values) =>
            secondStepMutation.mutate({ body: { challenge, code: values.code.trim() } }),
          )}
        >
          <Stack>
            <OneTimeCodeInput
              label={t(($) => $.console.login.codeLabel)}
              data-autofocus
              {...codeForm.getInputProps('code')}
            />
            <Group justify="space-between" align="center">
              <Anchor component="button" type="button" size="sm" onClick={startOver}>
                {t(($) => $.console.login.startOver)}
              </Anchor>
              <Button type="submit" loading={secondStepMutation.isPending}>
                {enrolment
                  ? t(($) => $.console.login.confirmButton)
                  : t(($) => $.console.login.verifyButton)}
              </Button>
            </Group>
          </Stack>
        </form>
      </CenteredLayout>
    )
  }

  return (
    <CenteredLayout maw={400}>
      <PageHeader title={t(($) => $.console.login.title)} />

      <form
        onSubmit={form.onSubmit((values) =>
          loginMutation.mutate({
            body: { email: values.email.trim(), password: values.password },
          }),
        )}
      >
        <Stack>
          <TextInput
            label={t(($) => $.console.login.emailLabel)}
            type="email"
            autoComplete="username"
            required
            {...form.getInputProps('email')}
          />
          <PasswordField
            label={t(($) => $.console.login.passwordLabel)}
            autoComplete="current-password"
            required
            {...form.getInputProps('password')}
          />
          <Group justify="flex-end">
            <Button type="submit" loading={loginMutation.isPending}>
              {t(($) => $.console.login.submitButton)}
            </Button>
          </Group>
        </Stack>
      </form>
    </CenteredLayout>
  )
}
