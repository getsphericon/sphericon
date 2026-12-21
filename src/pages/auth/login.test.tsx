import type { AuthenticationResponseJSON } from '@simplewebauthn/browser'
import { http, HttpResponse } from 'msw'
import type { PathParams } from 'msw'
import { beforeEach, expect, test, vi } from 'vitest'

import type {
  SiteLoginInput,
  SiteLoginSecondFactorInput,
  SiteResendVerificationInput,
  SitePasskeyLoginInput,
} from '../../generated/site-orval/models.ts'
import {
  getSiteAuthSessionCreateMockHandler,
  getSiteAuthSessionPasskeyChallengeCreateMockHandler,
  getSiteAuthSessionPasskeyCreateMockHandler,
} from '../../generated/site-orval/site-auth/site-auth.msw.ts'
import {
  getSiteAuthSessionCreateUrl,
  getSiteAuthSessionSecondFactorCreateUrl,
  getSiteAuthVerificationEmailsCreateUrl,
  getSiteAuthSessionPasskeyCreateUrl,
  getSiteAuthSessionPasskeyChallengeCreateUrl,
} from '../../generated/site-orval/site-auth/site-auth.ts'
import { getSiteUserGetMeUrl } from '../../generated/site-orval/site-user/site-user.ts'
import { Route as indexRoute } from '../../routes/index.tsx'
import { Route as loginRoute } from '../../routes/sign-in.tsx'
import { Route as secondFactorRoute } from '../../routes/sign-in_/second-factor.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { idle } from '../../test/queryClients.ts'
import { recording } from '../../test/recording.ts'
import type { Screen } from '../../test/renderWithProviders.tsx'
import { renderApp, renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { secondsFromNow } from '../../utils/datetime.ts'
import { LoginPage } from './login.tsx'
import { SecondFactorPage } from './second-factor.tsx'

// The authenticator is the browser's: tests stand in for it, with the ceremony options and the
// answer it would give.
const webauthn = vi.hoisted(() => ({
  supported: vi.fn<() => boolean>(),
  autofill: vi.fn<() => Promise<boolean>>(),
  authenticate: vi.fn<(args: unknown) => Promise<AuthenticationResponseJSON>>(),
  cancel: vi.fn<() => void>(),
}))
vi.mock('@simplewebauthn/browser', () => ({
  browserSupportsWebAuthn: webauthn.supported,
  browserSupportsWebAuthnAutofill: webauthn.autofill,
  startAuthentication: webauthn.authenticate,
  WebAuthnAbortService: { cancelCeremony: webauthn.cancel },
}))

const OPTIONS = {
  challenge: 'Y2hhbGxlbmdl',
  rpId: 'sphericon.test',
  userVerification: 'required' as const,
}
const ASSERTION: AuthenticationResponseJSON = {
  id: 'abc',
  rawId: 'abc',
  type: 'public-key',
  clientExtensionResults: {},
  response: { clientDataJSON: 'e30', authenticatorData: 'e30', signature: 'c2ln' },
}

// The password form, filled and sent.
async function signInWithPassword(screen: Screen, email = 'sam@example.com', password = 'secret') {
  await screen.getByLabelText(/^Email/).fill(email)
  // Required fields render their label as "Password *", hence the anchored regex.
  await screen.getByLabelText(/^Password/).fill(password)
  await screen.getByRole('button', { name: 'Sign in' }).click()
}

const LOGIN = {
  ...routeMount(loginRoute),
  destinations: [{ route: secondFactorRoute, ui: <SecondFactorPage /> }],
}

// A guard sent the person here to sign in, so a signed-in page moves the browser on to `NEXT`:
// where its (real, in-memory) history went is what a test reads.
const NEXT = '/oauth/consent'
async function renderLogin() {
  return renderWithRouter(<LoginPage />, {
    ...LOGIN,
    initialPath: `/sign-in?redirect=${encodeURIComponent(NEXT)}`,
  })
}

// The browser's Passkey ceremony, driven by the test: it starts when the page asks and waits for
// the person, who chooses a Passkey or dismisses the prompt; a cancel from the page ends it with an
// AbortError, as the browser's does.
function passkeyCeremony() {
  const started = Promise.withResolvers<unknown>()
  const answer = Promise.withResolvers<AuthenticationResponseJSON>()
  // An answer settled before the page asked is not an unhandled rejection: the page reads it later.
  answer.promise.catch(() => undefined)
  webauthn.authenticate.mockImplementation(async (args) => {
    started.resolve(args)
    return answer.promise
  })
  webauthn.cancel.mockImplementation(() => {
    answer.reject(new DOMException('cancelled', 'AbortError'))
  })
  return {
    started: started.promise,
    choose: () => answer.resolve(ASSERTION),
    dismiss: () => answer.reject(new DOMException('dismissed', 'NotAllowedError')),
  }
}

beforeEach(() => {
  webauthn.supported.mockReturnValue(true)
  webauthn.autofill.mockResolvedValue(false)
})

test('navigates home after a successful login', async () => {
  worker.use(getSiteAuthSessionCreateMockHandler({ outcome: 'session' }))
  const { screen, router } = await renderWithRouter(<LoginPage />, LOGIN)

  await signInWithPassword(screen, 'user@example.com')

  await expect.poll(() => router.state.location.pathname).toBe(indexRoute.to)
})

test('a blank sign-in shows Required under each field and sends nothing', async () => {
  const bodies: unknown[] = []
  worker.use(
    http.post<PathParams, SiteLoginInput>(
      getSiteAuthSessionCreateUrl(),
      recording(bodies, { outcome: 'session' }),
    ),
  )
  const { screen } = await renderWithRouter(<LoginPage />, LOGIN)

  await screen.getByRole('button', { name: 'Sign in' }).click()

  await expect.element(screen.getByLabelText(/^Email/)).toHaveAttribute('aria-invalid', 'true')
  await expect.element(screen.getByLabelText(/^Password/)).toHaveAttribute('aria-invalid', 'true')
  await expect.element(screen.getByText('This field is required').first()).toBeVisible()
  expect(bodies).toEqual([])
})

test('sign-in shows each refusal beside the cleared password or code', async () => {
  worker.use(
    http.post<PathParams, SiteLoginInput>(getSiteAuthSessionCreateUrl(), () =>
      siteRefusal(400, { fields: { password: 'Password refused' } }),
    ),
  )
  const { screen } = await renderWithRouter(<LoginPage />, LOGIN)
  await signInWithPassword(screen)
  const password = screen.getByLabelText(/^Password/)
  await expect.element(password).toHaveAccessibleDescription('Password refused')
  await expect.element(password).toHaveValue('')

  worker.use(
    getSiteAuthSessionCreateMockHandler({ outcome: 'challenge', challenge: 'signed-challenge' }),
    http.post<PathParams, SiteLoginSecondFactorInput>(
      getSiteAuthSessionSecondFactorCreateUrl(),
      () => siteRefusal(400, { fields: { code: 'Code refused' } }),
    ),
  )
  await password.fill('fresh')
  await screen.getByRole('button', { name: 'Sign in' }).click()
  const code = screen.getByLabelText(/^Authentication code/)
  await code.fill('123456')
  await screen.getByRole('button', { name: 'Verify' }).click()
  await expect.element(screen.getByText('Code refused')).toBeVisible()
  await expect.element(code).toHaveValue('')
  await expect.element(screen.getByText('Sign in failed')).not.toBeInTheDocument()
})

test('shows an error notification when login fails', async () => {
  worker.use(
    http.post<PathParams, SiteLoginInput>(getSiteAuthSessionCreateUrl(), () =>
      siteRefusal(401, { fields: {}, form: 'Invalid credentials' }),
    ),
  )
  const { screen, router } = await renderWithRouter(<LoginPage />, LOGIN)

  await signInWithPassword(screen, 'user@example.com', 'wrong')

  await expect.element(screen.getByText('Invalid credentials')).toBeInTheDocument()
  await expectAccessible()
  expect(router.state.location.pathname).toBe(LOGIN.initialPath)
})

test('sign-in on a new device directs an unverified user to email verification', async () => {
  const resendBodies: unknown[] = []
  worker.use(
    http.get(getSiteUserGetMeUrl(), () => siteRefusal(401)),
    http.post<PathParams, SiteLoginInput>(getSiteAuthSessionCreateUrl(), () =>
      siteRefusal(403, { fields: {}, code: 'email_verification_required' }),
    ),
    http.post<PathParams, SiteResendVerificationInput>(
      getSiteAuthVerificationEmailsCreateUrl(),
      async ({ request }) => {
        resendBodies.push(await request.json())
        return HttpResponse.json({ nextRequestAt: secondsFromNow(60) }, { status: 202 })
      },
    ),
  )
  const { screen, router } = await renderApp(`/sign-in?redirect=${encodeURIComponent(NEXT)}`)

  await signInWithPassword(screen, 'user@example.com')
  await expect.poll(() => router.state.location.pathname).toBe('/sign-up/check-email')
  await expect
    .element(screen.getByRole('link', { name: 'Sign in', exact: true }))
    .toHaveAttribute('href', '/sign-in?redirect=%2Foauth%2Fconsent')

  await screen.unmount()
  const reopened = await renderApp(router.history)
  await expect.element(reopened.screen.getByText(/user@example\.com/)).toBeVisible()
  await expectAccessible()
  expect(resendBodies).toEqual([])
  await reopened.screen.getByRole('button', { name: 'Resend verification email' }).click()
  await expect.element(reopened.screen.getByRole('button', { name: /^Resend in/ })).toBeDisabled()
  expect(resendBodies).toEqual([{ email: 'user@example.com' }])
})

test('counts down a refusal that has a minute or less to wait, whichever limit it comes from', async () => {
  const deadline = '2026-03-01T15:02:00Z'
  const answer = Promise.withResolvers<Response>()
  worker.use(
    http.get(getSiteUserGetMeUrl(), () => siteRefusal(401)),
    http.post<PathParams, SiteLoginInput>(getSiteAuthSessionCreateUrl(), () =>
      siteRefusal(403, { fields: {}, code: 'email_verification_required' }),
    ),
    http.post<PathParams, SiteResendVerificationInput>(
      getSiteAuthVerificationEmailsCreateUrl(),
      async () => answer.promise,
    ),
  )
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'Date'] })
  vi.setSystemTime(new Date('2026-03-01T15:01:20Z'))
  try {
    const { screen } = await renderApp('/sign-in')
    await signInWithPassword(screen, 'another@example.com')
    const resend = screen.getByRole('button', { name: 'Resend verification email' })
    await resend.click()
    await expect.element(resend).toBeDisabled()
    answer.resolve(
      HttpResponse.json({ fields: {}, retryAfter: 40, nextRequestAt: deadline }, { status: 429 }),
    )

    await expect
      .element(screen.getByRole('button', { name: /^Resend in (39|40)s$/ }))
      .toBeDisabled()
    await vi.advanceTimersByTimeAsync(40_000)
    await expect.element(resend).toBeEnabled()
  } finally {
    vi.useRealTimers()
  }
})

