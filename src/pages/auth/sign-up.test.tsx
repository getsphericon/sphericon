import { http, HttpResponse } from 'msw'
import type { PathParams } from 'msw'
import { afterEach, expect, test, vi } from 'vitest'

import { SignupItemKind } from '../../generated/site-orval/models.ts'
import type {
  SiteSignUpInput,
  SiteResendVerificationInput,
} from '../../generated/site-orval/models.ts'
import {
  getSiteAuthSignInProvidersListMockHandler,
  getSiteAuthSignUpsCreateMockHandler,
} from '../../generated/site-orval/site-auth/site-auth.msw.ts'
import {
  getSiteAuthSignUpsCreateUrl,
  getSiteAuthVerificationEmailsCreateUrl,
} from '../../generated/site-orval/site-auth/site-auth.ts'
import { getSiteLegalDocumentsSignUpItemsListMockHandler } from '../../generated/site-orval/site-legal-documents/site-legal-documents.msw.ts'
import { getSiteUserGetMeUrl } from '../../generated/site-orval/site-user/site-user.ts'
import { inTurn } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import type { Screen } from '../../test/renderWithProviders.tsx'
import { renderApp } from '../../test/renderWithRouter.tsx'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { widget } from '../../test/turnstileState.ts'
import { worker } from '../../test/worker.ts'

vi.mock('@marsidev/react-turnstile', async () => import('../../test/turnstile.tsx'))

async function openSignUp() {
  worker.use(http.get(getSiteUserGetMeUrl(), () => siteRefusal(401)))
  return renderApp('/sign-up')
}

// With fake timers on, every retry of expect.element() (and expect.poll) advances the fake clock by
// its interval, so the clock has moved by the real time a wait took (more on a slow runner) when it
// resolves. A countdown is therefore asserted as a range of seconds, never one exact value, and an
// exact boundary is asserted without a retry.
const FIRST_WAIT = /^(Resend|Sign up) in (3[1-9]|40)s$/
const SECOND_WAIT = /^Resend in (4[1-9]|5\d|60)s$/

async function fillAndSubmit(screen: Screen, email = ' ada@example.com ') {
  await screen.getByLabelText(/^Name/).fill('  Ada Lovelace ')
  await screen.getByLabelText(/^Email/).fill(email)
  await screen.getByLabelText(/^Password/).fill('correct horse battery')
  await screen.getByLabelText(/^Confirm password/).fill('correct horse battery')
  await screen.getByRole('button', { name: 'Sign up' }).click()
}

test('a closed sign-up says it is by invitation instead of showing the form', async () => {
  worker.use(
    http.get(getSiteUserGetMeUrl(), () => siteRefusal(401)),
    getSiteAuthSignInProvidersListMockHandler({
      items: [{ name: 'google', displayName: 'Google' }],
      signUpOpen: false,
    }),
  )
  const { screen } = await renderApp('/sign-up')

  await expect.element(screen.getByText('Sign-up is by invitation')).toBeVisible()
  expect(screen.getByLabelText(/^Email/).query()).toBeNull()
  await expect.element(screen.getByRole('link', { name: /Google/ })).toBeVisible()
  await expectAccessible()
})

test('an open sign-up shows the form', async () => {
  const { screen } = await openSignUp()

  await expect.element(screen.getByLabelText(/^Email/)).toBeVisible()
  expect(screen.getByText('Sign-up is by invitation').query()).toBeNull()
})

