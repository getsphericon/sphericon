import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import type {
  Permission,
  SiteJoinDomainResource,
  SiteAddJoinDomainInput,
  SiteSetDomainJoinInput,
} from '../../generated/site-orval/models.ts'
import {
  getSiteDomainJoinGetMockHandler,
  getSiteJoinDomainsListMockHandler,
} from '../../generated/site-orval/site-join-domains/site-join-domains.msw.ts'
import {
  getSiteJoinDomainsCreateUrl,
  getSiteJoinDomainsVerifyUrl,
  getSiteJoinDomainsRemoveUrl,
  getSiteDomainJoinSetUrl,
} from '../../generated/site-orval/site-join-domains/site-join-domains.ts'
import { getSiteJoinLinkGetMockHandler } from '../../generated/site-orval/site-join-link/site-join-link.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { leaveBeforeAnswer } from '../../test/leaveBeforeAnswer.ts'
import { testId, TIMESTAMPS, workspace } from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { renderTeam, TEAM } from '../../test/renderTeam.tsx'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { worker } from '../../test/worker.ts'
import { JoinDomainsSection } from './JoinDomainsSection.tsx'

const WORKSPACE_ID = '101'

// Every test starts with the switch off; the ones about it override this.
beforeEach(() => {
  worker.use(getSiteDomainJoinGetMockHandler({ enabled: false, notifyMe: true, revision: 1 }))
})

function domain(over: Partial<SiteJoinDomainResource> = {}): SiteJoinDomainResource {
  return {
    id: testId(1),
    domain: 'acme.com',
    verified: false,
    record: { type: 'TXT', host: '_sphericon-join.acme.com', value: 'sphericon-join=abc' },
    lastCheckedAt: null,
    verifiedAt: null,
    ...TIMESTAMPS,
    ...over,
  }
}

test('shows a pending domain with the record to publish and a verified one without', async () => {
  worker.use(
    getSiteJoinDomainsListMockHandler([
      domain(),
      domain({
        id: testId(2),
        domain: 'eu.acme.com',
        verified: true,
        record: { type: 'TXT', host: '_sphericon-join.eu.acme.com', value: 'sphericon-join=def' },
        verifiedAt: '2026-03-04T10:00:00Z',
      }),
    ]),
  )
  const { screen } = await renderWithRouter(<JoinDomainsSection workspaceId={WORKSPACE_ID} />)

  // One Host field: the verified domain shows no record, and a locator matching two would fail.
  await expect
    .element(screen.getByLabelText('Host', { exact: true }))
    .toHaveValue('_sphericon-join.acme.com')
  await expectAccessible()
  await expect
    .element(screen.getByLabelText('Value', { exact: true }))
    .toHaveValue('sphericon-join=abc')
  await expect.element(screen.getByRole('button', { name: 'Copy Value' })).toBeInTheDocument()
  await expect.element(screen.getByText('Waiting for DNS', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText(/^Not checked yet/)).toBeInTheDocument()
  await expect.element(screen.getByText('Verified', { exact: true })).toBeInTheDocument()
})

test('says when a pending domain was last checked', async () => {
  worker.use(
    getSiteJoinDomainsListMockHandler([domain({ lastCheckedAt: new Date().toISOString() })]),
  )
  const { screen } = await renderWithRouter(<JoinDomainsSection workspaceId={WORKSPACE_ID} />)

  await expect.element(screen.getByText(/^Checked .*: not verified yet/)).toBeInTheDocument()
})

const ACCESS = `${TEAM}/access`
const NEW = `${ACCESS}/join-domains/new`

// The Team page as a Member with these permissions sees it.
function serveTeam(permissions: Permission[] = ['join_domains:manage']) {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions })]),
    getSiteJoinDomainsListMockHandler([]),
  )
}

test('Add leads to the address of a new Join domain', async () => {
  serveTeam()
  const { screen, router } = await renderTeam(ACCESS)

  const add = screen.getByRole('link', { name: 'Add domain' }).first()
  await expect.element(add).toHaveAttribute('href', NEW)
  await add.click()

  await expect.element(screen.getByRole('dialog', { name: 'Add domain' })).toBeVisible()
  expect(router.state.location.pathname).toBe(NEW)
})

test('the path opens the dialog, and closing it returns to the Access tab', async () => {
  serveTeam()
  const { screen, router } = await renderTeam(NEW)

  const dialog = screen.getByRole('dialog', { name: 'Add domain' })
  await expect.element(dialog).toBeVisible()
  await dialog.getByRole('button', { name: 'Close' }).click()

  await expect.element(dialog).not.toBeInTheDocument()
  await expect.element(screen.getByRole('heading', { name: 'Domain access' })).toBeVisible()
  expect(router.state.location.pathname).toBe(ACCESS)
})

test('adds a domain and closes the dialog', async () => {
  const bodies: unknown[] = []
  serveTeam()
  worker.use(
    http.post<{ workspaceId: string }, SiteAddJoinDomainInput>(
      getSiteJoinDomainsCreateUrl(':workspaceId'),
      recording(bodies, domain(), 201),
    ),
  )
  const { screen, router } = await renderTeam(NEW)

  const dialog = screen.getByRole('dialog', { name: 'Add domain' })
  await dialog.getByLabelText(/^Domain/).fill(' acme.com ')
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Add domain' }).click()

  // The domain goes as typed: the server trims it.
  await expect.poll(() => bodies).toEqual([{ domain: ' acme.com ' }])
  await expect.element(dialog).not.toBeInTheDocument()
  expect(router.state.location.pathname).toBe(ACCESS)
})

