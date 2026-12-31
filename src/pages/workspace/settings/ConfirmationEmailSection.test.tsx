import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type {
  SiteConfirmationEmail,
  SiteUpdateConfirmationEmailInput,
} from '../../../generated/site-orval/models.ts'
import { getSiteWorkspacesGetConfirmationEmailMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import {
  getSiteWorkspacesGetConfirmationEmailUrl,
  getSiteWorkspacesSetConfirmationEmailUrl,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import type { Screen } from '../../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { revisioned } from '../../../test/revisioned.ts'
import { settingOf } from '../../../test/settings.ts'
import { siteRefusal } from '../../../test/siteRefusal.ts'
import { worker } from '../../../test/worker.ts'
import { ConfirmationEmailSection } from './ConfirmationEmailSection.tsx'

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
  revision: 3,
  ...over,
})

// The confirmation email on the page: its label over what it sends.
const emailSetting = (screen: Screen) => settingOf(screen, 'Confirmation email')

// The form edits the email as read (ADR 0206): a blank name, subject or other text is sent blank and
// goes out as its default, which its placeholder and the page show.
test('an admin sets up the confirmation email in its modal', async () => {
  const stored = revisioned(email())
  const sent: SiteUpdateConfirmationEmailInput[] = []
  worker.use(
    http.get<{ workspaceId: string }>(
      getSiteWorkspacesGetConfirmationEmailUrl(':workspaceId'),
      () => HttpResponse.json(stored.current),
    ),
    http.put<{ workspaceId: string }, SiteUpdateConfirmationEmailInput>(
      getSiteWorkspacesSetConfirmationEmailUrl(':workspaceId'),
      async ({ request }) => {
        const body = await request.json()
        sent.push(body)
        return stored.write((current) => ({
          ...body,
          defaults: current.defaults,
          revision: current.revision,
        }))
      },
    ),
  )

  const { screen } = await renderWithRouter(<ConfirmationEmailSection workspaceId="1" />)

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
    expect.objectContaining({
      fromEmail: 'hello@mail.acme.com',
      fromName: '',
      buttonLabel: 'Yes, subscribe me',
      closing: '',
    }),
  ])
})

test('a From the server refuses shows under it and keeps the modal open', async () => {
  worker.use(
    getSiteWorkspacesGetConfirmationEmailMockHandler(email()),
    http.put<{ workspaceId: string }, SiteUpdateConfirmationEmailInput>(
      getSiteWorkspacesSetConfirmationEmailUrl(':workspaceId'),
      () =>
        siteRefusal(400, { fields: { fromEmail: 'Use an address on a verified sending domain' } }),
    ),
  )

  const { screen } = await renderWithRouter(<ConfirmationEmailSection workspaceId="1" />)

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
