import { expect, test } from 'vitest'

import { getSiteLiveEventsListMockHandler } from '../../../generated/site-orval/live-events/live-events.msw.ts'
import { getSiteIdentitySecretGetMockHandler } from '../../../generated/site-orval/site-identity-secret/site-identity-secret.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as mobileRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/mobile.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { page, workspace } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { linkTarget, routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { MobileSourcePage } from './mobile-source.tsx'

const MOBILE_ROUTE = routeMount(mobileRoute, { workspaceId: '101' })

test('a Mobile developer can send a sample event and locate it in Live Events', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: [] })]),
    getSiteLiveEventsListMockHandler(page([])),
  )
  const { screen } = await renderWithRouter(<MobileSourcePage />, MOBILE_ROUTE)

  await expect.element(screen.getByRole('heading', { name: 'Mobile app', level: 1 })).toBeVisible()
  await expect
    .element(screen.getByText(/Mobile collection uses a public collect key/))
    .toBeVisible()
  await expect
    .element(screen.getByText(/https:\/\/t\.sphericon\.test\/collect\/events/))
    .toBeVisible()
  await expect.element(screen.getByText(/x-collect-key: omck_test_key/)).toBeVisible()
  await expect.element(screen.getByText(/"action": "app.setup_test"/)).toBeVisible()
  const verify = screen.getByRole('link', { name: 'Open Live Events' })
  await expect.element(verify).toBeVisible()
  expect(linkTarget(verify.element())).toMatchObject({
    path: '/workspaces/101/live-events',
    search: { source: 'browser', action: 'app.setup_test' },
  })
  // Neither the site tracker's installation nor its consent setting applies to an app.
  await expect.element(screen.getByText(/<script>/)).not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('switch', { name: /^Require visitor consent before tracking/ }))
    .not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('heading', { name: 'Identity verification' }))
    .not.toBeInTheDocument()
  await expectAccessible()
})

test('a manager can generate the identity secret that signs a person in an app', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['tokens:manage'] })]),
    getSiteLiveEventsListMockHandler(page([])),
    getSiteIdentitySecretGetMockHandler({}),
  )
  const { screen } = await renderWithRouter(<MobileSourcePage />, MOBILE_ROUTE)

  await expect.element(screen.getByRole('heading', { name: 'Identity verification' })).toBeVisible()
  await expect.element(screen.getByText(/\/collect\/identify/)).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Generate secret' })).toBeVisible()
})