test('keeps the check-email page and address when the browser opens its URL again', async () => {
  const resends: unknown[] = []
  worker.use(
    http.get(getSiteUserGetMeUrl(), () => siteRefusal(401)),
    http.post<PathParams, SiteSignUpInput>(getSiteAuthSignUpsCreateUrl(), () =>
      HttpResponse.json(
        { nextRequestAt: new Date(Date.now() + 60_000).toISOString() },
        { status: 202 },
      ),
    ),
    http.post<PathParams, SiteResendVerificationInput>(
      getSiteAuthVerificationEmailsCreateUrl(),
      async ({ request }) => {
        resends.push(await request.json())
        return new HttpResponse(null, { status: 202 })
      },
    ),
  )
  const { screen, router } = await renderApp('/sign-up')
  await fillAndSubmit(screen)
  await expect.poll(() => router.state.location.pathname).toBe('/sign-up/check-email')
  await screen.unmount()

  const reopened = await renderApp('/sign-up/check-email')
  await expect.element(reopened.screen.getByText(/ada@example\.com/)).toBeVisible()
  await expectAccessible()
  expect(resends).toEqual([])
  await expect.element(reopened.screen.getByRole('button', { name: /^Resend in/ })).toBeDisabled()
  await reopened.screen.getByRole('button', { name: 'Edit email address' }).click()
  await expect.element(reopened.screen.getByLabelText(/^Email/)).toHaveValue('ada@example.com')
})

test('opening the check-email URL without having signed up returns to the form', async () => {
  worker.use(http.get(getSiteUserGetMeUrl(), () => siteRefusal(401)))
  const { screen, router } = await renderApp('/sign-up/check-email')
  await expect.element(screen.getByLabelText(/^Email/)).toBeVisible()
  expect(router.state.location.pathname).toBe('/sign-up')
})

// The form sends the name as typed, and the server trims it (ADR 0206); an email input hands
// over its address without the spaces around it.
test('signs up with the name, email and password typed, then asks to check the email', async () => {
  const bodies: unknown[] = []
  worker.use(
    http.post<PathParams, SiteSignUpInput>(getSiteAuthSignUpsCreateUrl(), async ({ request }) => {
      bodies.push(await request.json())
      return new HttpResponse(null, { status: 202 })
    }),
  )
  const { screen } = await openSignUp()

  await expect.element(screen.getByLabelText(/^Confirm password/)).toBeVisible()
  await expectAccessible()
  await fillAndSubmit(screen)

  await expect.element(screen.getByText('Check your email')).toBeInTheDocument()
  await expect.element(screen.getByText(/ada@example\.com/)).toBeInTheDocument()
  expect(bodies).toEqual([
    {
      name: '  Ada Lovelace ',
      email: 'ada@example.com',
      password: 'correct horse battery',
      signupItems: [],
    },
  ])
})

test('signs up an address on an internationalized domain', async () => {
  const bodies: unknown[] = []
  worker.use(
    http.post<PathParams, SiteSignUpInput>(getSiteAuthSignUpsCreateUrl(), async ({ request }) => {
      bodies.push(await request.json())
      return new HttpResponse(null, { status: 202 })
    }),
  )
  const { screen } = await openSignUp()

  await fillAndSubmit(screen, 'ada@пример.рф')

  await expect.element(screen.getByText('Check your email')).toBeInTheDocument()
  // The browser's email input holds the domain in its ASCII form; the server takes either.
  expect(bodies).toEqual([
    {
      name: '  Ada Lovelace ',
      email: 'ada@xn--e1afmkfd.xn--p1ai',
      password: 'correct horse battery',
      signupItems: [],
    },
  ])
})

test("sends an address the server will refuse, and shows the server's refusal under it", async () => {
  // The server's refusal of an address no one can receive mail at, as it words it.
  const refusal = 'enter an email address you can receive mail at, like name@example.com'
  const bodies: unknown[] = []
  worker.use(
    http.post<PathParams, SiteSignUpInput>(getSiteAuthSignUpsCreateUrl(), async ({ request }) => {
      bodies.push(await request.json())
      return siteRefusal(400, { fields: { email: refusal } })
    }),
  )
  const { screen } = await openSignUp()

  await fillAndSubmit(screen, 'ada@intranet')

  const email = screen.getByLabelText(/^Email/)
  await expect.element(email).toHaveAccessibleDescription(refusal)
  await expect.element(email).toHaveAttribute('aria-invalid', 'true')
  expect(bodies).toEqual([
    {
      name: '  Ada Lovelace ',
      email: 'ada@intranet',
      password: 'correct horse battery',
      signupItems: [],
    },
  ])
})