test('shows how long to wait when login is rate limited', async () => {
  worker.use(
    http.post<PathParams, SiteLoginInput>(getSiteAuthSessionCreateUrl(), () =>
      siteRefusal(429, { fields: {}, retryAfter: 90 }),
    ),
  )
  const { screen } = await renderWithRouter(<LoginPage />, LOGIN)

  await signInWithPassword(screen, 'user@example.com')

  await expect.element(screen.getByText(/Try again in 2 minutes/)).toBeInTheDocument()
})

test('shows a generic retry message when verification resend is rate limited by IP', async () => {
  worker.use(
    http.get(getSiteUserGetMeUrl(), () => siteRefusal(401)),
    http.post<PathParams, SiteLoginInput>(getSiteAuthSessionCreateUrl(), () =>
      siteRefusal(403, { fields: {}, code: 'email_verification_required' }),
    ),
    http.post<PathParams, SiteResendVerificationInput>(
      getSiteAuthVerificationEmailsCreateUrl(),
      () => siteRefusal(429, { fields: {}, retryAfter: 90 }),
    ),
  )
  const { screen } = await renderApp('/sign-in')

  await signInWithPassword(screen, 'rate-limited@example.com')
  const resend = screen.getByRole('button', { name: 'Resend verification email' })
  await resend.click()

  await expect.element(screen.getByText(/Try again in 2 minutes/)).toBeInTheDocument()
  await expect.element(resend).toBeEnabled()
})

