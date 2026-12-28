import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test, vi } from 'vitest'

import { OrganizationRole } from '../../generated/site-orval/models.ts'
import type { SiteUserOrganization } from '../../generated/site-orval/models.ts'
import { getSiteOrganizationsListHoldsMockHandler } from '../../generated/site-orval/site-organizations/site-organizations.msw.ts'
import { getSiteOrganizationsCreateAccountLinkTokenUrl } from '../../generated/site-orval/site-organizations/site-organizations.ts'
import { getSiteUserGetMeMockHandler } from '../../generated/site-orval/site-user/site-user.msw.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { siteUser } from '../../test/payloads.ts'
import { appShell, renderApp } from '../../test/renderWithRouter.tsx'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'

const BILLING = '/organizations/10/billing'

const withRole = (over: Partial<SiteUserOrganization>) =>
  getSiteUserGetMeMockHandler(
    siteUser({
      organizations: [
        {
          id: '10',
          name: 'Acme Group',
          role: 'owner',
          accountLinkAvailable: true,
          deletionAvailable: false,
          ...over,
        },
      ],
    }),
  )

beforeEach(() => {
  worker.use(...appShell(), withRole({}))
})

test.for(Object.values(OrganizationRole))(
  'opens the external page with a fresh token for the role %s',
  async (role) => {
    const asked: string[] = []
    worker.use(
      withRole({ role }),
      http.post<{ organizationId: string }>(
        getSiteOrganizationsCreateAccountLinkTokenUrl(':organizationId'),
        ({ params }) => {
          asked.push(params.organizationId)
          return HttpResponse.json({
            url: 'https://accounts.example.test/open',
            token: `signed.jwt.${asked.length}`,
            expiresAt: '2026-05-01T12:02:00Z',
          })
        },
      ),
    )
    const open = vi.spyOn(window, 'open').mockReturnValue(null)
    const { screen } = await renderApp(BILLING)

    await expect.element(screen.getByRole('heading', { name: 'Billing' })).toBeVisible()
    await expectAccessible()
    await screen.getByRole('button', { name: /^Open billing page/ }).click()
    await expect
      .poll(() => open.mock.calls)
      .toEqual([['https://accounts.example.test/open?token=signed.jwt.1', '_blank', 'noopener']])
    await screen.getByRole('button', { name: /^Open billing page/ }).click()

    await expect
      .poll(() => open.mock.calls)
      .toEqual([
        ['https://accounts.example.test/open?token=signed.jwt.1', '_blank', 'noopener'],
        ['https://accounts.example.test/open?token=signed.jwt.2', '_blank', 'noopener'],
      ])
    expect(asked).toEqual(['10', '10'])
  },
)

test('a refused token says why and opens nothing', async () => {
  worker.use(
    http.post(getSiteOrganizationsCreateAccountLinkTokenUrl(':organizationId'), () =>
      siteRefusal(404, { fields: {}, form: 'account link is not configured' }),
    ),
  )
  const open = vi.spyOn(window, 'open').mockReturnValue(null)
  const { screen } = await renderApp(BILLING)
  await screen.getByRole('button', { name: /^Open billing page/ }).click()

  await expect.element(screen.getByText('Could not open the billing page')).toBeVisible()
  expect(open).not.toHaveBeenCalled()
})

test('the sidebar of a Billing member holds Billing and no other page of the Organization', async () => {
  worker.use(withRole({ role: 'billing_member' }))
  const { screen } = await renderApp(BILLING)
  const sidebar = screen.getByRole('navigation').filter({ hasText: 'Dashboard' })

  await expect.element(sidebar.getByRole('link', { name: 'Billing' })).toBeVisible()
  await expect.element(sidebar.getByRole('link', { name: 'General' })).not.toBeInTheDocument()
})

test('there is no page and no link where no Account link is configured', async () => {
  worker.use(withRole({ accountLinkAvailable: false, deletionAvailable: false }))
  const { screen } = await renderApp(BILLING)

  await expect.element(screen.getByRole('heading', { name: 'Page not found' })).toBeVisible()
})

test('the page is not found for a user with no role in the organization', async () => {
  worker.use(getSiteUserGetMeMockHandler(siteUser()))
  const { screen } = await renderApp(BILLING)

  await expect.element(screen.getByRole('heading', { name: 'Page not found' })).toBeVisible()
})

test("shows the organization's hold with its link over the organization's pages", async () => {
  worker.use(
    withRole({ role: 'billing_member' }),
    getSiteOrganizationsListHoldsMockHandler([
      {
        id: '1',
        key: 'review',
        reasonCode: 'review',
        message: 'The organization is paused.',
        since: '2026-02-01T00:00:00Z',
        actionUrl: 'https://account.example.test/resolve',
      },
    ]),
  )
  const { screen } = await renderApp(BILLING)

  await expect.element(screen.getByText('The organization is paused.')).toBeVisible()
  await expect
    .element(screen.getByRole('link', { name: 'Resolve' }))
    .toHaveAttribute('href', 'https://account.example.test/resolve')
})