test('shows the API error and stays on the form when the Sign-up fails', async () => {
  worker.use(
    http.post<PathParams, SiteSignUpInput>(getSiteAuthSignUpsCreateUrl(), () =>
      siteRefusal(400, { fields: {}, form: 'Name is required' }),
    ),
  )
  const { screen } = await openSignUp()

  await fillAndSubmit(screen)

  await expect.element(screen.getByText('Name is required')).toBeInTheDocument()
  await expect.element(screen.getByText('Sign-up failed')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Sign up' })).toBeInTheDocument()
})

test('shows a refused field under that field, and signs up once it is corrected', async () => {
  // The answers to the attempts in turn: the first is refused, the corrected one accepted.
  const answers = inTurn<Response>(
    () =>
      siteRefusal(400, { fields: { password: 'the password must be 8 to 256 characters long' } }),
    () => new HttpResponse(null, { status: 202 }),
  )
  worker.use(http.post<PathParams, SiteSignUpInput>(getSiteAuthSignUpsCreateUrl(), answers))
  const { screen } = await openSignUp()

  await fillAndSubmit(screen)

  const password = screen.getByLabelText(/^Password/)
  await expect
    .element(password)
    .toHaveAccessibleDescription(/the password must be 8 to 256 characters long/)
  await expect.element(password).toHaveAttribute('aria-invalid', 'true')
  expect(screen.getByText('Sign-up failed').query()).toBeNull()

  await password.fill('a longer password')
  await expect
    .element(password)
    .not.toHaveAccessibleDescription(/the password must be 8 to 256 characters long/)
  await expect.element(password).not.toHaveAttribute('aria-invalid')
  await screen.getByLabelText(/^Confirm password/).fill('a longer password')
  await screen.getByRole('button', { name: 'Sign up' }).click()

  await expect.element(screen.getByText('Check your email')).toBeInTheDocument()
})

test('still tells a refusal it cannot show at a field, next to the refused field', async () => {
  worker.use(
    http.post<PathParams, SiteSignUpInput>(getSiteAuthSignUpsCreateUrl(), () =>
      siteRefusal(400, {
        fields: {
          password: 'the password must be 8 to 256 characters long',
          signupItems: 'the Sign-up items changed, reload the page',
        },
      }),
    ),
  )
  const { screen } = await openSignUp()

  await fillAndSubmit(screen)

  await expect
    .element(screen.getByLabelText(/^Password/))
    .toHaveAccessibleDescription(/the password must be 8 to 256 characters long/)
  await expect.element(screen.getByText('Sign-up failed')).toBeInTheDocument()
  await expect
    .element(screen.getByText('the Sign-up items changed, reload the page'))
    .toBeInTheDocument()
})

afterEach(() => {
  Reflect.deleteProperty(window, '__REQUIRE_EMAIL_VERIFICATION__')
  vi.useRealTimers()
})

test('with the gate off it asks for a password, sends it and points to sign in', async () => {
  worker.use(
    http.post<PathParams, SiteSignUpInput>(getSiteAuthSignUpsCreateUrl(), () =>
      HttpResponse.json(
        { nextRequestAt: new Date(Date.now() + 3_600_000).toISOString() },
        { status: 202 },
      ),
    ),
  )
  const previous = await openSignUp()
  await fillAndSubmit(previous.screen)
  await expect.element(previous.screen.getByRole('button', { name: /Resend at/ })).toBeDisabled()
  await previous.screen.unmount()

  Reflect.set(window, '__REQUIRE_EMAIL_VERIFICATION__', false)
  const bodies: unknown[] = []
  worker.use(
    http.post<PathParams, SiteSignUpInput>(getSiteAuthSignUpsCreateUrl(), async ({ request }) => {
      bodies.push(await request.json())
      return new HttpResponse(null, { status: 202 })
    }),
  )
  const { screen } = await openSignUp()

  await screen.getByLabelText(/^Name/).fill('Ada Lovelace')
  await screen.getByLabelText(/^Email/).fill('ada@example.com')
  await screen.getByLabelText(/^Password/).fill('correct horse battery')
  await screen.getByLabelText(/^Confirm password/).fill('correct horse battery')
  await screen.getByRole('button', { name: 'Sign up' }).click()

  await expect.element(screen.getByText('Account created')).toBeInTheDocument()
  expect(bodies).toEqual([
    {
      name: 'Ada Lovelace',
      email: 'ada@example.com',
      password: 'correct horse battery',
      signupItems: [],
    },
  ])
})

test('sends nothing when the confirmation differs, and marks the confirmation', async () => {
  const bodies: unknown[] = []
  worker.use(
    http.post<PathParams, SiteSignUpInput>(getSiteAuthSignUpsCreateUrl(), async ({ request }) => {
      bodies.push(await request.json())
      return new HttpResponse(null, { status: 202 })
    }),
  )
  const { screen } = await openSignUp()

  await screen.getByLabelText(/^Name/).fill('Ada Lovelace')
  await screen.getByLabelText(/^Email/).fill('ada@example.com')
  await screen.getByLabelText(/^Password/).fill('correct horse battery')
  await screen.getByLabelText(/^Confirm password/).fill('something else')
  await screen.getByRole('button', { name: 'Sign up' }).click()

  await expect.element(screen.getByText('Passwords do not match')).toBeInTheDocument()
  const confirm = screen.getByLabelText(/^Confirm password/)
  await expect.element(confirm).toHaveAttribute('aria-invalid', 'true')
  expect(bodies).toEqual([])
})

test('keeps the server countdown and confirmation on refresh, then allows another request', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSiteAuthSignUpsCreateMockHandler({ nextRequestAt: '2026-03-01T14:01:00Z' }),
    http.post<PathParams, SiteResendVerificationInput>(
      getSiteAuthVerificationEmailsCreateUrl(),
      async ({ request }) => {
        bodies.push(await request.json())
        return HttpResponse.json({ nextRequestAt: '2026-03-01T14:02:00Z' }, { status: 202 })
      },
    ),
  )
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'Date'] })
  vi.setSystemTime(new Date('2026-03-01T14:00:20Z'))
  const first = await openSignUp()
  await fillAndSubmit(first.screen)

  await expect.element(first.screen.getByRole('button', { name: FIRST_WAIT })).toBeDisabled()
  await first.screen.unmount()

  const { screen } = await renderApp('/sign-up/check-email')
  await expect.element(screen.getByRole('button', { name: FIRST_WAIT })).toBeDisabled()
  await vi.advanceTimersByTimeAsync(40_000)
  await screen.getByRole('button', { name: 'Resend verification email' }).click()

  await expect.element(screen.getByRole('button', { name: SECOND_WAIT })).toBeDisabled()
  expect(bodies).toEqual([{ email: 'ada@example.com' }])
})