test.each<{ permissions: Permission[] }>([
  { permissions: [] },
  // Managing the members is not managing the Join domains.
  { permissions: ['members:manage'] },
])('says why at the path without join_domains:manage, with $permissions', async (given) => {
  serveTeam(given.permissions)
  worker.use(getSiteJoinLinkGetMockHandler({}))
  const { screen } = await renderTeam(NEW)

  const dialog = screen.getByRole('dialog', { name: 'Add domain' })
  await expect.element(dialog.getByText(/do not have permission to add this/)).toBeVisible()
  await expect.element(dialog.getByLabelText(/^Domain/)).not.toBeInTheDocument()
})

test('verifies a pending domain', async () => {
  let verified = false
  worker.use(
    getSiteJoinDomainsListMockHandler([domain()]),
    http.post<{ workspaceId: string; joinDomainId: string }>(
      getSiteJoinDomainsVerifyUrl(':workspaceId', ':joinDomainId'),
      () => {
        verified = true
        return HttpResponse.json(domain({ verified: true }))
      },
    ),
  )
  const { screen } = await renderWithRouter(<JoinDomainsSection workspaceId={WORKSPACE_ID} />)

  await screen.getByRole('button', { name: 'Verify' }).click()

  await expect.poll(() => verified).toBe(true)
})

test('removes a domain after confirmation', async () => {
  let removed = false
  worker.use(
    getSiteJoinDomainsListMockHandler([domain()]),
    http.delete<{ workspaceId: string; joinDomainId: string }>(
      getSiteJoinDomainsRemoveUrl(':workspaceId', ':joinDomainId'),
      () => {
        removed = true
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )
  const { screen } = await renderWithRouter(<JoinDomainsSection workspaceId={WORKSPACE_ID} />)

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Remove' }).click()
  await expect.element(screen.getByRole('dialog')).toBeVisible()
  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Remove' }).click()

  await expect.poll(() => removed).toBe(true)
})

test('shows the domain join switch as stored', async () => {
  worker.use(
    getSiteJoinDomainsListMockHandler([]),
    getSiteDomainJoinGetMockHandler({ enabled: true, notifyMe: false, revision: 1 }),
  )
  const { screen } = await renderWithRouter(<JoinDomainsSection workspaceId={WORKSPACE_ID} />)

  await expect.element(screen.getByRole('switch')).toBeChecked()
  // The Workspace kept the choice with the switch, and it is not asked again while it is on.
  await expect
    .element(screen.getByRole('checkbox', { name: 'Tell me when someone joins' }))
    .not.toBeChecked()
  await expect
    .element(screen.getByRole('checkbox', { name: 'Tell me when someone joins' }))
    .toBeDisabled()
})

test('switches domain join on', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSiteJoinDomainsListMockHandler([]),
    getSiteDomainJoinGetMockHandler({ enabled: false, notifyMe: true, revision: 1 }),
    http.put<{ workspaceId: string }, SiteSetDomainJoinInput>(
      getSiteDomainJoinSetUrl(':workspaceId'),
      recording(bodies, { enabled: true }),
    ),
  )
  const { screen } = await renderWithRouter(<JoinDomainsSection workspaceId={WORKSPACE_ID} />)

  await screen.getByRole('switch').click()

  await expect.poll(() => bodies).toEqual([{ enabled: true, notifyMe: true }])
})

test('asks "Tell me when someone joins" ticked, and sends it unticked when the person unticks it', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSiteJoinDomainsListMockHandler([]),
    http.put<{ workspaceId: string }, SiteSetDomainJoinInput>(
      getSiteDomainJoinSetUrl(':workspaceId'),
      recording(bodies, { enabled: true }),
    ),
  )
  const { screen } = await renderWithRouter(<JoinDomainsSection workspaceId={WORKSPACE_ID} />)

  const box = screen.getByRole('checkbox', { name: 'Tell me when someone joins' })
  await expect.element(box).toBeChecked()
  await box.click()
  await screen.getByRole('switch').click()

  await expect.poll(() => bodies).toEqual([{ enabled: true, notifyMe: false }])
})

test('the empty list offers Add domain at its address, under the header one', async () => {
  serveTeam()
  const { screen } = await renderTeam(ACCESS)
  await expect.element(screen.getByText('No domains yet')).toBeVisible()

  const links = screen.getByRole('link', { name: 'Add domain' })
  await expect.element(links.last()).toHaveAttribute('href', NEW)
  expect(links.first().element()).not.toBe(links.last().element())
})

test('a success that arrives after the person left does not pull them back', async () => {
  serveTeam()
  const gate = requestGate()
  worker.use(
    http.post(getSiteJoinDomainsCreateUrl(WORKSPACE_ID), async () => {
      await gate.hold()
      return HttpResponse.json(domain(), { status: 201 })
    }),
  )
  const { screen, router, queryClient } = await renderTeam(NEW)
  const dialog = screen.getByRole('dialog', { name: 'Add domain' })
  await dialog.getByLabelText(/^Domain/).fill('acme.com')
  await dialog.getByRole('button', { name: 'Add domain' }).click()
  await leaveBeforeAnswer({ gate, router, queryClient })
  expect(router.state.location.pathname).toBe('/elsewhere')
})
