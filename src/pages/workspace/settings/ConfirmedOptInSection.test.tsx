import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type {
  SiteConfirmationEmail,
  SiteConfirmedOptInResource,
  SiteSetConfirmedOptInInput,
  SiteWorkspaceResource,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteWorkspacesListMockHandler,
  getSiteWorkspacesGetConfirmedOptInMockHandler,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import {
  getSiteWorkspacesGetConfirmedOptInUrl,
  getSiteWorkspacesSetConfirmedOptInUrl,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { workspace as workspacePayload } from '../../../test/payloads.ts'
import { recording } from '../../../test/recording.ts'
import type { Screen } from '../../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { revisioned } from '../../../test/revisioned.ts'
import { settingOf } from '../../../test/settings.ts'
import { siteRefusal } from '../../../test/siteRefusal.ts'
import { worker } from '../../../test/worker.ts'
import { ConfirmedOptInSection } from './ConfirmedOptInSection.tsx'

const workspace = (over: Partial<SiteWorkspaceResource> = {}): SiteWorkspaceResource =>
  workspacePayload({
    id: '1',
    collectKey: 'ck',
    revision: 3,
    postalAddress: null,
    permissions: ['workspace:update'],
    role: 'admin',
    ...over,
  })

const email = (over: Partial<SiteConfirmationEmail> = {}): SiteConfirmationEmail => ({
  fromEmail: '',
  fromName: '',
  subject: '',
  intro: '',
  buttonLabel: '',
  closing: '',
  defaults: {
    fromName: 'Acme',
    subject: 'Confirm your subscription to Acme',
    intro: 'You asked to receive email from Acme.',
    buttonLabel: 'Confirm my address',
    closing: 'If you did not ask for this, ignore this email.',
  },
  ...over,
})

// The confirmed opt-in singleton the form reads and saves.
const optIn = (over: Partial<SiteConfirmedOptInResource> = {}): SiteConfirmedOptInResource => ({
  enabled: false,
  consentStatementRequiredWithoutConfirmedOptIn: false,
  confirmationEmail: email(),
  revision: 3,
  ...over,
})

// The confirmation email on the page: its label over what it sends.
const emailSetting = (screen: Screen) => settingOf(screen, 'Confirmation email')

test('confirmed opt-in cannot be turned on before the confirmation email is set up', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace()]),
    getSiteWorkspacesGetConfirmedOptInMockHandler(optIn()),
  )

  const { screen } = await renderWithRouter(<ConfirmedOptInSection workspace={workspace()} />)

  const toggle = screen.getByRole('switch', { name: 'Require confirmed opt-in' })
  await expect.element(toggle).toBeDisabled()
  await expect
    .element(toggle)
    .toHaveAccessibleDescription('Set up the confirmation email above to turn this on')
  await expect.element(emailSetting(screen).getByText('-')).toBeInTheDocument()
  await expect.element(screen.getByRole('textbox')).not.toBeInTheDocument()
})

// The form edits the email as read (ADR 0206): a blank name, subject or other text is sent blank and
// goes out as its default, which its placeholder and the page show.
test('an admin sets up the confirmation email in its modal', async () => {
  const stored = revisioned(optIn())
  const sent: SiteSetConfirmedOptInInput[] = []
  worker.use(
    getSiteWorkspacesListMockHandler([workspace()]),
    http.get<{ workspaceId: string }>(getSiteWorkspacesGetConfirmedOptInUrl(':workspaceId'), () =>
      HttpResponse.json(stored.current),
    ),
    http.put<{ workspaceId: string }, SiteSetConfirmedOptInInput>(
      getSiteWorkspacesSetConfirmedOptInUrl(':workspaceId'),
      async ({ request }) => {
        const body = await request.json()
        sent.push(body)
        return stored.write((current) => ({
          confirmationEmail: {
            ...current.confirmationEmail,
            ...body.confirmationEmail,
            defaults: current.confirmationEmail.defaults,
          },
        }))
      },
    ),
  )

  const { screen } = await renderWithRouter(<ConfirmedOptInSection workspace={workspace()} />)

  const pencil = screen.getByRole('button', { name: 'Edit confirmation email' })
  await pencil.click()
  const dialog = screen.getByRole('dialog', { name: 'Confirmation email' })
  await expect
    .element(dialog.getByPlaceholder('Confirm your subscription to Acme'))
    .toBeInTheDocument()
  await expectAccessible()
  await expect
    .element(dialog.getByLabelText('Closing line'))
    .toHaveAttribute('placeholder', 'If you did not ask for this, ignore this email.')
  await dialog.getByLabelText(/^From address/).fill('hello@mail.acme.com')
  await dialog.getByLabelText('Button label').fill('Yes, subscribe me')
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect.element(dialog).not.toBeInTheDocument()
  await expect.element(pencil).toHaveFocus()
  await expect
    .element(emailSetting(screen).getByText('Acme <hello@mail.acme.com>'))
    .toBeInTheDocument()
  await expect
    .element(emailSetting(screen).getByText('Confirm your subscription to Acme'))
    .toBeInTheDocument()
  await expect.element(emailSetting(screen).getByText('Yes, subscribe me')).toBeInTheDocument()
  await expect
    .element(emailSetting(screen).getByText('If you did not ask for this, ignore this email.'))
    .toBeInTheDocument()
  expect(sent).toEqual([
    {
      enabled: false,
      confirmationEmail: expect.objectContaining({
        fromEmail: 'hello@mail.acme.com',
        fromName: '',
        buttonLabel: 'Yes, subscribe me',
        closing: '',
      }),
    },
  ])
})