test('blocks an in-flight Sign-up and shows the address deadline of a refusal on the form', async () => {
  const answer = Promise.withResolvers<Response>()
  const bodies: unknown[] = []
  worker.use(
    http.post<PathParams, SiteSignUpInput>(getSiteAuthSignUpsCreateUrl(), async ({ request }) => {
      bodies.push(await request.json())
      return answer.promise
    }),
  )
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'Date'] })
  vi.setSystemTime(new Date('2026-03-01T14:00:20Z'))
  const { screen } = await openSignUp()
  await fillAndSubmit(screen)
  await expect.element(screen.getByLabelText(/^Email/)).toBeDisabled()
  const submit = screen.getByRole('button', { name: 'Sign up' })
  await expect.element(submit).toBeDisabled()
  const form = submit.element().closest('form')
  form?.requestSubmit()
  answer.resolve(
    HttpResponse.json(
      {
        fields: {},
        retryAfter: 40,
        nextRequestAt: '2026-03-01T14:01:00Z',
      },
      { status: 429 },
    ),
  )

  await expect.element(screen.getByRole('button', { name: FIRST_WAIT })).toBeDisabled()
  await expect.element(screen.getByLabelText(/^Email/)).toBeEnabled()
  await vi.advanceTimersByTimeAsync(40_000)
  await expect.element(screen.getByRole('button', { name: 'Sign up' })).toBeEnabled()
  expect(bodies).toEqual([
    {
      name: '  Ada Lovelace ',
      email: 'ada@example.com',
      password: 'correct horse battery',
      signupItems: [],
    },
  ])
})

