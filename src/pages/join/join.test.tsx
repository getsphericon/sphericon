import { http, HttpResponse } from 'msw'
import type { PathParams } from 'msw'
import { expect, test } from 'vitest'

import type { SiteSignUpInput } from '../../generated/site-orval/models.ts'
import { getSiteAuthSignInProvidersListMockHandler } from '../../generated/site-orval/site-auth/site-auth.msw.ts'
import { getSiteAuthSignUpsCreateUrl } from '../../generated/site-orval/site-auth/site-auth.ts'
import { getSitePublicJoinLinksLookupMockHandler } from '../../generated/site-orval/site-join-link/site-join-link.msw.ts'
import {
  getSitePublicJoinLinksAcceptUrl,
  getSitePublicJoinLinksLookupUrl,
} from '../../generated/site-orval/site-join-link/site-join-link.ts'
import { getSiteLegalDocumentsSignUpItemsListMockHandler } from '../../generated/site-orval/site-legal-documents/site-legal-documents.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { getSiteWorkspacesListUrl } from '../../generated/site-orval/site-workspaces/site-workspaces.ts'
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
    getSiteWorkspacesListMockHandler([]),
    getSitePublicJoinLinksLookupMockHandler({ workspaceName: 'Acme' }),
    http.post<{ token: string }>(getSitePublicJoinLinksAcceptUrl(':token'), () => {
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
    http.get(getSiteWorkspacesListUrl(), () => siteRefusal(401)),
    getSitePublicJoinLinksLookupMockHandler({ workspaceName: 'Acme' }),
    getSiteAuthSignInProvidersListMockHandler({ items: [], signUpOpen: false }),
    getSiteLegalDocumentsSignUpItemsListMockHandler({ items: [] }),
    http.post<PathParams, SiteSignUpInput>(
      getSiteAuthSignUpsCreateUrl(),
      recording(bodies, {}, 202),
    ),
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
    http.get(getSiteWorkspacesListUrl(), () => siteRefusal(401)),
    http.get<{ token: string }>(getSitePublicJoinLinksLookupUrl(':token'), () => siteRefusal(404)),
  )
  const { screen } = await renderWithRouter(<JoinWorkspacePage />, MOUNT)

  await expect
    .element(screen.getByText('This join link is no longer valid. Ask for a new one.'))
    .toBeVisible()
})