test('a From the server refuses shows under it and keeps the modal open', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace()]),
    getSiteWorkspacesGetConfirmedOptInMockHandler(optIn()),
    http.put<{ workspaceId: string }, SiteSetConfirmedOptInInput>(
      getSiteWorkspacesSetConfirmedOptInUrl(':workspaceId'),
      () =>
        siteRefusal(400, { fields: { fromEmail: 'Use an address on a verified sending domain' } }),
    ),
  )

  const { screen } = await renderWithRouter(<ConfirmedOptInSection workspace={workspace()} />)

  await screen.getByRole('button', { name: 'Edit confirmation email' }).click()
  const dialog = screen.getByRole('dialog')
  const from = dialog.getByLabelText(/^From address/)
  await from.fill('hello@elsewhere.test')
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect
    .element(from)
    .toHaveAccessibleDescription(/Use an address on a verified sending domain/)
  await expect.element(dialog).toBeInTheDocument()
})

test('turning confirmed opt-in on asks the person to affirm the list consented', async () => {
  const sent: SiteSetConfirmedOptInInput[] = []
  worker.use(
    getSiteWorkspacesListMockHandler([workspace()]),
    getSiteWorkspacesGetConfirmedOptInMockHandler(
      optIn({ confirmationEmail: email({ fromEmail: 'hello@mail.acme.com' }) }),
    ),
    http.put<{ workspaceId: string }, SiteSetConfirmedOptInInput>(
      getSiteWorkspacesSetConfirmedOptInUrl(':workspaceId'),
      recording(sent, optIn({ enabled: true })),
    ),
  )

  const { screen } = await renderWithRouter(<ConfirmedOptInSection workspace={workspace()} />)

  await screen.getByRole('switch', { name: 'Require confirmed opt-in' }).click()
  await expect
    .element(screen.getByText(/every address you can email now agreed to receive your email/))
    .toBeInTheDocument()
  expect(sent).toEqual([])
  await expectAccessible()
  await screen.getByRole('button', { name: 'Turn on' }).click()

  await expect.poll(() => sent).toEqual([{ enabled: true }])
})

test('turning confirmed opt-in off asks for the Consent statement in the same dialog when it is needed', async () => {
  const sent: SiteSetConfirmedOptInInput[] = []
  const on = workspace({ requireConfirmedOptIn: true })
  worker.use(
    getSiteWorkspacesListMockHandler([on]),
    getSiteWorkspacesGetConfirmedOptInMockHandler(
      optIn({
        enabled: true,
        consentStatementRequiredWithoutConfirmedOptIn: true,
        confirmationEmail: email({ fromEmail: 'hello@mail.acme.com' }),
      }),
    ),
    http.put<{ workspaceId: string }, SiteSetConfirmedOptInInput>(
      getSiteWorkspacesSetConfirmedOptInUrl(':workspaceId'),
      recording(sent, optIn()),
    ),
  )

  const { screen } = await renderWithRouter(<ConfirmedOptInSection workspace={on} />)

  await screen.getByRole('switch', { name: 'Require confirmed opt-in' }).click()
  await expect.element(screen.getByText(/By turning it off you state it/)).toBeInTheDocument()
  expect(sent).toEqual([])
  await expectAccessible()
  await screen.getByRole('button', { name: 'Turn off and state' }).click()

  await expect.poll(() => sent).toEqual([{ enabled: false, statesConsent: true }])
})

test('turning confirmed opt-in off asks for nothing when no statement is needed', async () => {
  const sent: SiteSetConfirmedOptInInput[] = []
  const on = workspace({ requireConfirmedOptIn: true })
  worker.use(
    getSiteWorkspacesListMockHandler([on]),
    getSiteWorkspacesGetConfirmedOptInMockHandler(
      optIn({
        enabled: true,
        confirmationEmail: email({ fromEmail: 'hello@mail.acme.com' }),
      }),
    ),
    http.put<{ workspaceId: string }, SiteSetConfirmedOptInInput>(
      getSiteWorkspacesSetConfirmedOptInUrl(':workspaceId'),
      recording(sent, optIn()),
    ),
  )

  const { screen } = await renderWithRouter(<ConfirmedOptInSection workspace={on} />)

  await screen.getByRole('switch', { name: 'Require confirmed opt-in' }).click()

  await expect.poll(() => sent).toEqual([{ enabled: false }])
})

test('a member sees whether confirmed opt-in is on and cannot change it', async () => {
  worker.use(getSiteWorkspacesListMockHandler([workspace()]))

  const { screen } = await renderWithRouter(
    <ConfirmedOptInSection
      workspace={workspace({ permissions: [], role: 'member', requireConfirmedOptIn: true })}
    />,
  )

  await expect
    .element(screen.getByText('On: email reaches an address only once it confirms'))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('switch', { name: 'Require confirmed opt-in' }))
    .not.toBeInTheDocument()
})