test('shows the local time when Sign-up spends the last request and keeps it on refresh', async () => {
  const deadline = '2026-03-01T15:02:01Z'
  worker.use(getSiteAuthSignUpsCreateMockHandler({ nextRequestAt: deadline }))
  const localTime = new Date(deadline).toLocaleTimeString('en', { timeStyle: 'medium' })
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'Date'] })
  vi.setSystemTime(new Date('2026-03-01T14:02:00Z'))
  const first = await openSignUp()
  await fillAndSubmit(first.screen)
  const name = new RegExp(`Resend at .*${localTime}`)
  await expect.element(first.screen.getByRole('button', { name })).toBeDisabled()
  await first.screen.unmount()

  vi.setSystemTime(new Date('2026-03-01T15:02:00.123Z'))
  const { screen } = await renderApp('/sign-up/check-email')
  await expect.element(screen.getByRole('button', { name })).toBeDisabled()
  // The hour wait stays a local time until it ends, in its last minute too.
  await vi.advanceTimersByTimeAsync(Date.parse(deadline) - Date.now() - 1)
  expect(screen.getByRole('button', { name }).element()).toBeDisabled()
  await vi.advanceTimersByTimeAsync(1)
  await expect
    .element(screen.getByRole('button', { name: 'Resend verification email' }))
    .toBeEnabled()
})

// The server rounds `nextRequestAt` up to the next second and a browser clock is not exact, so the
// minute wait arrives as a little over a minute, or several minutes when the clock is behind: it is
// still a countdown, never a local time.
test.each([
  ['rounded up by the server', '2026-03-01T14:01:00.900Z', '2026-03-01T14:00:00Z'],
  [
    'seen through a browser clock 3 minutes behind',
    '2026-03-01T14:01:00.900Z',
    '2026-03-01T13:57:00Z',
  ],
])('counts down the minute wait %s', async (_name, deadline, now) => {
  worker.use(getSiteAuthSignUpsCreateMockHandler({ nextRequestAt: deadline }))
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'Date'] })
  vi.setSystemTime(new Date(now))
  const { screen } = await openSignUp()
  await fillAndSubmit(screen)
  await expect.element(screen.getByRole('button', { name: /^Resend in \d+s$/ })).toBeDisabled()
})

// The Sign-up items of an Instance that has them (ADR 0062): one of each kind.
const SIGNUP_ITEMS = [
  {
    key: 'terms',
    title: 'Terms of service',
    kind: SignupItemKind.required_acceptance,
    version: '2026-02',
  },
  { key: 'news', title: 'News from us', kind: SignupItemKind.optional_consent, version: '2026-01' },
  {
    key: 'data-notice',
    title: 'How we use your data',
    kind: SignupItemKind.notice,
    version: '2026-01',
  },
]

test('asks each Sign-up item unticked, links each to its page, and sends the answers', async () => {
  worker.use(getSiteLegalDocumentsSignUpItemsListMockHandler({ items: SIGNUP_ITEMS }))
  const bodies: unknown[] = []
  worker.use(
    http.post<PathParams, SiteSignUpInput>(getSiteAuthSignUpsCreateUrl(), async ({ request }) => {
      bodies.push(await request.json())
      return new HttpResponse(null, { status: 202 })
    }),
  )
  const { screen } = await openSignUp()

  const terms = screen.getByRole('checkbox', { name: 'Terms of service' })
  await expect.element(terms).not.toBeChecked()
  await expect.element(screen.getByRole('checkbox', { name: 'News from us' })).not.toBeChecked()
  await expect
    .element(screen.getByRole('link', { name: 'How we use your data' }))
    .toHaveAttribute('href', '/legal/data-notice')
  await expect
    .element(screen.getByRole('link', { name: 'Read the Terms of service' }))
    .toHaveAttribute('href', '/legal/terms')
  await terms.click()
  await fillAndSubmit(screen)

  await expect.element(screen.getByText('Check your email')).toBeInTheDocument()
  expect(bodies).toEqual([
    {
      name: '  Ada Lovelace ',
      email: 'ada@example.com',
      password: 'correct horse battery',
      signupItems: [
        { key: 'terms', version: '2026-02', accepted: true },
        { key: 'news', version: '2026-01', accepted: false },
        { key: 'data-notice', version: '2026-01' },
      ],
    },
  ])
})

