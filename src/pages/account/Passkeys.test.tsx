import type { AuthenticationResponseJSON, RegistrationResponseJSON } from '@simplewebauthn/browser'
import { http, HttpResponse } from 'msw'
import type { PathParams } from 'msw'
import { expect, test, vi } from 'vitest'

import type {
  SitePasskeyList,
  SitePasskeyRegistrationInput,
  SitePasskeyCheckInput,
  SitePasskeyRemoveInput,
} from '../../generated/site-orval/models.ts'
import { getSiteAuthSignInProvidersListMockHandler } from '../../generated/site-orval/site-auth/site-auth.msw.ts'
import {
  getSitePasskeysListMockHandler,
  getSitePasskeysChallengeCreateMockHandler,
  getSitePasskeysCheckChallengeCreateMockHandler,
} from '../../generated/site-orval/site-passkeys/site-passkeys.msw.ts'
import {
  getSitePasskeysCreateUrl,
  getSitePasskeysChallengeCreateUrl,
  getSitePasskeysListUrl,
  getSitePasskeysChecksCreateUrl,
  getSitePasskeysRemoveUrl,
} from '../../generated/site-orval/site-passkeys/site-passkeys.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { testId } from '../../test/payloads.ts'
import { idle } from '../../test/queryClients.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { worker } from '../../test/worker.ts'
import { Passkeys } from './Passkeys.tsx'

const registration = vi.hoisted(() => ({
  start: vi.fn<() => Promise<RegistrationResponseJSON>>(),
  check: vi.fn<(args: unknown) => Promise<AuthenticationResponseJSON>>(),
}))
vi.mock('@simplewebauthn/browser', () => ({
  startRegistration: registration.start,
  startAuthentication: registration.check,
}))

const LAPTOP = { id: testId(1), name: 'My laptop', createdAt: '2026-01-01T12:00:00Z' }
const OPTIONS = {
  rp: { id: 'sphericon.test', name: 'sphericon' },
  user: { id: 'AQ', name: 'pat@passkey.test', displayName: 'Pat' },
  challenge: 'Y2hhbGxlbmdl',
  pubKeyCredParams: [{ type: 'public-key' as const, alg: -7 }],
}
const ATTESTATION: RegistrationResponseJSON = {
  id: 'abc',
  rawId: 'abc',
  type: 'public-key',
  clientExtensionResults: {},
  response: { clientDataJSON: 'e30', attestationObject: 'e30' },
}

// serve answers with no Passkeys for a User with a password, unless overridden.
function serve(over: Partial<SitePasskeyList> = {}) {
  worker.use(
    getSitePasskeysListMockHandler({
      items: [],
      available: true,
      passwordSet: true,
      identityProofFresh: false,
      ...over,
    }),
    getSiteAuthSignInProvidersListMockHandler({ items: [], signUpOpen: true }),
  )
}

test('adding a Passkey passes the options to the authenticator and finishes with the password', async () => {
  serve()
  registration.start.mockResolvedValue(ATTESTATION)
  const finished: unknown[] = []
  worker.use(
    getSitePasskeysChallengeCreateMockHandler({ options: OPTIONS }),
    http.post<PathParams, SitePasskeyRegistrationInput>(
      getSitePasskeysCreateUrl(),
      recording(finished, LAPTOP),
    ),
  )
  const { screen } = await renderWithRouter(<Passkeys />)

  await screen.getByRole('button', { name: 'Add passkey' }).click()
  await screen.getByLabelText(/^Name this passkey/).fill('My laptop')
  await screen.getByLabelText(/^Current password/).fill('secret-password')
  await screen.getByRole('button', { name: 'Continue' }).click()

  await expect
    .poll(() => finished)
    .toEqual([{ name: 'My laptop', credential: ATTESTATION, currentPassword: 'secret-password' }])
  expect(registration.start).toHaveBeenCalledWith({ optionsJSON: OPTIONS })
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
})

test('a blank name, or one of spaces, starts no registration', async () => {
  serve()
  const begun: unknown[] = []
  worker.use(
    http.post(getSitePasskeysChallengeCreateUrl(), () => {
      begun.push('begin')
      return HttpResponse.json({ options: OPTIONS })
    }),
  )
  const { screen } = await renderWithRouter(<Passkeys />)

  await screen.getByRole('button', { name: 'Add passkey' }).click()
  await screen.getByLabelText(/^Current password/).fill('secret-password')
  await screen.getByRole('button', { name: 'Continue' }).click()
  await expect
    .element(screen.getByLabelText(/^Name this passkey/))
    .toHaveAccessibleDescription('This field is required')

  // The server trims the name: spaces alone are no name either.
  await screen.getByLabelText(/^Name this passkey/).fill('   ')
  await screen.getByRole('button', { name: 'Continue' }).click()
  await expect
    .element(screen.getByLabelText(/^Name this passkey/))
    .toHaveAccessibleDescription('This field is required')
  expect(begun).toEqual([])
  expect(registration.start).not.toHaveBeenCalled()
})

