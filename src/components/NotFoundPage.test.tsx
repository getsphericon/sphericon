import { beforeEach, expect, test } from 'vitest'
import { page } from 'vitest/browser'

import { getSiteUserGetMeMockHandler } from '../generated/site-orval/site-user/site-user.msw.ts'
import {
  getStaffInstanceGetLicenseMockHandler,
  getStaffInstanceGetStateMockHandler,
} from '../generated/staff-orval/staffmember-instance/staffmember-instance.msw.ts'
import { getStaffSignUpItemsListMockHandler } from '../generated/staff-orval/staffmember-signup-items/staffmember-signup-items.msw.ts'
import { staffLicense, testId } from '../test/payloads.ts'
import { appShell, renderApp } from '../test/renderWithRouter.tsx'
import { signedInStaff } from '../test/staffSession.ts'
import { worker } from '../test/worker.ts'

beforeEach(async () => {
  // Wide enough for the sidebar to be on screen.
  await page.viewport(1280, 800)
  worker.use(
    ...appShell(),
    getSiteUserGetMeMockHandler({
      id: testId(1),
      name: 'Test User',
      email: 'user@example.test',
      emailVerified: true,
      timezone: null,
      regionalFormat: null,
      signupSurveyDue: false,
      organizations: [
        {
          id: '10',
          name: 'Acme',
          role: 'owner',
          accountLinkAvailable: true,
          deletionAvailable: false,
        },
      ],
      createdAt: '2026-01-01T00:00:00Z',
    }),
    signedInStaff(),
    getStaffInstanceGetLicenseMockHandler(staffLicense({ features: [] })),
    // What the Staff console's shell reads for its notices.
    getStaffInstanceGetStateMockHandler(),
    getStaffSignUpItemsListMockHandler({ items: [] }),
  )
})

const textsOf = (elements: (HTMLElement | SVGElement)[]) =>
  elements.map((element) => element.textContent)

// Every list with dialogs of its own, by an unknown address under one of them: the page alone, in
// the menu of where the address is, with no list behind it and no second trail.
test.each([
  ['/workspaces/101/contacts/new/x', 'Settings'],
  ['/workspaces/101/broadcasts/new/x', 'Settings'],
  ['/workspaces/101/automations/new/x', 'Settings'],
  ['/workspaces/101/onsite-forms/new/x', 'Settings'],
  ['/workspaces/101/suppressions/new/x', 'Settings'],
  ['/workspaces/101/analytics/results/new/x', 'Settings'],
  ['/workspaces/101/settings/data-sources/platforms/x', 'Back to workspace'],
  ['/workspaces/101/settings/data-sources/new/x', 'Back to workspace'],
  ['/workspaces/101/settings/integrations/catalog/x', 'Back to workspace'],
  ['/workspaces/101/settings/integrations/segment/inputs/new/x', 'Back to workspace'],
  ['/workspaces/101/settings/integrations/segment/connections/new/x', 'Back to workspace'],
  ['/workspaces/101/settings/sending-providers/new/x', 'Back to workspace'],
  // A Channel the dialog has no route for.
  ['/workspaces/101/settings/sending-providers/new/pigeon', 'Back to workspace'],
  ['/workspaces/101/settings/sending-providers/smtp/accounts/1/senders/new/x', 'Back to workspace'],
  ['/workspaces/101/settings/domains/new/x', 'Back to workspace'],
  ['/workspaces/101/settings/topics/new/x', 'Back to workspace'],
  ['/workspaces/101/settings/webhooks/new/x', 'Back to workspace'],
  ['/workspaces/101/settings/api-keys/api-tokens/new/x', 'Back to workspace'],
  ['/workspaces/101/settings/api-keys/personal-tokens/new/x', 'Back to workspace'],
  ['/workspaces/101/settings/team/invitations/new/x', 'Back to workspace'],
  ['/workspaces/101/settings/team/access/join-domains/new/x', 'Back to workspace'],
  // No list: an address elsewhere reads the same.
  ['/workspaces/101/settings/ad-platforms', 'Back to workspace'],
  ['/organizations/10/people/new/x', 'People'],
  ['/organizations/10/tokens/new/x', 'People'],
  ['/console/invitations/new/x', 'Staff members'],
  ['/console/sign-up-items/new/x', 'Staff members'],
])('%s is a whole not-found page', async (address, menuLink) => {
  const { screen } = await renderApp(address)

  await expect.element(screen.getByRole('heading', { name: 'Page not found' })).toBeVisible()
  await expect.element(screen.getByRole('link', { name: menuLink, exact: true })).toBeVisible()
  expect(textsOf(screen.getByRole('heading', { level: 1 }).elements())).toEqual(['Page not found'])
  expect(textsOf(screen.getByRole('navigation', { name: 'Breadcrumbs' }).elements())).toEqual([
    expect.stringContaining('Page not found'),
  ])
})