test('shows the refusal of a required acceptance under its box', async () => {
  worker.use(getSiteLegalDocumentsSignUpItemsListMockHandler({ items: SIGNUP_ITEMS }))
  worker.use(
    http.post<PathParams, SiteSignUpInput>(getSiteAuthSignUpsCreateUrl(), () =>
      siteRefusal(400, {
        fields: { 'signupItems[0].accepted': 'accept the Terms of service to sign up' },
      }),
    ),
  )
  const { screen } = await openSignUp()

  await expect.element(screen.getByRole('checkbox', { name: 'Terms of service' })).toBeVisible()
  await fillAndSubmit(screen)

  const terms = screen.getByRole('checkbox', { name: 'Terms of service' })
  await expect.element(terms).toHaveAccessibleDescription(/accept the Terms of service to sign up/)
})

test('without a site key no widget is rendered and the Sign-up carries no token', async () => {
  widget.renders.length = 0
  const bodies: unknown[] = []
  worker.use(
    http.post<PathParams, SiteSignUpInput>(getSiteAuthSignUpsCreateUrl(), async ({ request }) => {
      bodies.push(await request.json())
      return new HttpResponse(null, { status: 202 })
    }),
  )
  const { screen } = await openSignUp()

  await fillAndSubmit(screen)

  await expect.element(screen.getByText('Check your email')).toBeInTheDocument()
  expect(widget.renders).toEqual([])
  expect(bodies).toEqual([expect.not.objectContaining({ turnstileToken: expect.anything() })])
})

test('with a site key the form waits for a token, sends it, and checks again after a refusal', async () => {
  widget.renders.length = 0
  widget.resets = 0
  const bodies: { turnstileToken?: string }[] = []
  const answers = inTurn<Response>(
    () => siteRefusal(400, { fields: {}, form: 'the bot check failed' }),
    () => new HttpResponse(null, { status: 202 }),
  )
  worker.use(
    getSiteAuthSignInProvidersListMockHandler({
      items: [],
      signUpOpen: true,
      turnstileSiteKey: 'site-key',
    }),
    http.post<PathParams, SiteSignUpInput>(getSiteAuthSignUpsCreateUrl(), async ({ request }) => {
      bodies.push(await request.json())
      return answers()
    }),
  )
  const { screen } = await openSignUp()
  await expect.element(screen.getByRole('button', { name: 'Solve check' })).toBeVisible()
  expect(widget.renders[0]).toEqual({ siteKey: 'site-key', action: 'sign_up' })

  await expect.element(screen.getByRole('button', { name: 'Sign up' })).toBeDisabled()
  // The submit waits for a prerequisite, so the form says which (docs/standards/ui.md).
  await expect.element(screen.getByText('Checking that you are not a bot…')).toBeVisible()
  await screen.getByRole('button', { name: 'Solve check' }).click()
  await expect.element(screen.getByRole('button', { name: 'Sign up' })).toBeEnabled()
  expect(screen.getByText('Checking that you are not a bot…').query()).toBeNull()
  await fillAndSubmit(screen)

  await expect.element(screen.getByText('the bot check failed')).toBeInTheDocument()
  expect(bodies.map((b) => b.turnstileToken)).toEqual(['token-0'])
  expect(widget.resets).toBe(1)
  await expect.element(screen.getByRole('button', { name: 'Sign up' })).toBeDisabled()

  await screen.getByRole('button', { name: 'Solve check' }).click()
  await screen.getByRole('button', { name: 'Sign up' }).click()
  await expect.element(screen.getByText('Check your email')).toBeInTheDocument()
  expect(bodies.map((b) => b.turnstileToken)).toEqual(['token-0', 'token-1'])
})
