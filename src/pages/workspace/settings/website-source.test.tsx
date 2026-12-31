import { expect, test, vi } from 'vitest'

import { getSiteLiveEventsListMockHandler } from '../../../generated/site-orval/live-events/live-events.msw.ts'
import { getSiteIdentitySecretGetMockHandler } from '../../../generated/site-orval/site-identity-secret/site-identity-secret.msw.ts'
import {
  getSiteWorkspacesListMockHandler,
  getSiteWorkspacesGetTrackerConsentMockHandler,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as websiteRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/website.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { page, workspace } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { WebsiteSourcePage } from './website-source.tsx'

const WEBSITE_ROUTE = routeMount(websiteRoute, { workspaceId: '101' })

test('a manager can install Website tracking and manage identity and consent', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([
      workspace({ permissions: ['tokens:manage', 'workspace:update'] }),
    ]),
    getSiteLiveEventsListMockHandler(page([])),
    getSiteIdentitySecretGetMockHandler({}),
  )
  const { screen } = await renderWithRouter(<WebsiteSourcePage />, WEBSITE_ROUTE)

  await expect.element(screen.getByRole('heading', { name: 'Website', level: 1 })).toBeVisible()
  await expect.element(screen.getByText(/<script>/)).toBeVisible()
  await expect.element(screen.getByRole('tab')).not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Browser SDK (@sphericon/analytics)' }))
    .toBeVisible()
  await expect.element(screen.getByRole('heading', { name: 'Authentication' })).toBeVisible()
  await expect.element(screen.getByText(/uses a public collect key/)).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Open Live Events' })).toBeVisible()
  await expect.element(screen.getByText(/x-collect-key: omck_test_key/)).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Generate secret' })).toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Edit link identity tokens' }))
    .toBeVisible()
  await expect
    .element(screen.getByRole('switch', { name: /^Require visitor consent before tracking/ }))
    .toBeVisible()
  await expect.element(screen.getByText(/An emailVerified claim of true/)).toBeVisible()
  await expectAccessible()
})

test('a Member reads how the site says that an address is verified, and that a browser cannot', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([
      workspace({ role: 'member', permissions: [], apiUrl: 'https://api.example.com' }),
    ]),
    getSiteLiveEventsListMockHandler(page([])),
  )
  const { screen } = await renderWithRouter(<WebsiteSourcePage />, WEBSITE_ROUTE)

  const setup = screen.getByRole('region', { name: 'Verified email addresses' })
  await expect.element(setup.getByText(/^A browser cannot verify an address/)).toBeVisible()
  expect(setup.element().textContent).toContain('POST "https://api.example.com/contacts/batch"')
  expect(setup.element().textContent).toContain('"emailVerified": true')
  await expectAccessible()
})

test('a manager can switch from direct installation to a Google Tag Manager tag', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace()]),
    getSiteLiveEventsListMockHandler(page([])),
  )
  const { screen } = await renderWithRouter(<WebsiteSourcePage />, WEBSITE_ROUTE)

  await expect.element(screen.getByRole('radio', { name: 'Direct installation' })).toBeChecked()
  await screen.getByText('Google Tag Manager', { exact: true }).click()
  await expect.element(screen.getByText(/Create a Custom HTML tag/)).toBeVisible()
  await expect.element(screen.getByText(/collectKey: "omck_test_key"/)).toBeVisible()
  await expect.element(screen.getByText(/https:\/\/forms\.sphericon\.test\/t\.js/)).toBeVisible()
  // The browser test iframe cannot write to the OS clipboard.
  const clipboard = vi.spyOn(navigator.clipboard, 'writeText').mockResolvedValue(undefined)
  try {
    await screen.getByRole('button', { name: 'Copy installation snippet' }).click()
    await expect.element(screen.getByRole('button', { name: 'Copied' })).toBeVisible()
  } finally {
    clipboard.mockRestore()
  }
  await expect.element(screen.getByRole('link', { name: 'Open Live Events' })).toBeVisible()
  await screen.getByText('Direct installation', { exact: true }).click()
  await expect.element(screen.getByText(/Create a Custom HTML tag/)).not.toBeInTheDocument()
})

test('a restricted Member can check Website activity and read the consent policy', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([
      workspace({ role: 'member', permissions: [], requireTrackerConsent: true }),
    ]),
    getSiteLiveEventsListMockHandler(page([])),
    getSiteWorkspacesGetTrackerConsentMockHandler({ requireTrackerConsent: true, revision: 1 }),
  )
  const { screen } = await renderWithRouter(<WebsiteSourcePage />, WEBSITE_ROUTE)

  await expect.element(screen.getByRole('heading', { name: 'Authentication' })).toBeVisible()
  await expect.element(screen.getByText(/uses a public collect key/)).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Open Live Events' })).toBeVisible()
  await expect.element(screen.getByText(/x-collect-key: omck_test_key/)).toBeVisible()
  await expect.element(screen.getByText('Tracking waits for visitor consent')).toBeVisible()
  await expect.element(screen.getByRole('heading', { name: 'Link identity tokens' })).toBeVisible()
  await expect
    .element(screen.getByRole('heading', { name: 'Identity verification' }))
    .not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Edit link identity tokens' }))
    .not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('switch', { name: /^Require visitor consent before tracking/ }))
    .not.toBeInTheDocument()
})
