import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import { StaffLicenseFeature, StaffPermission } from '../generated/staff-orval/models.ts'
import { getStaffInstanceGetLicenseMockHandler } from '../generated/staff-orval/staffmember-instance/staffmember-instance.msw.ts'
import type {
  StaffWorkspaceDetailResource,
  StaffSuspendInput,
  StaffSendCapInput,
} from '../generated/staffee-orval/models.ts'
import {
  getStaffWorkspacesListMockHandler,
  getStaffWorkspacesGetMockHandler,
  getStaffWorkspaceAuditListMockHandler,
  getStaffWorkspacesUnsuspendMockHandler,
} from '../generated/staffee-orval/staffmember-workspaces/staffmember-workspaces.msw.ts'
import {
  getStaffWorkspaceAuditListUrl,
  getStaffWorkspacesGetUrl,
  getStaffWorkspacesSuspendUrl,
  getStaffWorkspacesUnsuspendUrl,
  getStaffWorkspacesSetSendCapUrl,
  getStaffWorkspacesClearSendCapUrl,
  getStaffWorkspacesExemptUrl,
  getStaffWorkspacesUnexemptUrl,
} from '../generated/staffee-orval/staffmember-workspaces/staffmember-workspaces.ts'
import { Route as consoleWorkspaceRoute } from '../routes/console/_authed/_enterprise/workspaces.$workspaceId.tsx'
import { expectAccessible } from '../test/expectAccessible.ts'
import { page, staffLicense, testId } from '../test/payloads.ts'
import { staffProblem as problem } from '../test/problem.ts'
import { recording } from '../test/recording.ts'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../test/routeMount.ts'
import { signedInStaff } from '../test/staffSession.ts'
import { worker } from '../test/worker.ts'
import { ConsoleWorkspacePage } from './workspace.tsx'

const MOUNT = routeMount(consoleWorkspaceRoute, { workspaceId: '5' })

const HOOLI: StaffWorkspaceDetailResource = {
  discardedAt: null,
  erasedAt: null,
  id: '5',
  name: 'Hooli',
  createdAt: '2026-01-01T00:00:00Z',
  suspension: {
    at: '2026-02-01T00:00:00Z',
    actor: { kind: 'staff', id: 'op-fixture' },
    reason: 'abuse report',
  },
  deliverability: {
    windowHours: 24,
    volumeFloor: 1000,
    complaintFloor: 1000,
    sendVolume: 0,
    domains: [],
  },
  holds: [],
  exempt: false,
  warned: false,
  reasons: [],
  abuse: {
    clearedAt: null,
    warningNotifiedAt: null,
    freezeNotifiedAt: null,
    warning: null,
    exempt: false,
  },
}

const ABOVE_FLOOR = {
  sendingDomainId: testId(400),
  domain: 'mail.soylent.test',
  complaintRate: { numerator: 3, denominator: 1200, rate: 0.0025 },
  complaintCoverage: { numerator: 1200, denominator: 1250, rate: 0.96 },
  bounceRate: { numerator: 60, denominator: 1300, rate: 0.046 },
}

const BELOW_FLOOR = {
  sendingDomainId: testId(401),
  domain: 'promo.soylent.test',
  complaintRate: { numerator: 1, denominator: 7, rate: null },
  complaintCoverage: { numerator: 7, denominator: 7, rate: 1 },
  bounceRate: { numerator: 1, denominator: 8, rate: null },
}

beforeEach(() => {
  worker.use(signedInStaff())
})

