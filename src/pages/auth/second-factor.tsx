import { Anchor, Button, Group, Stack, Text } from '@mantine/core'
import { useMutation } from '@tanstack/react-query'
import { useLocation, useRouter } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { AuthLayout } from '../../components/AuthLayout.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { placeRefusals, refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { siteAuthSessionSecondFactorCreateMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import { zSiteLoginSecondFactorInput } from '../../generated/site/zod.gen.ts'
import { useApiErrorMessage } from '../../hooks/useApiErrorMessage.ts'
import { useNotify } from '../../hooks/useNotify.ts'
import { Route as indexRoute } from '../../routes/index.tsx'
import { Route as loginRoute } from '../../routes/sign-in.tsx'
import { Route as route } from '../../routes/sign-in_/second-factor.tsx'

export function SecondFactorPage() {
  const { t } = useTranslation()
  const { challenge: providerChallenge, redirect } = route.useSearch()
  const navigate = route.useNavigate()
  const router = useRouter()
  const notify = useNotify()
  const apiErrorMessage = useApiErrorMessage()
  const { signinEmail, secondFactorChallenge } = useLocation({
    select: (location) => location.state,
  })
  const challenge = providerChallenge ?? secondFactorChallenge
  const codeForm = useAppForm({
    defaultValues: { code: '' },
    validators: {
      onDynamic: zSiteLoginSecondFactorInput.pick({ code: true }),
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, submitCode(value.code)),
    },
  })
  const signedIn = async () =>
    redirect ? router.history.replace(redirect) : navigate({ to: indexRoute.to, replace: true })
  const showError = (error: unknown, message?: string) =>
    notify({
      outcome: 'error',
      title: t(($) => $.login.errorTitle),
      message:
        message ??
        apiErrorMessage(
          error,
          t(($) => $.login.errorMessage),
        ),
    })
  // The code step is one attempt: Start over abandons it (reset), and what its code earns comes
  // back only to the step it was typed on, through the callbacks of that mutate call, which TanStack
  // drops once the mutation is reset. Its challenge cannot tell the steps apart: a login within the
  // same second is handed the same string. A late success still signs in (the session is real).
  const secondStepMutation = useMutation({
    ...siteAuthSessionSecondFactorCreateMutation(),
    onSuccess: signedIn,
  })
  async function submitCode(code: string) {
    if (!challenge) {
      return
    }

    await secondStepMutation.mutateAsync(
      { body: { challenge, code } },
      {
        onError: (error) => {
          codeForm.setFieldValue('code', '', { dontValidate: true })
          const refusal = placeRefusals(codeForm, error)
          if (refusal.unplaced) {
            showError(error, refusal.unplacedMessage)
          }
        },
      },
    )
  }

  const startOver = () => {
    secondStepMutation.reset()
    void navigate({
      to: loginRoute.to,
      search: { redirect },
      state: { signinEmail },
      replace: true,
    })
  }
  return (
    <AuthLayout>
      <PageHeader title={t(($) => $.login.secondStepTitle)} />
      <Text size="sm" c="dimmed">
        {t(($) => $.login.secondStepDescription)}
      </Text>

      <SaveForm form={codeForm} pending={secondStepMutation.isPending}>
        <Stack>
          <codeForm.AppField name="code">
            {(field) => (
              <field.OneTimeCodeField label={t(($) => $.login.codeLabel)} recovery data-autofocus />
            )}
          </codeForm.AppField>
          <Group justify="flex-end">
            <Button type="submit" loading={secondStepMutation.isPending}>
              {t(($) => $.login.verifyButton)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
      {/* Outside the form, which its pending step blocks: Start over abandons that step. */}
      <Group>
        <Anchor component="button" type="button" size="sm" onClick={startOver}>
          {t(($) => $.login.startOver)}
        </Anchor>
      </Group>
    </AuthLayout>
  )
}
