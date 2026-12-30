import { http, HttpResponse } from 'msw'
import type { PathParams } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import type {
  SiteSecondFactorEnrollment,
  SiteSecondFactorStatus,
  SiteSecondFactorStartInput,
  SiteSecondFactorConfirmInput,
  SiteRecoveryCodesInput,
  SiteSecondFactorDisableInput,
} from '../../generated/site-orval/models.ts'
import { getSiteAuthSignInProvidersListMockHandler } from '../../generated/site-orval/site-auth/site-auth.msw.ts'
import { getSitePasskeysListMockHandler } from '../../generated/site-orval/site-passkeys/site-passkeys.msw.ts'
import {
  getSiteSecondFactorGetStatusUrl,
  getSiteSecondFactorStartEnrollmentUrl,
  getSiteSecondFactorConfirmEnrollmentUrl,
  getSiteSecondFactorRegenerateRecoveryCodesUrl,
  getSiteSecondFactorDisableUrl,
} from '../../generated/site-orval/site-second-factor/site-second-factor.ts'
import { Route as securityRoute } from '../../routes/account/security.tsx'
import { inTurn } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { secondFactorStatus, testId } from '../../test/payloads.ts'
import type { Screen } from '../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { routeMount } from '../../test/routeMount.ts'
import { siteFields, siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { SecurityPage } from './security.tsx'

type Op = 'start' | 'confirm' | 'regenerate' | 'disable'
interface Call {
  op: Op
  body: unknown
}
type Handler = (req: Request) => Response | Promise<Response>

const enrollment: SiteSecondFactorEnrollment = {
  enrollmentId: testId(1),
  secret: 'JBSWY3DPEHPK3PXP',
  otpauthUri:
    'otpauth://totp/sphericon:info@getsphericon.com?secret=JBSWY3DPEHPK3PXP&issuer=sphericon',
}
const codes = ['aaaaa-bbbbb', 'ccccc-ddddd'] as const

// Serves the Second factor endpoints with a status the mutations move, and records
// every mutating call. A held operation answers once its promise settles. Each Start issues the
// next enrollment id, as the server does: the first is `enrollment`'s.
function serveSecurity(
  calls: Call[],
  initial: SiteSecondFactorStatus,
  {
    overrides = {},
    hold = {},
  }: {
    overrides?: Partial<Record<Op, Handler>>
    hold?: Partial<Record<Op, Promise<unknown>>>
  } = {},
) {
  let status = initial
  let started = 0
  const serve =
    (op: Op, fallback: Handler): Handler =>
    async (req) => {
      const text = await req.clone().text()
      calls.push({ op, body: text ? JSON.parse(text) : null })
      await hold[op]
      return (overrides[op] ?? fallback)(req)
    }
  worker.use(
    http.get(getSiteSecondFactorGetStatusUrl(), () => HttpResponse.json(status)),
    http.post<PathParams, SiteSecondFactorStartInput>(
      getSiteSecondFactorStartEnrollmentUrl(),
      async ({ request }) =>
        serve('start', () => {
          status = { ...initial, enabled: false, pending: true, recoveryCodesRemaining: 0 }
          started += 1
          return HttpResponse.json({ ...enrollment, enrollmentId: testId(started) })
        })(request),
    ),
    http.post<PathParams, SiteSecondFactorConfirmInput>(
      getSiteSecondFactorConfirmEnrollmentUrl(),
      async ({ request }) =>
        serve('confirm', () => {
          status = {
            ...initial,
            enabled: true,
            pending: false,
            recoveryCodesRemaining: codes.length,
          }
          return HttpResponse.json({ codes })
        })(request),
    ),
    http.post<PathParams, SiteRecoveryCodesInput>(
      getSiteSecondFactorRegenerateRecoveryCodesUrl(),
      async ({ request }) => serve('regenerate', () => HttpResponse.json({ codes }))(request),
    ),
    http.delete<PathParams, SiteSecondFactorDisableInput>(
      getSiteSecondFactorDisableUrl(),
      async ({ request }) =>
        serve('disable', () => {
          status = { ...initial, enabled: false, pending: false, recoveryCodesRemaining: 0 }
          return new HttpResponse(null, { status: 204 })
        })(request),
    ),
  )
}

const off = secondFactorStatus()
const on = secondFactorStatus({ enabled: true, recoveryCodesRemaining: 3 })

const renderPage = async () => renderWithRouter(<SecurityPage />, routeMount(securityRoute))

const authenticatorSwitch = (screen: Screen) =>
  screen.getByRole('switch', { name: /^Authenticator app/ })

// Starts the setup with the password and types the code from the app, short of Turn on.
async function enterEnrollment(screen: Screen) {
  await authenticatorSwitch(screen).click()
  await screen.getByLabelText(/^Current password/).fill('pw-123456')
  await screen.getByRole('button', { name: 'Continue' }).click()
  await screen.getByLabelText(/^Code from the app/).fill('123456')
}

test('enrolls an authenticator app and shows the recovery codes once', async () => {
  const calls: Call[] = []
  serveSecurity(calls, off)
  const { screen } = await renderPage()

  await expect.element(authenticatorSwitch(screen)).not.toBeChecked()
  await expectAccessible()
  await authenticatorSwitch(screen).click()
  await screen.getByLabelText(/^Current password/).fill('pw-123456')
  await screen.getByRole('button', { name: 'Continue' }).click()

  await expect
    .element(screen.getByRole('img', { name: 'QR code for the authenticator app' }))
    .toBeInTheDocument()
  await screen.getByRole('button', { name: 'Show setup key' }).click()
  await expect
    .element(screen.getByLabelText('Setup key', { exact: true }))
    .toHaveValue(enrollment.secret)
  await expectAccessible()

  await screen.getByLabelText(/^Code from the app/).fill('123456')
  await screen.getByRole('button', { name: 'Turn on' }).click()

  // The codes replace the setup in the same modal.
  await expect
    .element(screen.getByRole('dialog', { name: 'Save your recovery codes' }))
    .toBeInTheDocument()
  await Promise.all(
    codes.map(async (code) => {
      await expect.element(screen.getByText(code)).toBeInTheDocument()
    }),
  )
  await expectAccessible()
  expect(calls).toEqual([
    { op: 'start', body: { currentPassword: 'pw-123456' } },
    {
      op: 'confirm',
      body: { currentPassword: 'pw-123456', enrollmentId: enrollment.enrollmentId, code: '123456' },
    },
  ])

  await screen.getByRole('button', { name: 'I have saved them' }).click()
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
  await expect.element(authenticatorSwitch(screen)).toBeChecked()
  await expect.element(screen.getByText('2 left')).toBeInTheDocument()
})

// The username is hidden from the person, so only its presence for the password manager is asserted.
test("the setup names the User to the browser's password manager, which can then fill the password", async () => {
  serveSecurity([], off)
  const { screen } = await renderPage()

  await authenticatorSwitch(screen).click()
  const dialog = screen.getByRole('dialog', { name: 'Turn on two-factor authentication' })

  await expect
    .element(dialog.getByLabelText(/^Current password/))
    .toHaveAttribute('autocomplete', 'current-password')
  // Password managers read the field right before the password as its username.
  const username = dialog.getByRole('textbox', { includeHidden: true }).first()
  await expect.element(username).toHaveAttribute('autocomplete', 'username')
  await expect.element(username).toHaveValue('user@example.test')
})

test('shows the recovery codes once the confirmed status has loaded', async () => {
  serveSecurity([], off)
  const { screen } = await renderPage()
  await enterEnrollment(screen)

  // The status refetch the confirmation sets off is held until the test lets it answer.
  const refetch = requestGate()
  worker.use(
    http.get(getSiteSecondFactorGetStatusUrl(), async () => {
      await refetch.hold()
      return HttpResponse.json({ ...on, recoveryCodesRemaining: codes.length })
    }),
  )
  await screen.getByRole('button', { name: 'Turn on' }).click()

  // Confirm has answered and the status is being refetched: no codes yet.
  await refetch.received
  const codesBeforeStatus = screen.getByText('Save your recovery codes').elements()
  expect(codesBeforeStatus).toEqual([])

  // The refetch answers `enabled: true`, and only then are the codes shown.
  refetch.release()
  await expect.element(screen.getByText('Save your recovery codes')).toBeInTheDocument()
  await expect.element(screen.getByText(codes[0])).toBeInTheDocument()
  await expect.element(authenticatorSwitch(screen)).toBeChecked()
})

test('shows the recovery codes when the setup is closed while the confirmation is pending', async () => {
  const confirmed = Promise.withResolvers<undefined>()
  serveSecurity([], off, { hold: { confirm: confirmed.promise } })
  const { screen } = await renderPage()
  await enterEnrollment(screen)
  await screen.getByRole('button', { name: 'Turn on' }).click()

  await expect.element(screen.getByRole('button', { name: 'Turn on' })).toBeDisabled()
  await userEvent.keyboard('{Escape}')
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()

  confirmed.resolve(undefined)
  await expect.element(screen.getByText('Save your recovery codes')).toBeInTheDocument()
  await expect.element(screen.getByText(codes[0])).toBeInTheDocument()
})

test('overlapping confirmations show the current refusal under the code and the earlier one in a toast', async () => {
  const stale = Promise.withResolvers<Response>()
  serveSecurity([], off, {
    overrides: {
      confirm: inTurn<Response | Promise<Response>>(
        async () => stale.promise,
        () => siteRefusal(400, { fields: { code: 'New code refused' } }),
      ),
    },
  })
  const { screen } = await renderPage()
  await enterEnrollment(screen)
  await screen.getByRole('button', { name: 'Turn on' }).click()
  await expect.element(screen.getByRole('button', { name: 'Turn on' })).toBeDisabled()
  await userEvent.keyboard('{Escape}')

  await enterEnrollment(screen)
  await expect.element(screen.getByRole('button', { name: 'Turn on' })).toBeEnabled()

  await screen.getByRole('button', { name: 'Turn on' }).click()
  await expect.element(screen.getByText('New code refused')).toBeVisible()
  stale.resolve(siteRefusal(409, { fields: {}, form: 'The enrollment was replaced' }))
  await expect.element(screen.getByText('The enrollment was replaced')).toBeVisible()
  await expect.element(screen.getByText('New code refused')).toBeVisible()
})

test('a confirmation refused after setup closes still reports the failure', async () => {
  const confirmed = Promise.withResolvers<undefined>()
  serveSecurity([], off, {
    hold: { confirm: confirmed.promise },
    overrides: { confirm: () => siteRefusal(400, { fields: { code: 'Code refused' } }) },
  })
  const { screen } = await renderPage()
  await enterEnrollment(screen)
  await screen.getByRole('button', { name: 'Turn on' }).click()
  await expect.element(screen.getByRole('button', { name: 'Turn on' })).toBeDisabled()
  await userEvent.keyboard('{Escape}')
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
  confirmed.resolve(undefined)
  await expect
    .element(screen.getByText('Could not turn on two-factor authentication'))
    .toBeVisible()
})

test('reports a wrong confirmation code and keeps the setup open', async () => {
  serveSecurity([], off, {
    overrides: { confirm: () => siteRefusal(400, { fields: { code: 'the code is not valid' } }) },
  })
  const { screen } = await renderPage()

  await enterEnrollment(screen)
  await screen.getByRole('button', { name: 'Turn on' }).click()

  await expect
    .element(screen.getByRole('dialog').getByText('the code is not valid'))
    .toBeInTheDocument()
  await expect.element(screen.getByLabelText(/^Code from the app/)).toHaveValue('')
  await expect
    .element(screen.getByText('Could not turn on two-factor authentication'))
    .not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Show setup key' }).click()
  await expect
    .element(screen.getByLabelText('Setup key', { exact: true }))
    .toHaveValue(enrollment.secret)
  const saveYourRecoveryCodesMessage = screen.getByText('Save your recovery codes').elements()
  expect(saveYourRecoveryCodesMessage).toEqual([])
})

test('regenerates the recovery codes with the password and a code', async () => {
  const calls: Call[] = []
  serveSecurity(calls, on)
  const { screen } = await renderPage()

  await expect.element(screen.getByText('3 left')).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Generate new codes' }).click()
  await screen.getByLabelText(/^Current password/).fill('pw-123456')
  await screen.getByLabelText(/^Code from the app/).fill('654321')
  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Generate new codes' }).click()

  await expect
    .element(screen.getByRole('dialog', { name: 'Save your recovery codes' }))
    .toBeInTheDocument()
  await expect.element(screen.getByText(codes[1])).toBeInTheDocument()
  expect(calls).toEqual([
    { op: 'regenerate', body: { currentPassword: 'pw-123456', code: '654321' } },
  ])
})

test('a refused password of new recovery codes shows under its field, with no toast', async () => {
  serveSecurity([], on, {
    overrides: {
      regenerate: () =>
        siteRefusal(400, {
          fields: siteFields({ currentPassword: ['current password is required'] }),
        }),
    },
  })
  const { screen } = await renderPage()

  await screen.getByRole('button', { name: 'Generate new codes' }).click()
  await screen.getByLabelText(/^Code from the app/).fill('654321')
  await screen.getByRole('dialog').getByRole('button', { name: 'Generate new codes' }).click()

  await expect
    .element(screen.getByLabelText(/^Current password/))
    .toHaveAccessibleDescription('current password is required')
  const toasts = screen.getByText('Could not generate recovery codes').elements()
  expect(toasts).toEqual([])
})

test('disables the second factor with the password and a code', async () => {
  const calls: Call[] = []
  serveSecurity(calls, on)
  const { screen } = await renderPage()

  await authenticatorSwitch(screen).click()
  await screen.getByLabelText(/^Current password/).fill('pw-123456')
  await screen.getByLabelText(/^Code from the app/).fill('654321')
  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Turn off' }).click()

  await expect.element(screen.getByText('Two-factor authentication is off')).toBeInTheDocument()
  expect(calls).toEqual([{ op: 'disable', body: { currentPassword: 'pw-123456', code: '654321' } }])
  await expect.element(authenticatorSwitch(screen)).not.toBeChecked()
})

const passwordless = { passwordSet: false, identityProofFresh: true }

test('a User with no password enrolls with a fresh provider login and no password field', async () => {
  const calls: Call[] = []
  serveSecurity(calls, { ...off, ...passwordless })
  const { screen } = await renderPage()

  await authenticatorSwitch(screen).click()
  await expect.element(screen.getByRole('button', { name: 'Continue' })).toBeInTheDocument()
  const currentPasswordControl = screen.getByLabelText(/^Current password/).elements()
  expect(currentPasswordControl).toEqual([])
  await screen.getByRole('button', { name: 'Continue' }).click()
  await screen.getByLabelText(/^Code from the app/).fill('123456')
  await screen.getByRole('button', { name: 'Turn on' }).click()

  await expect.element(screen.getByText('Save your recovery codes')).toBeInTheDocument()
  expect(calls).toEqual([
    // A User with no password sends the password blank, which the server reads as none.
    { op: 'start', body: { currentPassword: '' } },
    {
      op: 'confirm',
      body: { currentPassword: '', code: '123456', enrollmentId: enrollment.enrollmentId },
    },
  ])
})

test('a User with no password and a Passkey is offered a Passkey check for the Second factor', async () => {
  serveSecurity([], { ...off, passwordSet: false, identityProofFresh: false })
  worker.use(
    getSitePasskeysListMockHandler({
      items: [{ id: testId(1), name: 'My laptop', createdAt: '2026-01-01T00:00:00Z' }],
      available: true,
      passwordSet: false,
      identityProofFresh: false,
    }),
  )
  const { screen } = await renderPage()
  await authenticatorSwitch(screen).click()

  await expect
    .element(screen.getByRole('button', { name: 'Verify with a passkey' }))
    .toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Continue' })).not.toBeInTheDocument()
})

test('a User with no password and an old provider login is sent to sign in with a provider again', async () => {
  serveSecurity([], { ...off, passwordSet: false, identityProofFresh: false })
  worker.use(
    getSiteAuthSignInProvidersListMockHandler({
      items: [{ name: 'google', displayName: 'Google' }],
      signUpOpen: true,
    }),
  )
  const { screen } = await renderPage()
  await authenticatorSwitch(screen).click()

  await expect.element(screen.getByText('Confirm it is you')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Continue with Google' }))
    .toHaveAttribute(
      'href',
      '/ui/sign-in-providers/google/authorization?return_to=%2Faccount%2Fsecurity',
    )
  await expect.element(screen.getByRole('button', { name: 'Continue' })).not.toBeInTheDocument()
})