test('asks for the second step only when the login answers with a challenge', async () => {
  const secondStepBodies: unknown[] = []
  worker.use(
    getSiteAuthSessionCreateMockHandler({ outcome: 'challenge', challenge: 'signed-challenge' }),
    http.post<PathParams, SiteLoginSecondFactorInput>(
      getSiteAuthSessionSecondFactorCreateUrl(),
      recording(secondStepBodies, { outcome: 'session' }),
    ),
  )
  const { screen, router } = await renderWithRouter(<LoginPage />, LOGIN)

  await signInWithPassword(screen)

  await screen.getByLabelText(/^Authentication code/).fill('123456')
  expect(router.state.location.pathname).toBe(secondFactorRoute.to)
  expect(router.state.location.search).not.toHaveProperty('challenge')
  await screen.getByRole('button', { name: 'Verify' }).click()

  await expect.poll(() => router.state.location.pathname).toBe(indexRoute.to)
  expect(secondStepBodies).toEqual([{ challenge: 'signed-challenge', code: '123456' }])
})

test('the second step takes a recovery code instead of the app code', async () => {
  const secondStepBodies: unknown[] = []
  worker.use(
    getSiteAuthSessionCreateMockHandler({ outcome: 'challenge', challenge: 'signed-challenge' }),
    http.post<PathParams, SiteLoginSecondFactorInput>(
      getSiteAuthSessionSecondFactorCreateUrl(),
      recording(secondStepBodies, { outcome: 'session' }),
    ),
  )
  const { screen, router } = await renderWithRouter(<LoginPage />, LOGIN)

  await signInWithPassword(screen)
  await screen.getByRole('button', { name: 'Use a recovery code' }).click()
  await screen.getByLabelText(/^Recovery code/).fill('abcde-fghij')
  await screen.getByRole('button', { name: 'Verify' }).click()

  await expect.poll(() => router.state.location.pathname).toBe(indexRoute.to)
  expect(secondStepBodies).toEqual([{ challenge: 'signed-challenge', code: 'abcde-fghij' }])
})

