import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type {
  SiteConfirmationEmail,
  SiteUpdateConfirmationEmailInput,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteWorkspacesGetConfirmationEmailUrl,
  getSiteWorkspacesSetConfirmationEmailUrl,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { revisioned } from '../../../test/revisioned.ts'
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

// The form edits the email as read (ADR 0206): a blank name, subject or other text is sent blank and
// goes out as its default.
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

  await screen.getByRole('button', { name: 'Edit confirmation email' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Confirmation email' })
  await expect.element(dialog.getByLabelText('Closing line')).toBeVisible()
  await expectAccessible()
  await dialog.getByLabelText(/^From address/).fill('hello@mail.acme.com')
  await dialog.getByLabelText('Button label').fill('Yes, subscribe me')
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect.element(dialog).not.toBeInTheDocument()
  expect(sent).toEqual([
    expect.objectContaining({
      fromEmail: 'hello@mail.acme.com',
      fromName: '',
      buttonLabel: 'Yes, subscribe me',
      closing: '',
    }),
  ])
})
