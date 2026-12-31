import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type { SiteSetVerifiedAddressRuleInput } from '../../../generated/site-orval/models.ts'
import { getSiteWorkspacesGetVerifiedAddressRuleMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import {
  getSiteWorkspacesGetVerifiedAddressRuleUrl,
  getSiteWorkspacesSetVerifiedAddressRuleUrl,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { workspace } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { revisioned } from '../../../test/revisioned.ts'
import { siteRefusal } from '../../../test/siteRefusal.ts'
import { worker } from '../../../test/worker.ts'
import { VerifiedAddressSection } from './VerifiedAddressSection.tsx'

const SWITCH = 'Send marketing email only to verified addresses'
const admin = workspace({ id: '1', permissions: ['workspace:update'], role: 'admin' })

test.each([
  {
    turned: 'on',
    before: false,
    says: /Turning this on does not verify anyone/,
    confirm: 'Turn on',
  },
  {
    turned: 'off',
    before: true,
    says: /even those your server marked as not verified/,
    confirm: 'Turn off',
  },
])(
  'an admin turns the rule $turned after reading whom it changes',
  async ({ before, says, confirm }) => {
    const stored = revisioned({ requireVerifiedAddress: before, revision: 3 })
    const sent: SiteSetVerifiedAddressRuleInput[] = []
    worker.use(
      http.get(getSiteWorkspacesGetVerifiedAddressRuleUrl(':workspaceId'), () =>
        HttpResponse.json(stored.current),
      ),
      http.put<{ workspaceId: string }, SiteSetVerifiedAddressRuleInput>(
        getSiteWorkspacesSetVerifiedAddressRuleUrl(':workspaceId'),
        async ({ request }) => {
          const body = await request.json()
          sent.push(body)
          return stored.write((current) => ({
            ...current,
            requireVerifiedAddress: body.requireVerifiedAddress,
          }))
        },
      ),
    )

    const { screen } = await renderWithRouter(<VerifiedAddressSection workspace={admin} />)

    const toggle = screen.getByRole('switch', { name: SWITCH })
    await toggle.click()
    await expect.element(screen.getByText(says)).toBeInTheDocument()
    expect(sent).toEqual([])
    await expectAccessible()
    await screen.getByRole('button', { name: confirm }).click()

    await expect.poll(() => sent).toEqual([{ requireVerifiedAddress: !before }])
    await expect.poll(() => toggle.element()).toHaveProperty('checked', !before)
  },
)

test('a rule refused over a live form links to the confirmation email and stays off', async () => {
  worker.use(
    getSiteWorkspacesGetVerifiedAddressRuleMockHandler({
      requireVerifiedAddress: false,
      revision: 1,
    }),
    http.put(getSiteWorkspacesSetVerifiedAddressRuleUrl(':workspaceId'), () =>
      siteRefusal(409, {
        fields: {},
        form: 'a live on-site form asks for an email (Newsletter)',
        code: 'confirmation_email_required',
      }),
    ),
  )
  const { screen, router } = await renderWithRouter(<VerifiedAddressSection workspace={admin} />)

  const toggle = screen.getByRole('switch', { name: SWITCH })
  await toggle.click()
  await screen.getByRole('button', { name: 'Turn on' }).click()

  await expect.element(screen.getByText(/asks for an email \(Newsletter\)/)).toBeInTheDocument()
  await expect.element(toggle).not.toBeChecked()
  await expectAccessible()
  await screen.getByRole('button', { name: 'Set up the confirmation email' }).click()
  await expect.poll(() => router.state.location.hash).toBe('confirmation-email')
})

test('a member sees whether the rule is on and cannot change it', async () => {
  worker.use(
    getSiteWorkspacesGetVerifiedAddressRuleMockHandler({
      requireVerifiedAddress: true,
      revision: 1,
    }),
  )

  const { screen } = await renderWithRouter(
    <VerifiedAddressSection workspace={workspace({ id: '1', permissions: [], role: 'member' })} />,
  )

  await expect
    .element(screen.getByText('On: marketing email goes only to verified addresses'))
    .toBeInTheDocument()
  await expect.element(screen.getByRole('switch', { name: SWITCH })).not.toBeInTheDocument()
})
