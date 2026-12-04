import { expect, test } from 'vitest'

import {
  handleSiteWorkspacesGetConfirmationEmail,
  handleSiteWorkspacesList,
  handleSiteWorkspacesSetConfirmedOptIn,
  handleSiteWorkspacesUpdateConfirmationEmail,
} from '../../../generated/site/msw.gen.ts'
import type {
  SiteConfirmationEmailResource,
  SiteSetConfirmedOptInInput,
  SiteUpdateConfirmationEmailInput,
  SiteWorkspaceResource,
} from '../../../generated/site/types.gen.ts'
import { workspace as workspacePayload } from '../../../test/payloads.ts'
import { problem } from '../../../test/problem.ts'
import { recording } from '../../../test/recording.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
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

const email = (
  over: Partial<SiteConfirmationEmailResource> = {},
): SiteConfirmationEmailResource => ({
  fromEmail: '',
  fromName: '',
  subject: '',
  intro: '',
  defaults: {
    fromName: 'Acme',
    subject: 'Confirm your subscription to Acme',
    intro: 'You asked to receive email from Acme.',
  },
  revision: 3,
  ...over,
})

test('confirmed opt-in cannot be turned on before the confirmation email is set up', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [workspace()] }),
    handleSiteWorkspacesGetConfirmationEmail({ body: email() }),
  )

  const { screen } = await renderWithRouter(<ConfirmedOptInSection workspace={workspace()} />)

  await expect
    .element(screen.getByRole('switch', { name: 'Require confirmed opt-in' }))
    .toBeDisabled()
  await expect
    .element(screen.getByText('Set up the confirmation email below before turning this on'))
    .toBeInTheDocument()
  await expect
    .element(screen.getByPlaceholder('Confirm your subscription to Acme'))
    .toBeInTheDocument()
})

// The form edits the email as read (ADR 0206): a blank name, subject or intro is sent blank and
// goes out as its default, which its placeholder shows.
test('an admin sets up the confirmation email', async () => {
  const sent: SiteUpdateConfirmationEmailInput[] = []
  worker.use(
    handleSiteWorkspacesList({ body: [workspace()] }),
    handleSiteWorkspacesGetConfirmationEmail({ body: email() }),
    handleSiteWorkspacesUpdateConfirmationEmail(
      recording(sent, email({ fromEmail: 'hello@mail.acme.com' })),
    ),
  )

  const { screen } = await renderWithRouter(<ConfirmedOptInSection workspace={workspace()} />)

  await screen.getByLabelText(/^From address/).fill('hello@mail.acme.com')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => sent)
    .toEqual([expect.objectContaining({ fromEmail: 'hello@mail.acme.com', fromName: '' })])
})

test('a From the server refuses shows under it', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [workspace()] }),
    handleSiteWorkspacesGetConfirmationEmail({ body: email() }),
    handleSiteWorkspacesUpdateConfirmationEmail(() =>
      problem(422, {
        title: 'Validation failed',
        errors: { fromEmail: ['Use an address on a verified sending domain'] },
      }),
    ),
  )

  const { screen } = await renderWithRouter(<ConfirmedOptInSection workspace={workspace()} />)

  const from = screen.getByLabelText(/^From address/)
  await from.fill('hello@elsewhere.test')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .element(from)
    .toHaveAccessibleDescription(/Use an address on a verified sending domain/)
})

test('turning confirmed opt-in on asks the person to affirm the list consented', async () => {
  const sent: SiteSetConfirmedOptInInput[] = []
  worker.use(
    handleSiteWorkspacesList({ body: [workspace()] }),
    handleSiteWorkspacesGetConfirmationEmail({ body: email({ fromEmail: 'hello@mail.acme.com' }) }),
    handleSiteWorkspacesSetConfirmedOptIn(
      recording(sent, workspace({ requireConfirmedOptIn: true })),
    ),
  )

  const { screen } = await renderWithRouter(<ConfirmedOptInSection workspace={workspace()} />)

  await screen.getByRole('switch', { name: 'Require confirmed opt-in' }).click()
  await expect
    .element(screen.getByText(/every address you can email now agreed to receive your email/))
    .toBeInTheDocument()
  expect(sent).toEqual([])
  await screen.getByRole('button', { name: 'Turn on' }).click()

  await expect.poll(() => sent).toEqual([{ revision: 3, enabled: true }])
})

test('a member sees whether confirmed opt-in is on and cannot change it', async () => {
  worker.use(handleSiteWorkspacesList({ body: [workspace()] }))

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
