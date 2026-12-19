import { expect, test, vi } from 'vitest'

import {
  handleSiteIdentitySecretGet,
  handleSiteLiveEventsList,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import { Route as websiteRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/website.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { page, workspace } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { linkTarget, routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { WebsiteSourcePage } from './website-source.tsx'

const WEBSITE_ROUTE = routeMount(websiteRoute, { workspaceId: '101' })

test('a manager can install Website tracking and manage identity and consent', async () => {
  worker.use(
    handleSiteWorkspacesList({
      body: [workspace({ permissions: ['tokens:manage', 'workspace:update'] })],
    }),
    handleSiteLiveEventsList({ body: page([]) }),
    handleSiteIdentitySecretGet({ body: {} }),
  )
  const { screen } = await renderWithRouter(<WebsiteSourcePage />, WEBSITE_ROUTE)

  await expect.element(screen.getByRole('heading', { name: 'Website and Mobile' })).toBeVisible()
  await expect.element(screen.getByText(/<script>/)).toBeVisible()
  await expect.element(screen.getByRole('heading', { name: 'Authentication' })).toBeVisible()
  await expect.element(screen.getByText(/public collect key/)).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Open Live Events' })).toBeVisible()
  await expect.element(screen.getByText(/x-collect-key: omck_test_key/)).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Generate secret' })).toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Edit link identity tokens' }))
    .toBeVisible()
  await expect
    .element(screen.getByRole('switch', { name: /^Require visitor consent before tracking/ }))
    .toBeVisible()
  await expectAccessible()
})

test('a manager can switch from direct installation to a Google Tag Manager tag', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [workspace()] }),
    handleSiteLiveEventsList({ body: page([]) }),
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

test('a Mobile developer can send a sample event and locate it in Live Events', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [workspace({ permissions: [] })] }),
    handleSiteLiveEventsList({ body: page([]) }),
  )
  const { screen } = await renderWithRouter(<WebsiteSourcePage />, WEBSITE_ROUTE)

  await screen.getByRole('tab', { name: 'Mobile' }).click()
  const mobile = screen.getByRole('tabpanel', { name: 'Mobile' })
  await expect
    .element(mobile.getByText(/https:\/\/t\.sphericon\.test\/collect\/events/))
    .toBeVisible()
  await expect.element(mobile.getByText(/x-collect-key: omck_test_key/)).toBeVisible()
  await expect.element(mobile.getByText(/"action":"app.setup_test"/)).toBeVisible()
  const verify = mobile.getByRole('link', { name: 'Open Live Events' })
  await expect.element(verify).toBeVisible()
  expect(linkTarget(verify.element())).toMatchObject({
    path: '/workspaces/101/live-events',
    search: { source: 'browser', action: 'app.setup_test' },
  })
  await expectAccessible()
})

test('a restricted Member can check Website activity and read the consent policy', async () => {
  worker.use(
    handleSiteWorkspacesList({
      body: [workspace({ role: 'member', permissions: [], requireTrackerConsent: true })],
    }),
    handleSiteLiveEventsList({ body: page([]) }),
  )
  const { screen } = await renderWithRouter(<WebsiteSourcePage />, WEBSITE_ROUTE)

  await expect.element(screen.getByRole('heading', { name: 'Authentication' })).toBeVisible()
  await expect.element(screen.getByText(/public collect key/)).toBeVisible()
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
