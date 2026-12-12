import { Alert, Card, Stack, Switch, Text, Title } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { staffInstanceSetSignUpMutation } from '../generated/staff/@tanstack/react-query.gen.ts'
import type { StaffInstanceSignUp } from '../generated/staff/types.gen.ts'
import { useResourceMutation } from '../hooks/useResourceMutation.ts'

// The sign-up switch (ADR 0237): whether a person can create an account with a password. It
// follows the Mode's default until a Staff member sets it, and the card says which. The Mode's
// default is open exactly in the saas Mode, so an open sign-up without that default is a
// selfhosted Instance, where a new account is Verified at once with any address and no mail
// (ADR 0030): the warning says so.
export function SignUpCard({
  signUp,
  readOnly,
}: {
  signUp: StaffInstanceSignUp
  readOnly: boolean
}) {
  const { t } = useTranslation()
  const mutation = useResourceMutation({
    mutation: staffInstanceSetSignUpMutation(),
    successMessage: t(($) => $.console.instance.signUp.saved),
    errorTitle: t(($) => $.console.instance.signUp.errorTitle),
  })
  const selfHosted = !signUp.modeDefault
  const modeDefault = signUp.modeDefault
    ? t(($) => $.console.instance.signUp.valueOpen)
    : t(($) => $.console.instance.signUp.valueClosed)

  let source
  if (signUp.set) {
    source = t(($) => $.console.instance.signUp.setByStaff, { default: modeDefault })
  } else if (signUp.modeDefault) {
    source = t(($) => $.console.instance.signUp.modeDefaultOpen)
  } else {
    source = t(($) => $.console.instance.signUp.modeDefaultClosed)
  }

  return (
    <Card withBorder>
      <Stack gap="sm">
        <Title order={4}>{t(($) => $.console.instance.signUp.title)}</Title>
        <Text c="dimmed" size="sm">
          {t(($) => $.console.instance.signUp.description)}
        </Text>
        <Switch
          label={t(($) => $.console.instance.signUp.switchLabel)}
          checked={signUp.open}
          disabled={readOnly || mutation.isPending}
          onChange={(event) => mutation.mutate({ body: { open: event.currentTarget.checked } })}
        />
        <Text size="sm">{source}</Text>
        {signUp.open && selfHosted ? (
          <Alert color="yellow" title={t(($) => $.console.instance.signUp.selfhostedWarningTitle)}>
            <Text size="sm">{t(($) => $.console.instance.signUp.selfhostedWarning)}</Text>
          </Alert>
        ) : null}
      </Stack>
    </Card>
  )
}
