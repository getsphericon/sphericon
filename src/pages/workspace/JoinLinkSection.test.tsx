import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type {
  SiteJoinLinkResource,
  SiteCreateJoinLinkInput,
} from '../../generated/site-orval/models.ts'
import { getSiteInvitationsListMockHandler } from '../../generated/site-orval/site-invitations/site-invitations.msw.ts'
import { getSiteJoinLinkGetMockHandler } from '../../generated/site-orval/site-join-link/site-join-link.msw.ts'
import {
  getSiteJoinLinkCreateUrl,
  getSiteJoinLinkRevokeUrl,
} from '../../generated/site-orval/site-join-link/site-join-link.ts'
import { getSiteMembershipsListMockHandler } from '../../generated/site-orval/site-memberships/site-memberships.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { workspace as workspacePayload } from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { renderTeam, TEAM } from '../../test/renderTeam.tsx'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { worker } from '../../test/worker.ts'
import { JoinLinkSection } from './JoinLinkSection.tsx'

const WORKSPACE_ID = '101'

const link: SiteJoinLinkResource = {
  url: 'https://app.test/join/abc',
  expiresAt: '2026-03-04T10:00:00Z',
  notifyMe: true,
}
const none: SiteJoinLinkResource = {}
const recordCreate = (bodies: unknown[]) =>
  http.post<{ workspaceId: string }, SiteCreateJoinLinkInput>(
    getSiteJoinLinkCreateUrl(':workspaceId'),
    recording(bodies, link, 201),
  )

test('shows the link with its expiry to copy, and Create new link and Revoke', async () => {
  worker.use(getSiteJoinLinkGetMockHandler(link))
  const { screen } = await renderWithRouter(<JoinLinkSection workspaceId={WORKSPACE_ID} />)

  await expect
    .element(screen.getByRole('textbox', { name: 'Join link' }))
    .toHaveValue('https://app.test/join/abc')
  await expectAccessible()
  await expect.element(screen.getByText(/^Ends /)).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Copy' })).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Create new link' })).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Revoke' })).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Create link' })).not.toBeInTheDocument()
})

test('offers Create link while there is none, asking to be told when someone joins, ticked', async () => {
  const bodies: unknown[] = []
  worker.use(getSiteJoinLinkGetMockHandler(none), recordCreate(bodies))
  const { screen } = await renderWithRouter(<JoinLinkSection workspaceId={WORKSPACE_ID} />)

  await screen.getByRole('button', { name: 'Create link' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Create join link' })
  await expect
    .element(dialog.getByRole('checkbox', { name: /^Tell me when someone joins/ }))
    .toBeChecked()
  await expectAccessible()
  expect(bodies).toEqual([])
  await dialog.getByRole('button', { name: 'Create link' }).click()

  await expect.poll(() => bodies).toEqual([{ notifyMe: true }])
  await expect.element(dialog).not.toBeInTheDocument()
})

test('sends the unticked choice when the link is made', async () => {
  const bodies: unknown[] = []
  worker.use(getSiteJoinLinkGetMockHandler(none), recordCreate(bodies))
  const { screen } = await renderWithRouter(<JoinLinkSection workspaceId={WORKSPACE_ID} />)

  await screen.getByRole('button', { name: 'Create link' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Create join link' })
  await dialog.getByRole('checkbox', { name: /^Tell me when someone joins/ }).click()
  await dialog.getByRole('button', { name: 'Create link' }).click()

  await expect.poll(() => bodies).toEqual([{ notifyMe: false }])
})

test('replaces the link after confirmation, asking anew to be told when someone joins', async () => {
  const bodies: unknown[] = []
  worker.use(getSiteJoinLinkGetMockHandler(link), recordCreate(bodies))
  const { screen } = await renderWithRouter(<JoinLinkSection workspaceId={WORKSPACE_ID} />)

  await screen.getByRole('button', { name: 'Create new link' }).click()
  await expect.element(screen.getByRole('dialog')).toBeVisible()
  await expectAccessible()
  expect(bodies).toEqual([])
  await expect
    .element(screen.getByRole('checkbox', { name: /^Tell me when someone joins/ }))
    .toBeChecked()
  await screen.getByRole('dialog').getByRole('button', { name: 'Create new link' }).click()

  await expect.poll(() => bodies).toEqual([{ notifyMe: true }])
})

test('revokes the link after confirmation', async () => {
  let revoked = false
  worker.use(
    getSiteJoinLinkGetMockHandler(link),
    http.delete<{ workspaceId: string }>(getSiteJoinLinkRevokeUrl(':workspaceId'), () => {
      revoked = true
      return new HttpResponse(null, { status: 204 })
    }),
  )
  const { screen } = await renderWithRouter(<JoinLinkSection workspaceId={WORKSPACE_ID} />)

  await screen.getByRole('button', { name: 'Revoke' }).click()
  await expect.element(screen.getByRole('dialog')).toBeVisible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Revoke' }).click()

  await expect.poll(() => revoked).toBe(true)
  await expect.element(screen.getByText('Join link revoked')).toBeInTheDocument()
})

// The Team page and its invite dialog, for the places the Join link shows.
const managing = workspacePayload({
  postalAddress: null,
  permissions: ['members:manage'],
  role: 'admin',
})
// The Team page as a manager of the members opens it, with the Join link given.
function serveTeam(joinLink: SiteJoinLinkResource) {
  worker.use(
    getSiteWorkspacesListMockHandler([managing]),
    getSiteMembershipsListMockHandler([]),
    getSiteInvitationsListMockHandler([]),
    getSiteJoinLinkGetMockHandler(joinLink),
  )
}

test('the Access tab holds the Join link for who manages members', async () => {
  serveTeam(link)
  const { screen } = await renderTeam(`${TEAM}/access`)

  await expect.element(screen.getByRole('heading', { name: 'Join link' })).toBeVisible()
  await expect
    .element(screen.getByRole('textbox', { name: 'Join link' }))
    .toHaveValue('https://app.test/join/abc')
})

test('the invite dialog shows the Join link to copy below the addresses', async () => {
  serveTeam(link)
  const { screen } = await renderTeam(`${TEAM}/invitations/new`)

  const dialog = screen.getByRole('dialog')
  await expect
    .element(dialog.getByRole('textbox', { name: 'Join link' }))
    .toHaveValue('https://app.test/join/abc')
  await expect.element(dialog.getByRole('button', { name: 'Copy Join link' })).toBeVisible()
})

test('the invite dialog offers Create link while there is none', async () => {
  const bodies: unknown[] = []
  serveTeam(none)
  worker.use(recordCreate(bodies))
  const { screen } = await renderTeam(`${TEAM}/invitations/new`)
  const notifyMe = screen
    .getByRole('dialog')
    .getByRole('checkbox', { name: /^Tell me when someone joins/ })
  await expect.element(notifyMe).toBeChecked()
  await notifyMe.click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Create link' }).click()

  await expect.poll(() => bodies).toEqual([{ notifyMe: false }])
})
