import { Anchor, Button, Code, Group, QRCode, Stack, Text } from '@mantine/core'
import { useMutation } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { z } from 'zod'

import { CenteredLayout } from '../components/CenteredLayout.tsx'
import { PageHeader } from '../components/PageHeader.tsx'
import { SaveForm } from '../forms/SaveForm.tsx'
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
import { zStaffLoginInput, zStaffSecondFactorInput } from '../generated/staff/zod.gen.ts'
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

  const form = useAppForm({
    defaultValues: { email: '', password: '' },
    // A blank address or password is refused here, not sent: a refused login counts against the
    // throttle, which keeps no attempt without an address.
    validators: {
      onChange: zStaffLoginInput.extend({
        email: zStaffLoginInput.shape.email.min(1),
        password: zStaffLoginInput.shape.password.min(1),
      }),
    },
    onSubmit: ({ value }) => logIn(value),
  })
  const [step, setStep] = useState<CodeStep | null>(null)
  const codeForm = useAppForm({
    defaultValues: { code: '' },
    validators: { onChange: z.object({ code: zStaffSecondFactorInput.shape.code.min(1) }) },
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

  // Each form's submit and its mutation name each other: a function declaration is hoisted.
  function logIn(body: StaffLoginInput) {
    loginMutation.mutate({ body })
  }
  function verify(code: string) {
    if (step) {
      secondStepMutation.mutate({ body: { challenge: step.challenge, code } })
    }
  }

  const startOver = () => {
    setStep(null)
    codeForm.reset()
    form.setFieldValue('password', '')
  }

  if (step) {
    const { enrolment } = step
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
            <Text size="sm" c="dimmed">
              {t(($) => $.console.login.secretLabel)}
            </Text>
            <Code>{enrolment.secret}</Code>
          </Stack>
        ) : null}

        <SaveForm form={codeForm} pending={secondStepMutation.isPending}>
          <Stack>
            <codeForm.AppField name="code">
              {(field) => (
                <field.OneTimeCodeField
                  label={t(($) => $.console.login.codeLabel)}
                  data-autofocus
                />
              )}
            </codeForm.AppField>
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
        </SaveForm>
      </CenteredLayout>
    )
  }

  return (
    <CenteredLayout maw={400}>
      <PageHeader title={t(($) => $.console.login.title)} />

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