test('a session outcome skips the second step', async () => {
  worker.use(getSiteAuthSessionCreateMockHandler({ outcome: 'session' }))
  const { screen, router } = await renderWithRouter(<LoginPage />, LOGIN)

  await signInWithPassword(screen, 'user@example.com')

  // Home is reached with no code asked for: the page left without a second step.
  await expect.poll(() => router.state.location.pathname).toBe(indexRoute.to)
})

test('shows an error and stays on the second step when the code is wrong', async () => {
  worker.use(
    getSiteAuthSessionCreateMockHandler({ outcome: 'challenge', challenge: 'signed-challenge' }),
    http.post<PathParams, SiteLoginSecondFactorInput>(
      getSiteAuthSessionSecondFactorCreateUrl(),
      () => siteRefusal(401, { fields: {}, form: 'the code is not valid' }),
    ),
  )
  const { screen, router } = await renderWithRouter(<LoginPage />, LOGIN)

  await signInWithPassword(screen)
  await screen.getByLabelText(/^Authentication code/).fill('000000')
  await screen.getByRole('button', { name: 'Verify' }).click()

  await expect.element(screen.getByText('the code is not valid')).toBeInTheDocument()
  await expect.element(screen.getByLabelText(/^Authentication code/)).toBeInTheDocument()
  expect(router.state.location.pathname).toBe(secondFactorRoute.to)
})

