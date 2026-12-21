import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  handleSiteAuthSignInProvidersList,
  handleSiteAuthSignUpsCreate,
  handleSiteLegalDocumentsSignUpItemsList,
  handleSitePublicJoinLinksAccept,
  handleSitePublicJoinLinksLookup,
  handleSiteWorkspacesList,
} from '../../generated/site/msw.gen.ts'
import { Route as joinRoute } from '../../routes/join/$token.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { JoinWorkspacePage } from './join.tsx'

const MOUNT = routeMount(joinRoute, { token: 'join-1' })

test('a signed-in person joins at once and lands in the workspace', async () => {
  const joined: unknown[] = []
  worker.use(
    handleSiteWorkspacesList({ body: [] }),
    handleSitePublicJoinLinksLookup({ body: { workspaceName: 'Acme' } }),
    handleSitePublicJoinLinksAccept(() => {
      joined.push('accepted')
      return HttpResponse.json({ workspaceId: '77' })
    }),
  )
  const { screen, router } = await renderWithRouter(<JoinWorkspacePage />, MOUNT)

  await expect
    .element(screen.getByText('You have been invited to join Acme on Sphericon.'))
    .toBeVisible()
  await expectAccessible()
  await screen.getByRole('button', { name: 'Join Acme' }).click()

  await expect.poll(() => router.state.location.pathname).toMatch(/^\/workspaces\/77\/?$/)
  expect(joined).toEqual(['accepted'])
})

test('a signed-out person signs up from the link, which the sign-up carries', async () => {
  const bodies: unknown[] = []
  worker.use(
    handleSiteWorkspacesList(() => siteRefusal(401)),
    handleSitePublicJoinLinksLookup({ body: { workspaceName: 'Acme' } }),
    handleSiteAuthSignInProvidersList({ body: { items: [], signUpOpen: false } }),
    handleSiteLegalDocumentsSignUpItemsList({ body: { items: [] } }),
    handleSiteAuthSignUpsCreate(recording(bodies, {}, 202)),
  )
  const { screen } = await renderWithRouter(<JoinWorkspacePage />, MOUNT)

  await screen.getByLabelText(/^Name/).fill('Ada')
  await screen.getByLabelText(/^Email/).fill('ada@example.com')
  await screen.getByLabelText(/^Password/).fill('s3cret-pass')
  await screen.getByLabelText(/^Confirm password/).fill('s3cret-pass')
  await screen.getByRole('button', { name: 'Sign up' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        name: 'Ada',
        email: 'ada@example.com',
        password: 's3cret-pass',
        signupItems: [],
        joinLink: 'join-1',
      },
    ])
})

test('a link that admits nobody says so', async () => {
  worker.use(
    handleSiteWorkspacesList(() => siteRefusal(401)),
    handleSitePublicJoinLinksLookup(() => siteRefusal(404)),
  )
  const { screen } = await renderWithRouter(<JoinWorkspacePage />, MOUNT)

  await expect
    .element(screen.getByText('This join link is no longer valid. Ask for a new one.'))
    .toBeVisible()
})