test('a blank password of a User who has one starts no registration', async () => {
  serve()
  const { screen } = await renderWithRouter(<Passkeys />)

  await screen.getByRole('button', { name: 'Add passkey' }).click()
  await screen.getByLabelText(/^Name this passkey/).fill('Laptop')
  await screen.getByRole('button', { name: 'Continue' }).click()

  await expect
    .element(screen.getByLabelText(/^Current password/))
    .toHaveAccessibleDescription('This field is required')
  expect(registration.start).not.toHaveBeenCalled()
})

test('a User with no password adds one after a fresh provider login, with no password field', async () => {
  serve({ passwordSet: false, identityProofFresh: true })
  registration.start.mockResolvedValue(ATTESTATION)
  const finished: unknown[] = []
  worker.use(
    getSitePasskeysChallengeCreateMockHandler({ options: OPTIONS }),
    http.post<PathParams, SitePasskeyRegistrationInput>(
      getSitePasskeysCreateUrl(),
      recording(finished, LAPTOP),
    ),
  )
  const { screen } = await renderWithRouter(<Passkeys />)

  await screen.getByRole('button', { name: 'Add passkey' }).click()
  await screen.getByLabelText(/^Name this passkey/).fill('My laptop')
  await screen.getByRole('button', { name: 'Continue' }).click()

  // A User with no password sends the password blank, which the server reads as none.
  await expect
    .poll(() => finished)
    .toEqual([{ name: 'My laptop', currentPassword: '', credential: ATTESTATION }])
})

const REQUEST_OPTIONS = { challenge: 'Y2hhbGxlbmdl', rpId: 'sphericon.test' }
const ASSERTION: AuthenticationResponseJSON = {
  id: 'abc',
  rawId: 'abc',
  type: 'public-key',
  clientExtensionResults: {},
  response: { clientDataJSON: 'e30', authenticatorData: 'e30', signature: 'c2ln' },
}

test('a User with no password and a Passkey proves it with a Passkey check', async () => {
  let fresh = false
  worker.use(
    http.get(getSitePasskeysListUrl(), () =>
      HttpResponse.json({
        items: [LAPTOP],
        available: true,
        passwordSet: false,
        identityProofFresh: fresh,
      }),
    ),
    getSiteAuthSignInProvidersListMockHandler({ items: [], signUpOpen: true }),
  )
  registration.check.mockResolvedValue(ASSERTION)
  const finished: unknown[] = []
  worker.use(
    getSitePasskeysCheckChallengeCreateMockHandler({ options: REQUEST_OPTIONS }),
    http.post<PathParams, SitePasskeyCheckInput>(
      getSitePasskeysChecksCreateUrl(),
      async ({ request }) => {
        finished.push(await request.json())
        fresh = true
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )
  const { screen } = await renderWithRouter(<Passkeys />)

  await screen.getByRole('button', { name: 'Add passkey' }).click()
  await screen.getByRole('button', { name: 'Verify with a passkey' }).click()

  await expect.poll(() => finished).toEqual([{ credential: ASSERTION }])
  expect(registration.check).toHaveBeenCalledWith({ optionsJSON: REQUEST_OPTIONS })
  await expect.element(screen.getByLabelText(/^Name this passkey/)).toBeVisible()
})

test('a registration the person cancels in the browser prompt is not reported', async () => {
  serve()
  registration.start.mockRejectedValue(new DOMException('dismissed', 'NotAllowedError'))
  worker.use(getSitePasskeysChallengeCreateMockHandler({ options: OPTIONS }))
  const { screen } = await renderWithRouter(<Passkeys />)

  await screen.getByRole('button', { name: 'Add passkey' }).click()
  await screen.getByLabelText(/^Name this passkey/).fill('My laptop')
  await screen.getByLabelText(/^Current password/).fill('secret-password')
  await screen.getByRole('button', { name: 'Continue' }).click()

  await expect.poll(() => registration.start).toHaveBeenCalled()
  await expect.element(screen.getByRole('button', { name: 'Continue' })).toBeEnabled()
  await expect.element(screen.getByText('Could not add the passkey')).not.toBeInTheDocument()
})

test('removing a Passkey asks for the password', async () => {
  serve({ items: [LAPTOP] })
  const removed: unknown[] = []
  worker.use(
    http.delete<{ passkeyId: string }, SitePasskeyRemoveInput>(
      getSitePasskeysRemoveUrl(':passkeyId'),
      async ({ request, params }) => {
        removed.push({ id: params.passkeyId, body: await request.json() })
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )
  const { screen } = await renderWithRouter(<Passkeys />)

  await screen.getByRole('button', { name: 'Remove' }).click()
  await expect
    .element(
      screen
        .getByRole('dialog', { name: 'Remove passkey' })
        .getByText(LAPTOP.name, { exact: true }),
    )
    .toBeVisible()
  await screen.getByLabelText(/^Current password/).fill('secret-password')
  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Remove' }).click()

  await expect
    .poll(() => removed)
    .toEqual([{ id: testId(1), body: { currentPassword: 'secret-password' } }])
})

test('an Instance without a host name shows no Passkeys', async () => {
  serve({ available: false })
  const { screen } = await renderWithRouter(<Passkeys />)
  await idle()

  await expect.element(screen.getByText('Passkeys')).not.toBeInTheDocument()
})