test('a code step abandoned by Start over fails late without touching the password view', async () => {
  const codeAnswer = Promise.withResolvers<Response>()
  const codeAsked = Promise.withResolvers<Request>()
  worker.use(
    getSiteAuthSessionCreateMockHandler({ outcome: 'challenge', challenge: 'signed-challenge' }),
    http.post<PathParams, SiteLoginSecondFactorInput>(
      getSiteAuthSessionSecondFactorCreateUrl(),
      async ({ request }) => {
        codeAsked.resolve(request)
        return codeAnswer.promise
      },
    ),
  )
  const { screen } = await renderWithRouter(<LoginPage />, LOGIN)

  await signInWithPassword(screen)
  await screen.getByLabelText(/^Authentication code/).fill('000000')
  await screen.getByRole('button', { name: 'Verify' }).click()
  await codeAsked.promise
  await screen.getByRole('button', { name: 'Start over' }).click()
  await screen.getByLabelText(/^Password/).fill('typed-again')
  codeAnswer.resolve(siteRefusal(401, { fields: {}, form: 'the code is not valid' }))

  // The late answer has been handled once no change is running.
  await idle()
  expect(screen.getByText('the code is not valid').query()).toBeNull()
  await expect.element(screen.getByLabelText(/^Email/)).toHaveValue('sam@example.com')
  await expect.element(screen.getByLabelText(/^Password/)).toHaveValue('typed-again')
})

// A challenge is signed over its expiry in whole seconds, so a second login within the same second
// is handed the very same string: the attempt is the code step, not the challenge it carries.
test('a new code step with the same challenge ignores the code sent to the abandoned one', async () => {
  const codeAnswer = Promise.withResolvers<Response>()
  const codeAsked = Promise.withResolvers<Request>()
  worker.use(
    getSiteAuthSessionCreateMockHandler({ outcome: 'challenge', challenge: 'signed-challenge' }),
    http.post<PathParams, SiteLoginSecondFactorInput>(
      getSiteAuthSessionSecondFactorCreateUrl(),
      async ({ request }) => {
        codeAsked.resolve(request)
        return codeAnswer.promise
      },
    ),
  )
  const { screen } = await renderWithRouter(<LoginPage />, LOGIN)

  await signInWithPassword(screen)
  await screen.getByLabelText(/^Authentication code/).fill('000000')
  await screen.getByRole('button', { name: 'Verify' }).click()
  await codeAsked.promise
  await screen.getByRole('button', { name: 'Start over' }).click()
  await signInWithPassword(screen)
  await screen.getByLabelText(/^Authentication code/).fill('123456')

  await expect.element(screen.getByRole('button', { name: 'Verify' })).toBeEnabled()
  codeAnswer.resolve(siteRefusal(401, { fields: {}, form: 'the code is not valid' }))
  await idle()
  expect(screen.getByText('the code is not valid').query()).toBeNull()
  // The code typed on the new step is still in its boxes.
  await expect.element(screen.getByLabelText(/^Authentication code/)).toHaveValue('1')
  await expect.element(screen.getByLabelText('Digit 6')).toHaveValue('6')
})

test('a sign-in whose navigation failed can be tried again', async () => {
  worker.use(getSiteAuthSessionCreateMockHandler({ outcome: 'session' }))
  const { screen, router } = await renderLogin()
  vi.spyOn(router.history, 'push').mockImplementationOnce(() => {
    throw new Error('navigation failed')
  })

  await signInWithPassword(screen)
  await idle()
  await signInWithPassword(screen)

  await expect.poll(() => router.history.location.pathname).toBe(NEXT)
})

test('a Passkey from autofill that signs in after a password login leaves the page once', async () => {
  webauthn.autofill.mockResolvedValue(true)
  const ceremony = passkeyCeremony()
  const finished = Promise.withResolvers<Response>()
  const finishAsked = Promise.withResolvers<Request>()
  worker.use(
    getSiteAuthSessionCreateMockHandler({ outcome: 'session' }),
    getSiteAuthSessionPasskeyChallengeCreateMockHandler({ options: OPTIONS }),
    http.post<PathParams, SitePasskeyLoginInput>(
      getSiteAuthSessionPasskeyCreateUrl(),
      async ({ request }) => {
        finishAsked.resolve(request)
        return finished.promise
      },
    ),
  )
  const { screen, router } = await renderLogin()
  const loginPage = router.history.location.href

  await ceremony.started
  ceremony.choose()
  await finishAsked.promise
  await signInWithPassword(screen)
  await expect.poll(() => router.history.location.pathname).toBe(NEXT)
  finished.resolve(HttpResponse.json({ outcome: 'session' }))

  await idle()
  router.history.back()
  await expect.poll(() => router.history.location.href).toBe(loginPage)
})

