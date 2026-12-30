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
import { Icon } from '../../components/Icon.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { SigninProviders } from '../../components/SigninProviders.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { SiteLoginInput as zSiteLoginInput } from '../../generated/site-orval/forms.ts'
import type { SiteLoginInput, SiteLoginResult } from '../../generated/site-orval/models.ts'
import {
  siteAuthSessionPasskeyChallengeCreate,
  useSiteAuthSessionCreate,
  useSiteAuthSessionPasskeyCreate,
} from '../../generated/site-orval/site-auth/site-auth.ts'
import { Route as forgotPasswordRoute } from '../../routes/forgot-password.tsx'
import { Route as indexRoute } from '../../routes/index.tsx'
import { Route as loginRoute } from '../../routes/sign-in.tsx'
import { Route as secondFactorRoute } from '../../routes/sign-in_/second-factor.tsx'
import { Route as signUpRoute } from '../../routes/sign-up.tsx'
import { Route as checkEmailRoute } from '../../routes/sign-up/check-email.tsx'
import { isDeclined } from '../../utils/webauthn.ts'
import { SigninRefusal } from './SigninRefusal.tsx'

// Where a Passkey login started: the person pressed the button, or the page offered the Passkeys
// in the email field's autofill list (the conditional UI) until `signal` says the offer is over.
type PasskeyAttempt = { from: 'button' } | { from: 'autofill'; signal: AbortSignal }

// The browser's side of a Passkey login (ADR 0052): the server's request options go to the
// authenticator, which offers the Passkeys it holds for this host and answers with the chosen one. No
// email is typed: the server finds the User by the credential. From autofill the browser offers
// them in the email field and waits for the person to choose; an offer withdrawn while its options
// were on their way never reaches the browser, as there is no ceremony yet for the page to cancel.
async function askForPasskey(attempt: PasskeyAttempt) {
  const begun = await siteAuthSessionPasskeyChallengeCreate()
  if (attempt.from === 'autofill') {
    attempt.signal.throwIfAborted()
  }
  return startAuthentication({
    optionsJSON: begun.options,
    useBrowserAutofill: attempt.from === 'autofill',
  })
}

export function LoginPage() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const router = useRouter()
  // `redirect` is set when a guard (e.g. the OAuth consent screen) sent the user here to sign in;
  // `error` when the server's provider callback sent the person back here without a session.
  const search = loginRoute.useSearch()
  const { redirect, error: signinError } = search

  const signinEmail = useLocation({ select: (location) => location.state.signinEmail })
  const form = useAppForm({
    defaultValues: { email: signinEmail ?? '', password: '' },
    validators: {
      onDynamic: zSiteLoginInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, signIn(value)),
    },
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

  const loginMutation = useSiteAuthSessionCreate({
    mutation: {
      onSuccess: async (result: SiteLoginResult, variables) => {
        if (leaving.current) {
          return
        }
        if (result.outcome === 'challenge' && result.challenge) {
          return navigate({
            to: secondFactorRoute.to,
            search: { redirect },
            state: { signinEmail: variables.data.email, secondFactorChallenge: result.challenge },
          })
        }
        if (result.outcome === 'unverified') {
          return navigate({
            to: checkEmailRoute.to,
            state: { loginVerification: { email: variables.data.email, redirect } },
          })
        }
        return signedIn()
      },
      onError: () => {
        if (leaving.current) {
          return
        }
        // Drop the rejected password so the user retypes a fresh one.
        form.setFieldValue('password', '', { dontValidate: true })
      },
    },
  })

  // The Passkey button, and the conditional UI that runs without a click: the browser offers the
  // person's Passkeys in the email field and the login finishes when one is chosen. A ceremony that
  // fails is reported only after the button: nobody asked for the conditional one. Once a Passkey is
  // chosen, the server's refusal is reported wherever it was chosen. The conditional ceremony belongs
  // to the password view: it ends when the page asks for the code or the person leaves, and starts
  // again after Start over.
  const passkeyMutation = useSiteAuthSessionPasskeyCreate({ mutation: { onSuccess: signedIn } })
  const { mutate: finishPasskeyLogin } = passkeyMutation
  const ceremonyMutation = useMutation({
    mutationFn: askForPasskey,
    onSuccess: (credential) => finishPasskeyLogin({ data: { credential: { ...credential } } }),
  })
  const { mutate: passkeyLogin } = ceremonyMutation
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
  const fromButton = ceremonyMutation.variables?.from === 'button'
  const passkeyButtonPending =
    fromButton && (ceremonyMutation.isPending || passkeyMutation.isPending)

  const ceremonyError =
    fromButton && !isDeclined(ceremonyMutation.error) ? ceremonyMutation.error : null
  const passkeyError = passkeyMutation.error ?? ceremonyError

  // The form's submit and the login each name the other: a function declaration is hoisted.
  async function signIn(value: SiteLoginInput) {
    if (passkeyError) {
      ceremonyMutation.reset()
      passkeyMutation.reset()
    }
    await loginMutation.mutateAsync({ data: value })
  }

  const choosePasskey = () => {
    loginMutation.reset()
    passkeyMutation.reset()
    passkeyLogin({ from: 'button' })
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
            {(field) => (
              <field.PasswordField
                label={t(($) => $.login.passwordLabel)}
                autoComplete="current-password"
                required
              />
            )}
          </form.AppField>
          <SigninRefusal form={form} error={passkeyError ?? loginMutation.error} />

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
          leftSection={<Icon icon={IconFingerprint} />}
          loading={passkeyButtonPending}
          disabled={loginMutation.isPending}
          onClick={choosePasskey}
        >
          {t(($) => $.login.passkeyButton)}
        </Button>
      ) : null}
    </AuthLayout>
  )
}