test('a Workspace viewer sees oversight metadata without privileged controls', async () => {
  worker.use(
    signedInStaff([StaffPermission.workspacesread]),
    getStaffInstanceGetLicenseMockHandler(staffLicense({ features: [StaffLicenseFeature.staff] })),
    getStaffWorkspacesListMockHandler(page([])),
    getStaffWorkspacesGetMockHandler({ ...HOOLI, sendCap: { perDay: null, sentLast24h: 3 } }),
  )

  const { screen } = await renderWithRouter(<ConsoleWorkspacePage />, MOUNT)

  await expect.element(screen.getByRole('heading', { name: 'Hooli' })).toBeInTheDocument()
  await expect.element(screen.getByRole('tab', { name: 'Audit log' })).not.toBeInTheDocument()
  await expect.element(screen.getByText('abuse report')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Lift suspension' }))
    .not.toBeInTheDocument()

  await screen.getByRole('tab', { name: 'Sending' }).click()
  await expect.element(screen.getByText('Sent in the last 24 hours: 3')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Set Send cap' })).not.toBeInTheDocument()

  await screen.getByRole('tab', { name: 'Abuse & holds' }).click()
  await expect
    .element(screen.getByRole('button', { name: 'Exempt from detector' }))
    .not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Set hold' })).not.toBeInTheDocument()
})

test('lists the audit log with a staff member shown as Sphericon staff', async () => {
  worker.use(
    getStaffWorkspacesGetMockHandler(HOOLI),
    getStaffWorkspaceAuditListMockHandler({
      items: [
        {
          id: testId(2),
          occurredAt: '2026-02-01T00:00:00Z',
          actor: { kind: 'staff', id: null, name: 'Sphericon staff' },
          action: 'workspace.suspend',
          target: { type: 'workspace', id: testId(5), name: 'Hooli' },
          credential: null,
          diff: null,
          requestId: null,
          ip: null,
          userAgent: null,
        },
      ],
      page: 1,
      pageSize: 25,
      totalItems: 1,
      totalPages: 1,
    }),
  )
  const { screen } = await renderWithRouter(<ConsoleWorkspacePage />, MOUNT)
  await screen.getByRole('tab', { name: 'Audit log' }).click()

  await expect.element(screen.getByText('Sphericon staff')).toBeInTheDocument()
  await expectAccessible()
  await expect
    .element(screen.getByRole('cell', { name: 'Suspended the workspace' }))
    .toBeInTheDocument()
})

test("opens the audit log's page of the route's search, of the contract's size", async () => {
  const asked: (string | null)[][] = []
  worker.use(
    getStaffWorkspacesGetMockHandler(HOOLI),
    http.get<{ workspaceId: string }>(
      getStaffWorkspaceAuditListUrl(':workspaceId'),
      ({ request }) => {
        const query = new URL(request.url).searchParams
        asked.push([query.get('page'), query.get('pageSize'), query.get('action')])
        return HttpResponse.json({
          items: [
            {
              id: testId(1),
              occurredAt: '2026-01-01T00:00:00Z',
              actor: { kind: 'user', id: testId(9), name: 'Peter' },
              action: 'tag.create',
              target: { type: 'tag', id: testId(12), name: 'vip' },
            },
          ],
          page: 2,
          pageSize: 25,
          totalItems: 26,
          totalPages: 2,
        })
      },
    ),
  )

  const { screen } = await renderWithRouter(
    <ConsoleWorkspacePage />,
    withSearch(MOUNT, { tab: 'audit', page: '2', action: 'tag.create' }),
  )

  await expect.element(screen.getByText('Peter')).toBeInTheDocument()
  expect(asked).toContainEqual(['2', '25', 'tag.create'])
})

test('a hold change in the audit log names the credential', async () => {
  worker.use(
    getStaffWorkspacesGetMockHandler(HOOLI),
    getStaffWorkspaceAuditListMockHandler({
      page: 1,
      pageSize: 25,
      totalItems: 1,
      totalPages: 1,
      items: [
        {
          diff: null,
          requestId: null,
          ip: null,
          userAgent: null,
          credential: null,
          id: testId(3),
          occurredAt: '2026-02-01T00:00:00Z',
          actor: { kind: 'service', id: testId(4), name: 'hold-service' },
          action: 'hold.create',
          target: { id: null, type: 'hold', name: 'review' },
        },
      ],
    }),
  )
  const { screen } = await renderWithRouter(<ConsoleWorkspacePage />, MOUNT)
  await screen.getByRole('tab', { name: 'Audit log' }).click()

  await expect.element(screen.getByText('hold-service')).toBeInTheDocument()
})

test('the audit log names a system actor and an API token by its name or its id', async () => {
  worker.use(
    getStaffWorkspacesGetMockHandler(HOOLI),
    getStaffWorkspaceAuditListMockHandler({
      page: 1,
      pageSize: 25,
      totalItems: 1,
      totalPages: 1,
      items: [
        {
          diff: null,
          requestId: null,
          ip: null,
          userAgent: null,
          credential: null,
          id: testId(5),
          occurredAt: '2026-02-01T00:00:00Z',
          actor: { id: null, name: null, kind: 'system' },
          action: 'workspace.suspend',
          target: { name: null, type: 'workspace', id: testId(1) },
        },
        {
          diff: null,
          requestId: null,
          ip: null,
          userAgent: null,
          credential: null,
          id: testId(4),
          occurredAt: '2026-02-01T00:00:00Z',
          actor: { name: null, kind: 'api_token', id: testId(7) },
          action: 'tag.create',
          target: { id: null, type: 'tag', name: 'vip' },
        },
        {
          diff: null,
          requestId: null,
          ip: null,
          userAgent: null,
          credential: null,
          id: testId(3),
          occurredAt: '2026-02-01T00:00:00Z',
          actor: { kind: 'api_token', id: testId(8), name: 'Zapier' },
          action: 'tag.delete',
          target: { id: null, name: null, type: 'tag' },
        },
      ],
    }),
  )
  const { screen } = await renderWithRouter(<ConsoleWorkspacePage />, MOUNT)
  await screen.getByRole('tab', { name: 'Audit log' }).click()

  await expect.element(screen.getByText('System', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText(`API token #${testId(7)}`)).toBeInTheDocument()
  await expect.element(screen.getByText('Zapier')).toBeInTheDocument()
  await expect.element(screen.getByText(`workspace #${testId(1)}`)).toBeInTheDocument()
  await expect.element(screen.getByText('tag vip')).toBeInTheDocument()
})

// What the actor acted with shows as on the workspace's own Audit log (ADR 0132): an Agent connection by
// its client's self-declared name and host, a Personal token by its name.
test('the audit log names the Agent connection or Personal token a User acted with', async () => {
  worker.use(
    getStaffWorkspacesGetMockHandler(HOOLI),
    getStaffWorkspaceAuditListMockHandler({
      page: 1,
      pageSize: 25,
      totalItems: 1,
      totalPages: 1,
      items: [
        {
          diff: null,
          requestId: null,
          ip: null,
          userAgent: null,
          id: testId(6),
          occurredAt: '2026-02-01T00:00:00Z',
          actor: { kind: 'user', id: testId(9), name: 'Lena Park' },
          credential: {
            kind: 'agent_connection',
            tokenId: testId(10),
            tokenName: 'Example Agent',
            clientName: 'Example Agent',
            clientHost: 'agent.example',
          },
          action: 'tag.create',
          target: { id: null, type: 'tag', name: 'vip' },
        },
        {
          diff: null,
          requestId: null,
          ip: null,
          userAgent: null,
          id: testId(5),
          occurredAt: '2026-02-01T00:00:00Z',
          actor: { kind: 'user', id: testId(9), name: 'Lena Park' },
          credential: {
            kind: 'personal_token',
            tokenId: testId(11),
            tokenName: 'deploy script',
            clientName: null,
            clientHost: null,
          },
          action: 'tag.delete',
          target: { id: null, type: 'tag', name: 'vip' },
        },
      ],
    }),
  )
  const { screen } = await renderWithRouter(<ConsoleWorkspacePage />, MOUNT)
  await screen.getByRole('tab', { name: 'Audit log' }).click()

  await expect.element(screen.getByText('via Example Agent (agent.example)')).toBeInTheDocument()
  await expect.element(screen.getByText('via Personal token deploy script')).toBeInTheDocument()
})

test('an empty audit log says so when its tab is opened', async () => {
  const requests: string[] = []
  worker.use(
    getStaffWorkspacesGetMockHandler(HOOLI),
    http.get<{ workspaceId: string }>(
      getStaffWorkspaceAuditListUrl(':workspaceId'),
      ({ params }) => {
        requests.push(params.workspaceId)
        return HttpResponse.json({ items: [], page: 1, pageSize: 25, totalItems: 0, totalPages: 0 })
      },
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleWorkspacePage />, MOUNT)
  await expect.element(screen.getByRole('tabpanel', { name: 'Overview' })).toBeVisible()
  expect(requests).toEqual([])
  await screen.getByRole('tab', { name: 'Audit log' }).click()

  await expect.element(screen.getByText('No recorded changes')).toBeInTheDocument()
  expect(requests).toEqual(['5'])
})

test('shows the metadata and who suspended the workspace, and why', async () => {
  worker.use(getStaffWorkspacesGetMockHandler(HOOLI))
  const { screen } = await renderWithRouter(<ConsoleWorkspacePage />, MOUNT)

  await expect.element(screen.getByRole('heading', { name: 'Hooli' })).toBeInTheDocument()
  await expect.element(screen.getByText('5', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Staff member op-fixture')).toBeInTheDocument()
  await expect.element(screen.getByText('abuse report')).toBeInTheDocument()
})

test('a workspace that is not suspended says so', async () => {
  worker.use(getStaffWorkspacesGetMockHandler({ ...HOOLI, suspension: null }))
  const { screen } = await renderWithRouter(<ConsoleWorkspacePage />, MOUNT)

  await expect.element(screen.getByText('Sending is not suspended')).toBeInTheDocument()
})

test('a non-staff actor shows its kind, not an id', async () => {
  worker.use(
    getStaffWorkspacesGetMockHandler({
      ...HOOLI,
      suspension: { at: '2026-02-01T00:00:00Z', actor: { id: null, kind: 'cli' }, reason: null },
    }),
  )
  const { screen } = await renderWithRouter(<ConsoleWorkspacePage />, MOUNT)

  await expect.element(screen.getByText('Command line')).toBeInTheDocument()
  await expect.element(screen.getByText('No reason given')).toBeInTheDocument()
})

test('an unknown workspace shows the error', async () => {
  worker.use(
    http.get<{ workspaceId: string }>(getStaffWorkspacesGetUrl(':workspaceId'), () =>
      problem(404, { detail: 'workspace not found' }),
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleWorkspacePage />, MOUNT)

  await expect.element(screen.getByText('workspace not found')).toBeInTheDocument()
})

test('shows the send volume and the rates with their counts per sending domain', async () => {
  worker.use(
    getStaffWorkspacesGetMockHandler({
      ...HOOLI,
      deliverability: {
        windowHours: 24,
        volumeFloor: 1000,
        complaintFloor: 1000,
        sendVolume: 1308,
        domains: [ABOVE_FLOOR],
      },
    }),
  )
  const { screen } = await renderWithRouter(<ConsoleWorkspacePage />, MOUNT)
  await screen.getByRole('tab', { name: 'Sending' }).click()

  await expect.element(screen.getByText('mail.soylent.test')).toBeInTheDocument()
  await expect.element(screen.getByText('0.25%')).toBeInTheDocument()
  await expect.element(screen.getByText('3 / 1,200')).toBeInTheDocument()
  await expect.element(screen.getByText('Covers 96% of deliveries')).toBeInTheDocument()
  await expect.element(screen.getByText('4.6%')).toBeInTheDocument()
  await expect.element(screen.getByText('1,308')).toBeInTheDocument()
  await expect.element(screen.getByText('Last 24 hours')).toBeInTheDocument()
})

test('a rate below its floor shows the notice and its counts, never a percentage', async () => {
  worker.use(
    getStaffWorkspacesGetMockHandler({
      ...HOOLI,
      deliverability: {
        windowHours: 24,
        volumeFloor: 1000,
        complaintFloor: 1000,
        sendVolume: 8,
        domains: [BELOW_FLOOR],
      },
    }),
  )
  const { screen } = await renderWithRouter(<ConsoleWorkspacePage />, MOUNT)
  await screen.getByRole('tab', { name: 'Sending' }).click()

  await expect.element(screen.getByText('promo.soylent.test')).toBeInTheDocument()
  await expect
    .element(screen.getByText('Not enough data (fewer than 1,000 sent)'))
    .toBeInTheDocument()
  await expect
    .element(
      screen.getByText(
        'Not enough data (fewer than 1,000 deliveries to providers that report complaints)',
      ),
    )
    .toBeInTheDocument()
  await expect.element(screen.getByText('1 / 8')).toBeInTheDocument()
  await expect.element(screen.getByText('1 / 7')).toBeInTheDocument()
})

test('a workspace with no sending domains says so', async () => {
  worker.use(getStaffWorkspacesGetMockHandler(HOOLI))
  const { screen } = await renderWithRouter(<ConsoleWorkspacePage />, MOUNT)
  await screen.getByRole('tab', { name: 'Sending' }).click()

  await expect.element(screen.getByText('No sending domains')).toBeInTheDocument()
})

test('suspending needs a reason, and sends it only after the confirm button', async () => {
  const suspended: unknown[] = []
  worker.use(
    getStaffWorkspacesGetMockHandler({ ...HOOLI, suspension: null }),
    http.post<{ workspaceId: string }, StaffSuspendInput>(
      getStaffWorkspacesSuspendUrl(':workspaceId'),
      async ({ request, params }) => {
        suspended.push({ id: params.workspaceId, body: await request.json() })
        return HttpResponse.json({ changed: true })
      },
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleWorkspacePage />, MOUNT)

  await screen.getByRole('button', { name: 'Suspend sending' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByRole('button', { name: 'Suspend sending' }).click()
  await expect.element(dialog.getByText('This field is required')).toBeInTheDocument()
  await expectAccessible()
  expect(suspended).toEqual([])

  await dialog.getByRole('textbox', { name: /Reason/ }).fill('  abuse report ')
  await dialog.getByRole('button', { name: 'Suspend sending' }).click()

  // The reason goes as it was typed: the server trims it.
  await expect.poll(() => suspended).toEqual([{ id: '5', body: { reason: '  abuse report ' } }])
})

test('lifting a suspension asks for confirmation first', async () => {
  const lifted: string[] = []
  worker.use(
    getStaffWorkspacesGetMockHandler(HOOLI),
    http.post<{ workspaceId: string }>(
      getStaffWorkspacesUnsuspendUrl(':workspaceId'),
      ({ params }) => {
        lifted.push(params.workspaceId)
        return HttpResponse.json({ changed: true })
      },
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleWorkspacePage />, MOUNT)

  await screen.getByRole('button', { name: 'Lift suspension' }).click()
  await expect
    .element(screen.getByRole('dialog').getByText('Lift the suspension?'))
    .toBeInTheDocument()
  await expectAccessible()
  expect(lifted).toEqual([])

  await screen.getByRole('dialog').getByRole('button', { name: 'Lift suspension' }).click()

  await expect.poll(() => lifted).toEqual(['5'])
})

test('a no-op says nothing changed', async () => {
  worker.use(
    getStaffWorkspacesGetMockHandler(HOOLI),
    getStaffWorkspacesUnsuspendMockHandler({ changed: false }),
  )
  const { screen } = await renderWithRouter(<ConsoleWorkspacePage />, MOUNT)

  await screen.getByRole('button', { name: 'Lift suspension' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Lift suspension' }).click()

  await expect
    .element(screen.getByText('Nothing changed: sending was not suspended'))
    .toBeInTheDocument()
})

test('shows that a workspace has no Send cap and sets one', async () => {
  const set: unknown[] = []
  worker.use(
    getStaffWorkspacesGetMockHandler({ ...HOOLI, sendCap: { perDay: null, sentLast24h: 3 } }),
    http.put<{ workspaceId: string }, StaffSendCapInput>(
      getStaffWorkspacesSetSendCapUrl(':workspaceId'),
      async ({ request, params }) => {
        set.push({ id: params.workspaceId, body: await request.json() })
        return HttpResponse.json({ changed: true })
      },
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleWorkspacePage />, MOUNT)
  await screen.getByRole('tab', { name: 'Sending' }).click()

  await expect
    .element(screen.getByText('No Send cap: only its Provider limits bound its sending'))
    .toBeInTheDocument()
  await expect.element(screen.getByText('Sent in the last 24 hours: 3')).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Set Send cap' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByRole('textbox', { name: /Messages per 24 hours/ }).fill('5000')
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => set).toEqual([{ id: '5', body: { perDay: 5000 } }])
  await expect.element(screen.getByText('Send cap saved')).toBeInTheDocument()
})

test('a Send cap outside the bounds is refused before anything is sent', async () => {
  const set: unknown[] = []
  worker.use(
    getStaffWorkspacesGetMockHandler({ ...HOOLI, sendCap: { perDay: null, sentLast24h: 3 } }),
    http.put<{ workspaceId: string }, StaffSendCapInput>(
      getStaffWorkspacesSetSendCapUrl(':workspaceId'),
      recording(set, { changed: true }),
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleWorkspacePage />, MOUNT)
  await screen.getByRole('tab', { name: 'Sending' }).click()

  await screen.getByRole('button', { name: 'Set Send cap' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByRole('button', { name: 'Save' }).click()
  await expect
    .element(dialog.getByText('Enter a whole number from 1 to 100,000,000'))
    .toBeInTheDocument()
  await expectAccessible()
  await dialog.getByRole('textbox', { name: /Messages per 24 hours/ }).fill('0')
  await dialog.getByRole('button', { name: 'Save' }).click()
  await expect
    .element(dialog.getByText('Enter a whole number from 1 to 100,000,000'))
    .toBeInTheDocument()
  expect(set).toEqual([])
})

test('shows a workspace Send cap and removes it only after the confirm button', async () => {
  const cleared: string[] = []
  worker.use(
    getStaffWorkspacesGetMockHandler({ ...HOOLI, sendCap: { perDay: 5000, sentLast24h: 1200 } }),
    http.delete<{ workspaceId: string }>(
      getStaffWorkspacesClearSendCapUrl(':workspaceId'),
      ({ params }) => {
        cleared.push(params.workspaceId)
        return HttpResponse.json({ changed: true })
      },
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleWorkspacePage />, MOUNT)
  await screen.getByRole('tab', { name: 'Sending' }).click()

  await expect.element(screen.getByText('5,000 messages per 24 hours')).toBeInTheDocument()
  await expect
    .element(screen.getByText('Sent in the last 24 hours: 1,200 of 5,000'))
    .toBeInTheDocument()
  await screen.getByRole('button', { name: 'Remove Send cap' }).click()
  await expect
    .element(screen.getByRole('dialog').getByText('Remove the Send cap?'))
    .toBeInTheDocument()
  expect(cleared).toEqual([])

  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Remove Send cap' }).click()

  await expect.poll(() => cleared).toEqual(['5'])
})

test('an instance without Send caps shows no Send cap', async () => {
  worker.use(getStaffWorkspacesGetMockHandler(HOOLI))
  const { screen } = await renderWithRouter(<ConsoleWorkspacePage />, MOUNT)
  await screen.getByRole('tab', { name: 'Sending' }).click()

  await expect.element(screen.getByText('Hooli')).toBeInTheDocument()
  await expect.element(screen.getByText('Send cap', { exact: true })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Set Send cap' })).not.toBeInTheDocument()
})

test('lists active hold details and offers actions for the current Staff member’s hold', async () => {
  worker.use(
    getStaffWorkspacesGetMockHandler({
      ...HOOLI,
      holds: [
        {
          actionUrl: null,
          id: testId(1),
          key: 'k1',
          reasonCode: 'review',
          message: 'Sending is paused for now.',
          createdAt: '2026-03-01T00:00:00Z',
          expiresAt: '2026-03-08T00:00:00Z',
          setBy: 'ops@example.com',
          setByCurrentStaff: true,
        },
        {
          actionUrl: null,
          id: testId(2),
          key: 'k2',
          reasonCode: 'quota_reached',
          message: 'Quota reached.',
          createdAt: '2026-03-01T00:00:00Z',
          expiresAt: '2026-03-08T00:00:00Z',
          setBy: 'service-b',
        },
      ],
    }),
  )
  const { screen } = await renderWithRouter(<ConsoleWorkspacePage />, MOUNT)
  await screen.getByRole('tab', { name: 'Abuse & holds' }).click()

  await expect.element(screen.getByRole('heading', { name: 'Staff holds' })).toBeInTheDocument()
  await expect.element(screen.getByText('k1', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('review', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Sending is paused for now.')).toBeInTheDocument()
  await expect.element(screen.getByText('ops@example.com', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('quota_reached', { exact: true })).toBeInTheDocument()

  const ownHold = screen.getByRole('row', { name: /k1/ })
  const serviceHold = screen.getByRole('row', { name: /k2/ })
  await expect
    .element(serviceHold.getByRole('button', { name: 'More actions' }))
    .not.toBeInTheDocument()
  await ownHold.getByRole('button', { name: 'More actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Renew hold' })).toBeInTheDocument()
  await expect.element(screen.getByRole('menuitem', { name: 'Clear hold' })).toBeInTheDocument()
})

test('a workspace without holds says so', async () => {
  worker.use(getStaffWorkspacesGetMockHandler(HOOLI))
  const { screen } = await renderWithRouter(<ConsoleWorkspacePage />, MOUNT)
  await screen.getByRole('tab', { name: 'Abuse & holds' }).click()

  await expect.element(screen.getByText('No active holds')).toBeInTheDocument()
})

test('shows the warning the detector computes now and when the owners were last told', async () => {
  worker.use(
    getStaffWorkspacesGetMockHandler({
      ...HOOLI,
      suspension: null,
      warned: true,
      abuse: {
        freezeNotifiedAt: null,
        exempt: false,
        warning: {
          domain: 'mail.hooli.test',
          metric: 'complaint',
          rate: 0.0015,
          count: 3,
          total: 2000,
        },
        clearedAt: '2026-02-02T00:00:00Z',
        warningNotifiedAt: '2026-02-03T00:00:00Z',
      },
    }),
  )

  const { screen } = await renderWithRouter(<ConsoleWorkspacePage />, MOUNT)
  await screen.getByRole('tab', { name: 'Abuse & holds' }).click()

  await expect
    .element(screen.getByText('Complaint rate 0.15% on mail.hooli.test (3 of 2,000 in 7 days)'))
    .toBeInTheDocument()
  await expect.element(screen.getByText('Owners told of freeze')).toBeInTheDocument()
  await expect.element(screen.getByText('Never', { exact: true })).toBeInTheDocument()
})

test('exempting asks for confirmation first, then calls the API', async () => {
  const exempted: string[] = []
  worker.use(
    getStaffWorkspacesGetMockHandler(HOOLI),
    http.post<{ workspaceId: string }>(
      getStaffWorkspacesExemptUrl(':workspaceId'),
      ({ params }) => {
        exempted.push(params.workspaceId)
        return HttpResponse.json({ changed: true })
      },
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleWorkspacePage />, MOUNT)
  await screen.getByRole('tab', { name: 'Abuse & holds' }).click()

  await screen.getByRole('button', { name: 'Exempt from detector' }).click()
  await expect
    .element(screen.getByRole('dialog').getByText('Exempt this Workspace?'))
    .toBeInTheDocument()
  expect(exempted).toEqual([])

  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Exempt from detector' }).click()

  await expect.poll(() => exempted).toEqual(['5'])
})

test('an exempt workspace offers to police it again', async () => {
  const policed: string[] = []
  worker.use(
    getStaffWorkspacesGetMockHandler({
      ...HOOLI,
      exempt: true,
      abuse: {
        clearedAt: null,
        warningNotifiedAt: null,
        freezeNotifiedAt: null,
        warning: null,
        exempt: true,
      },
    }),
    http.post<{ workspaceId: string }>(
      getStaffWorkspacesUnexemptUrl(':workspaceId'),
      ({ params }) => {
        policed.push(params.workspaceId)
        return HttpResponse.json({ changed: true })
      },
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleWorkspacePage />, MOUNT)
  await screen.getByRole('tab', { name: 'Abuse & holds' }).click()

  await expect
    .element(
      screen.getByRole('tabpanel', { name: 'Abuse & holds' }).getByText('Exempt', { exact: true }),
    )
    .toBeInTheDocument()
  await screen.getByRole('button', { name: 'Police again' }).click()
  await expect.element(screen.getByRole('dialog')).toBeVisible()
  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Police again' }).click()

  await expect.poll(() => policed).toEqual(['5'])
})