test('a challenge cancels the Passkey ceremony the browser offers in the email field', async () => {
  webauthn.autofill.mockResolvedValue(true)
  const ceremony = passkeyCeremony()
  worker.use(
    getSiteAuthSessionCreateMockHandler({ outcome: 'challenge', challenge: 'signed-challenge' }),
    getSiteAuthSessionPasskeyChallengeCreateMockHandler({ options: OPTIONS }),
    getSiteAuthSessionPasskeyCreateMockHandler({ outcome: 'session' }),
  )
  const { screen, router } = await renderLogin()

  await ceremony.started
  await signInWithPassword(screen)
  await expect.element(screen.getByLabelText(/^Authentication code/)).toBeInTheDocument()
  // The person picks a Passkey from a list that is no longer offered.
  ceremony.choose()

  await idle()
  expect(router.history.location.pathname).toBe(secondFactorRoute.to)
  await expect.element(screen.getByLabelText(/^Authentication code/)).toBeInTheDocument()
})

test('a challenge that lands while the autofill ceremony is still being prepared stops it', async () => {
  webauthn.autofill.mockResolvedValue(true)
  // Were the ceremony to start, the person would at once choose a Passkey.
  webauthn.authenticate.mockResolvedValue(ASSERTION)
  const begun = Promise.withResolvers<Response>()
  const beginAsked = Promise.withResolvers<Request>()
  worker.use(
    getSiteAuthSessionCreateMockHandler({ outcome: 'challenge', challenge: 'signed-challenge' }),
    http.post(getSiteAuthSessionPasskeyChallengeCreateUrl(), async ({ request }) => {
      beginAsked.resolve(request)
      return begun.promise
    }),
    getSiteAuthSessionPasskeyCreateMockHandler({ outcome: 'session' }),
  )
  const { screen, router } = await renderLogin()

  await beginAsked.promise
  await signInWithPassword(screen)
  await expect.element(screen.getByLabelText(/^Authentication code/)).toBeInTheDocument()
  begun.resolve(HttpResponse.json({ options: OPTIONS }))

  await idle()
  expect(router.history.location.pathname).toBe(secondFactorRoute.to)
  await expect.element(screen.getByLabelText(/^Authentication code/)).toBeInTheDocument()
})

test('a password login that fails after a Passkey from autofill signed in says nothing', async () => {
  webauthn.autofill.mockResolvedValue(true)
  const ceremony = passkeyCeremony()
  const refused = Promise.withResolvers<Response>()
  worker.use(
    http.post<PathParams, SiteLoginInput>(
      getSiteAuthSessionCreateUrl(),
      async () => refused.promise,
    ),
    getSiteAuthSessionPasskeyChallengeCreateMockHandler({ options: OPTIONS }),
    getSiteAuthSessionPasskeyCreateMockHandler({ outcome: 'session' }),
  )
  const { screen, router } = await renderLogin()

  await ceremony.started
  await signInWithPassword(screen)
  ceremony.choose()
  await expect.poll(() => router.history.location.pathname).toBe(NEXT)
  refused.resolve(siteRefusal(401, { fields: {}, form: 'Invalid credentials' }))

  await idle()
  expect(screen.getByText('Invalid credentials').query()).toBeNull()
})

test('the code step a provider sent the person back to offers no Passkey in autofill', async () => {
  webauthn.autofill.mockResolvedValue(true)
  // Were the ceremony to start, the person would at once choose a Passkey.
  webauthn.authenticate.mockResolvedValue(ASSERTION)
  worker.use(
    getSiteAuthSessionPasskeyChallengeCreateMockHandler({ options: OPTIONS }),
    getSiteAuthSessionPasskeyCreateMockHandler({ outcome: 'session' }),
  )
  const { screen, router } = await renderWithRouter(<SecondFactorPage />, {
    ...routeMount(secondFactorRoute),
    initialPath: '/sign-in/second-factor?challenge=signed-challenge',
  })

  await expect.element(screen.getByLabelText(/^Authentication code/)).toBeInTheDocument()
  await idle()
  expect(router.history.location.pathname).toBe(secondFactorRoute.to)
})

