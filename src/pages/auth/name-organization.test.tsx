import { http } from 'msw'
import type { PathParams } from 'msw'
import { expect, test } from 'vitest'

import type { SiteNameOrganizationInput } from '../../generated/site-orval/models.ts'
import { getSiteFirstOrganizationGetMockHandler } from '../../generated/site-orval/site-user/site-user.msw.ts'
import { getSiteFirstOrganizationCreateUrl } from '../../generated/site-orval/site-user/site-user.ts'
import { Route as indexRoute } from '../../routes/index.tsx'
import { Route as nameOrganizationRoute } from '../../routes/sign-up_/organization.tsx'
import { Route as overviewRoute } from '../../routes/workspaces/$workspaceId/index.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { NameOrganizationPage } from './name-organization.tsx'

const MOUNT = routeMount(nameOrganizationRoute)

test('the suggested name is confirmed and opens the first workspace', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSiteFirstOrganizationGetMockHandler({ due: true, name: 'Acme' }),
    http.post<PathParams, SiteNameOrganizationInput>(
      getSiteFirstOrganizationCreateUrl(),
      recording(bodies, { workspaceId: 'FirstWs1' }, 201),
    ),
  )
  const { screen, router } = await renderWithRouter(<NameOrganizationPage />, MOUNT)

  await expect.element(screen.getByLabelText(/^Organization name/)).toHaveValue('Acme')
  await expectAccessible()
  await screen.getByRole('button', { name: 'Continue' }).click()

  await expect.poll(() => bodies).toEqual([{ name: 'Acme' }])
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(routeMount(overviewRoute, { workspaceId: 'FirstWs1' }).initialPath)
})

test('an Organization named meanwhile leaves the screen for the app', async () => {
  worker.use(
    getSiteFirstOrganizationGetMockHandler({ due: true, name: '' }),
    http.post<PathParams, SiteNameOrganizationInput>(getSiteFirstOrganizationCreateUrl(), () =>
      siteRefusal(409, { fields: {}, form: 'there is no organization for you to name' }),
    ),
  )
  const { screen, router } = await renderWithRouter(<NameOrganizationPage />, MOUNT)

  await screen.getByLabelText(/^Organization name/).fill('Brand')
  await screen.getByRole('button', { name: 'Continue' }).click()

  await expect.poll(() => router.state.location.pathname).toBe(indexRoute.to)
})
