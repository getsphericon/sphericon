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
  getSiteJoinDomainsListUrl,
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

const VERIFIED = domain({
  id: testId(2),
  domain: 'eu.acme.com',
  verified: true,
  record: { type: 'TXT', host: '_sphericon-join.eu.acme.com', value: 'sphericon-join=def' },
  verifiedAt: '2026-03-04T10:00:00Z',
})

test('lists the domains with their status, and a pending one opens the record to publish', async () => {
  worker.use(getSiteJoinDomainsListMockHandler([domain(), VERIFIED]))
  const { screen } = await renderWithRouter(<JoinDomainsSection workspaceId={WORKSPACE_ID} />)

  await expect
    .element(screen.getByRole('row', { name: /eu.acme.com/ }).getByText('Verified'))
    .toBeVisible()
  await expect.element(screen.getByText('Waiting for DNS')).toBeVisible()
  await expect.element(screen.getByLabelText('Host', { exact: true })).not.toBeInTheDocument()

  // One chevron: a verified domain has nothing left to do, and a locator matching two would fail.
  await screen.getByRole('button', { name: 'Expand row' }).click()
  await expect
    .element(screen.getByLabelText('Host', { exact: true }))
    .toHaveValue('_sphericon-join.acme.com')
  await expect
    .element(screen.getByLabelText('Value', { exact: true }))
    .toHaveValue('sphericon-join=abc')
  await expect.element(screen.getByRole('button', { name: 'Copy Value' })).toBeVisible()
  await expect.element(screen.getByText(/^Not checked yet/)).toBeVisible()
  await expectAccessible()
})

test('says when a pending domain was last checked', async () => {
  worker.use(
    getSiteJoinDomainsListMockHandler([domain({ lastCheckedAt: new Date().toISOString() })]),
  )
  const { screen } = await renderWithRouter(<JoinDomainsSection workspaceId={WORKSPACE_ID} />)

  await screen.getByRole('button', { name: 'Expand row' }).click()
  await expect.element(screen.getByText(/^Checked .*: not verified yet/)).toBeVisible()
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

test('adds a domain, then shows its record under its row', async () => {
  const bodies: unknown[] = []
  let listed: SiteJoinDomainResource[] = []
  serveTeam()
  worker.use(
    http.get(getSiteJoinDomainsListUrl(':workspaceId'), () => HttpResponse.json(listed)),
    http.post<{ workspaceId: string }, SiteAddJoinDomainInput>(
      getSiteJoinDomainsCreateUrl(':workspaceId'),
      async ({ request }) => {
        bodies.push(await request.json())
        listed = [domain()]
        return HttpResponse.json(domain(), { status: 201 })
      },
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
  await expect
    .element(screen.getByLabelText('Value', { exact: true }))
    .toHaveValue('sphericon-join=abc')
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

test('verifies a pending domain, whose record then closes', async () => {
  let listed = domain()
  worker.use(
    http.get(getSiteJoinDomainsListUrl(':workspaceId'), () => HttpResponse.json([listed])),
    http.post<{ workspaceId: string; joinDomainId: string }>(
      getSiteJoinDomainsVerifyUrl(':workspaceId', ':joinDomainId'),
      () => {
        listed = domain({ verified: true, verifiedAt: '2026-03-04T10:00:00Z' })
        return HttpResponse.json(listed)
      },
    ),
  )
  const { screen } = await renderWithRouter(<JoinDomainsSection workspaceId={WORKSPACE_ID} />)

  await screen.getByRole('button', { name: 'Expand row' }).click()
  await screen.getByRole('button', { name: 'Verify' }).click()

  await expect.element(screen.getByText('Verified', { exact: true })).toBeVisible()
  await expect.element(screen.getByLabelText('Value', { exact: true })).not.toBeInTheDocument()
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
  const dialog = screen.getByRole('dialog', { name: 'Remove domain' })
  await expect.element(dialog.getByText('acme.com', { exact: true })).toBeVisible()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Remove' }).click()

  await expect.poll(() => removed).toBe(true)
})

test('shows the domain join switch as stored, and that whoever turned it on is told of joins', async () => {
  worker.use(
    getSiteJoinDomainsListMockHandler([]),
    getSiteDomainJoinGetMockHandler({ enabled: true, notifyMe: true, revision: 1 }),
  )
  const { screen } = await renderWithRouter(<JoinDomainsSection workspaceId={WORKSPACE_ID} />)

  await expect.element(screen.getByRole('switch')).toBeChecked()
  await expect.element(screen.getByText(/^Whoever turned it on gets an email/)).toBeVisible()
})

test('says nothing of emails when whoever turned domain join on asked for none', async () => {
  worker.use(
    getSiteJoinDomainsListMockHandler([]),
    getSiteDomainJoinGetMockHandler({ enabled: true, notifyMe: false, revision: 1 }),
  )
  const { screen } = await renderWithRouter(<JoinDomainsSection workspaceId={WORKSPACE_ID} />)

  await expect.element(screen.getByRole('switch')).toBeChecked()
  await expect
    .element(screen.getByText(/^Whoever turned it on gets an email/))
    .not.toBeInTheDocument()
})

// Records what the switch writes, from the state given.
function recordJoin(bodies: unknown[], enabled: boolean) {
  worker.use(
    getSiteJoinDomainsListMockHandler([]),
    getSiteDomainJoinGetMockHandler({ enabled, notifyMe: true, revision: 1 }),
    http.put<{ workspaceId: string }, SiteSetDomainJoinInput>(
      getSiteDomainJoinSetUrl(':workspaceId'),
      recording(bodies, { enabled: !enabled, notifyMe: true, revision: 2 }),
    ),
  )
}

test('turning domain join on asks "Tell me when someone joins", ticked, before it writes', async () => {
  const bodies: unknown[] = []
  recordJoin(bodies, false)
  const { screen } = await renderWithRouter(<JoinDomainsSection workspaceId={WORKSPACE_ID} />)

  await screen.getByRole('switch').click()
  const dialog = screen.getByRole('dialog', { name: 'Turn on domain access' })
  await expect
    .element(dialog.getByRole('checkbox', { name: /^Tell me when someone joins/ }))
    .toBeChecked()
  await expectAccessible()
  expect(bodies).toEqual([])
  await dialog.getByRole('button', { name: 'Turn on' }).click()

  await expect.poll(() => bodies).toEqual([{ enabled: true, notifyMe: true }])
  await expect.element(dialog).not.toBeInTheDocument()
})

test('turning domain join on sends the unticked choice', async () => {
  const bodies: unknown[] = []
  recordJoin(bodies, false)
  const { screen } = await renderWithRouter(<JoinDomainsSection workspaceId={WORKSPACE_ID} />)

  await screen.getByRole('switch').click()
  const dialog = screen.getByRole('dialog', { name: 'Turn on domain access' })
  await dialog.getByRole('checkbox', { name: /^Tell me when someone joins/ }).click()
  await dialog.getByRole('button', { name: 'Turn on' }).click()

  await expect.poll(() => bodies).toEqual([{ enabled: true, notifyMe: false }])
})

test('turning domain join off writes at once', async () => {
  const bodies: unknown[] = []
  recordJoin(bodies, true)
  const { screen } = await renderWithRouter(<JoinDomainsSection workspaceId={WORKSPACE_ID} />)

  await expect.element(screen.getByRole('switch')).toBeChecked()
  await screen.getByRole('switch').click()

  await expect.poll(() => bodies).toEqual([{ enabled: false, notifyMe: true }])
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