test('the Passkey button waits while a password login is pending', async () => {
  const answer = Promise.withResolvers<Response>()
  worker.use(
    http.post<PathParams, SiteLoginInput>(
      getSiteAuthSessionCreateUrl(),
      async () => answer.promise,
    ),
  )
  const { screen } = await renderWithRouter(<LoginPage />, LOGIN)

  await signInWithPassword(screen, 'user@example.com')

  await expect.element(screen.getByRole('button', { name: 'Use a passkey' })).toBeDisabled()
  answer.resolve(siteRefusal(401, { fields: {}, form: 'Invalid credentials' }))
  await expect.element(screen.getByRole('button', { name: 'Use a passkey' })).toBeEnabled()
})

test('a password login waits while the Passkey button is pending', async () => {
  const ceremony = passkeyCeremony()
  worker.use(getSiteAuthSessionPasskeyChallengeCreateMockHandler({ options: OPTIONS }))
  const { screen } = await renderWithRouter(<LoginPage />, LOGIN)

  await screen.getByRole('button', { name: 'Use a passkey' }).click()

  await expect.element(screen.getByRole('button', { name: 'Sign in' })).toBeDisabled()
  await ceremony.started
  ceremony.dismiss()
  await expect.element(screen.getByRole('button', { name: 'Sign in' })).toBeEnabled()
})

test('the Passkey button logs in without an email or a password', async () => {
  webauthn.authenticate.mockResolvedValue(ASSERTION)
  const finished: unknown[] = []
  worker.use(
    getSiteAuthSessionPasskeyChallengeCreateMockHandler({ options: OPTIONS }),
    http.post<PathParams, SitePasskeyLoginInput>(
      getSiteAuthSessionPasskeyCreateUrl(),
      recording(finished, { outcome: 'session' }),
    ),
  )
  const { screen, router } = await renderWithRouter(<LoginPage />, LOGIN)

  await screen.getByRole('button', { name: 'Use a passkey' }).click()

  await expect.poll(() => router.state.location.pathname).toBe(indexRoute.to)
  expect(webauthn.authenticate).toHaveBeenCalledWith({
    optionsJSON: OPTIONS,
    useBrowserAutofill: false,
  })
  expect(finished).toEqual([{ credential: ASSERTION }])
})

test('the browser offers the Passkeys in the email field and the login finishes on a choice', async () => {
  webauthn.autofill.mockResolvedValue(true)
  const ceremony = passkeyCeremony()
  worker.use(
    getSiteAuthSessionPasskeyChallengeCreateMockHandler({ options: OPTIONS }),
    getSiteAuthSessionPasskeyCreateMockHandler({ outcome: 'session' }),
  )
  const { screen, router } = await renderWithRouter(<LoginPage />, LOGIN)

  // The field is read while the browser offers the Passkeys: the login that follows leaves the page.
  await ceremony.started
  expect(webauthn.authenticate).toHaveBeenCalledWith({
    optionsJSON: OPTIONS,
    useBrowserAutofill: true,
  })
  await expect
    .element(screen.getByLabelText(/^Email/))
    .toHaveAttribute('autocomplete', 'username webauthn')
  ceremony.choose()

  await expect.poll(() => router.state.location.pathname).toBe(indexRoute.to)
})

test('a refused Passkey login says so and stays on the page', async () => {
  webauthn.authenticate.mockResolvedValue(ASSERTION)
  worker.use(
    getSiteAuthSessionPasskeyChallengeCreateMockHandler({ options: OPTIONS }),
    http.post<PathParams, SitePasskeyLoginInput>(getSiteAuthSessionPasskeyCreateUrl(), () =>
      siteRefusal(401, { fields: {}, form: 'the passkey sign-in failed' }),
    ),
  )
  const { screen, router } = await renderWithRouter(<LoginPage />, LOGIN)

  await screen.getByRole('button', { name: 'Use a passkey' }).click()

  await expect.element(screen.getByText('the passkey sign-in failed')).toBeInTheDocument()
  expect(router.state.location.pathname).toBe(LOGIN.initialPath)
})

test('a browser without WebAuthn offers no Passkey button', async () => {
  webauthn.supported.mockReturnValue(false)
  const { screen } = await renderWithRouter(<LoginPage />, LOGIN)

  await expect.element(screen.getByLabelText(/^Email/)).toBeInTheDocument()
  expect(screen.getByRole('button', { name: 'Use a passkey' }).query()).toBeNull()
})
