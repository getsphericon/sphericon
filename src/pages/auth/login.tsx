import { Alert, Button, Group, Stack } from '@mantine/core'
import {
  WebAuthnAbortService,
  browserSupportsWebAuthn,
  browserSupportsWebAuthnAutofill,
  startAuthentication,
} from '@simplewebauthn/browser'
import { IconFingerprint } from '@tabler/icons-react'
import { useMutation } from '@tanstack/react-query'
import { useLocation, useNavigate, useRouter } from '@tanstack/react-router'
import { useEffect, useRef } from 'react'
import { useTranslation } from 'react-i18next'

import { AuthLayout } from '../../components/AuthLayout.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { SigninProviders } from '../../components/SigninProviders.tsx'
import { placeRefusals, refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { siteAuthSessionCreateMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import {
  siteAuthSessionPasskeyChallengeCreate,
  siteAuthSessionPasskeyCreate,
} from '../../generated/site/sdk.gen.ts'
import type { SiteLoginInput, SiteLoginResult } from '../../generated/site/types.gen.ts'
import { zSiteLoginInput } from '../../generated/site/zod.gen.ts'
import { useApiErrorMessage } from '../../hooks/useApiErrorMessage.ts'
import { useNotify } from '../../hooks/useNotify.ts'
import { Route as forgotPasswordRoute } from '../../routes/forgot-password.tsx'
import { Route as indexRoute } from '../../routes/index.tsx'
import { Route as loginRoute } from '../../routes/sign-in.tsx'
import { Route as secondFactorRoute } from '../../routes/sign-in_/second-factor.tsx'
import { Route as signUpRoute } from '../../routes/sign-up.tsx'
import { Route as checkEmailRoute } from '../../routes/sign-up/check-email.tsx'
import { isEmailVerificationRequiredError } from '../../utils/apiErrors.ts'

// Where a Passkey login started: the person pressed the button, or the page offered the Passkeys
// in the email field's autofill list (the conditional UI) until `signal` says the offer is over.
type PasskeyAttempt = { from: 'button' } | { from: 'autofill'; signal: AbortSignal }

// The browser's side of a Passkey login (ADR 0052): the server's request options go to the
// authenticator, which offers the Passkeys it holds for this host, and its answer goes back. No
// email is typed: the server finds the User by the credential. From autofill the browser offers
// them in the email field and waits for the person to choose; an offer withdrawn while its options
// were on their way never reaches the browser, as there is no ceremony yet for the page to cancel.
async function loginWithPasskey(attempt: PasskeyAttempt) {
  const begun = await siteAuthSessionPasskeyChallengeCreate({ throwOnError: true })
  if (attempt.from === 'autofill') {
    attempt.signal.throwIfAborted()
  }
  const credential = await startAuthentication({
    optionsJSON: begun.data.options,
    useBrowserAutofill: attempt.from === 'autofill',
  })
  const finished = await siteAuthSessionPasskeyCreate({
    body: { credential: { ...credential } },
    throwOnError: true,
  })
  return finished.data
}

// The person dismissed the browser's prompt, or a newer ceremony replaced this one: not a failure
// worth a notification.
function isDeclined(error: unknown) {
  const names = new Set(['NotAllowedError', 'AbortError'])
  return (
    error instanceof Error &&
    (names.has(error.name) || (error.cause instanceof Error && names.has(error.cause.name)))
  )
}

export function LoginPage() {
  const { t } = useTranslation()
  const notify = useNotify()
  const navigate = useNavigate()
  const router = useRouter()
  // `redirect` is set when a guard (e.g. the OAuth consent screen) sent the user here to sign in;
  // `error` when the server's provider callback sent the person back here without a session.
  const search = loginRoute.useSearch()
  const { redirect, error: signinError } = search

  const apiErrorMessage = useApiErrorMessage()

  const signinEmail = useLocation({ select: (location) => location.state.signinEmail })
  const form = useAppForm({
    defaultValues: { email: signinEmail ?? '', password: '' },
    validators: {
      onDynamic: zSiteLoginInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, signIn(value)),
    },
  })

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

  // A session is real however it started, so a late success of a superseded attempt still signs
  // in; when two attempts both succeed (a password and a Passkey chosen from autofill), only the
  // first one leaves the page. Once it is leaving, what any other attempt answers is dropped.
  const leaving = useRef(false)
  const signedIn = async () => {
    if (leaving.current) {
      return
    }
    leaving.current = true
    try {
      await (redirect ? router.history.push(redirect) : navigate({ to: indexRoute.to }))
    } catch (error) {
      // The page did not leave: the next sign-in may try again.
      leaving.current = false
      throw error
    }
  }

  const loginMutation = useMutation({
    ...siteAuthSessionCreateMutation(),
    onSuccess: async (result: SiteLoginResult, variables) => {
      if (leaving.current) {
        return
      }
      if (result.outcome === 'challenge' && result.challenge) {
        return navigate({
          to: secondFactorRoute.to,
          search: { redirect },
          state: { signinEmail: variables.body.email, secondFactorChallenge: result.challenge },
        })
      }
      return signedIn()
    },
    onError: async (error, variables) => {
      if (leaving.current) {
        return
      }
      // Drop the rejected password so the user retypes a fresh one.
      form.setFieldValue('password', '', { dontValidate: true })
      if (isEmailVerificationRequiredError(error)) {
        await navigate({
          to: checkEmailRoute.to,
          state: { loginVerification: { email: variables.body.email, redirect } },
        })
        return
      }
      const refusal = placeRefusals(form, error)
      if (refusal.unplaced) {
        showError(error, refusal.unplacedMessage)
      }
    },
  })

  // The Passkey button, and the conditional UI that runs without a click: the browser offers the
  // person's Passkeys in the email field and the login finishes when one is chosen. Only the button
  // reports a failure; the conditional ceremony is silent. It belongs to the password view: it ends
  // when the page asks for the code or the person leaves, and starts again after Start over.
  const passkeyMutation = useMutation({
    mutationFn: loginWithPasskey,
    onSuccess: signedIn,
    onError: (error, attempt) => {
      if (attempt.from === 'button' && !isDeclined(error)) {
        showError(error)
      }
    },
  })
  const { mutate: passkeyLogin } = passkeyMutation
  useEffect(() => {
    const offer = new AbortController()
    const start = async () => {
      const supported = await browserSupportsWebAuthnAutofill()
      if (supported && !offer.signal.aborted) {
        passkeyLogin({ from: 'autofill', signal: offer.signal })
      }
    }
    void start()
    return () => {
      offer.abort()
      WebAuthnAbortService.cancelCeremony()
    }
  }, [passkeyLogin])

  // One method at a time: a password login and the Passkey button wait for each other. The
  // conditional ceremony is pending for as long as the password view is open, so it blocks nothing.
  const passkeyButtonPending =
    passkeyMutation.isPending && passkeyMutation.variables.from === 'button'

  // The form's submit and the login each name the other: a function declaration is hoisted.
  async function signIn(value: SiteLoginInput) {
    await loginMutation.mutateAsync({ body: value })
  }

  return (
    <AuthLayout>
      <PageHeader title={t(($) => $.login.title)} />

      {signinError ? (
        <Alert color="red" title={t(($) => $.signin.errorTitle)}>
          {t(($) => $.signin.errors[signinError])}
        </Alert>
      ) : null}

      <SaveForm form={form} pending={loginMutation.isPending}>
        <Stack>
          <form.AppField name="email">
            {(field) => (
              <field.TextField
                label={t(($) => $.login.emailLabel)}
                type="email"
                autoComplete="username webauthn"
                required
              />
            )}
          </form.AppField>
          <form.AppField name="password">
            {(field) => <field.PasswordField label={t(($) => $.login.passwordLabel)} required />}
          </form.AppField>

          <Group justify="space-between" align="center">
            {/* Apart enough that each link keeps the 24px target WCAG 2.2 asks of it. */}
            <Stack gap="xs">
              <AnchorLink to={signUpRoute.to} size="sm">
                {t(($) => $.login.signUpLink)}
              </AnchorLink>
              <AnchorLink to={forgotPasswordRoute.to} size="sm">
                {t(($) => $.login.forgotPasswordLink)}
              </AnchorLink>
            </Stack>
            <Button type="submit" loading={loginMutation.isPending} disabled={passkeyButtonPending}>
              {t(($) => $.login.submitButton)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>

      <SigninProviders returnTo={redirect} separator="above" />

      {browserSupportsWebAuthn() ? (
        <Button
          variant="default"
          leftSection={<IconFingerprint size={18} />}
          loading={passkeyButtonPending}
          disabled={loginMutation.isPending}
          onClick={() => passkeyLogin({ from: 'button' })}
        >
          {t(($) => $.login.passkeyButton)}
        </Button>
      ) : null}
    </AuthLayout>
  )
}
