import { http, HttpResponse } from 'msw'
import type { PathParams } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import { ProblemCode, StaffPermission } from '../generated/staff-orval/models.ts'
import type {
  StaffActivityDestination,
  StaffActivityDestinationInput,
  StaffInstanceState,
  StaffInstanceTelemetryInput,
  StaffInstanceSignUpInput,
} from '../generated/staff-orval/models.ts'
import {
  getStaffInstanceListAuditEntriesMockHandler,
  getStaffInstanceGetActivityDestinationMockHandler,
  getStaffInstanceGetLicenseMockHandler,
  getStaffInstanceGetEmailFiguresMockHandler,
  getStaffInstanceGetStateMockHandler,
  getStaffInstanceGetWriteOptionsMockHandler,
} from '../generated/staff-orval/staffmember-instance/staffmember-instance.msw.ts'
import {
  getStaffInstanceGetActivityDestinationUrl,
  getStaffInstanceListActivityWorkspacesUrl,
  getStaffInstanceSetActivityDestinationUrl,
  getStaffInstanceGetStateUrl,
  getStaffInstanceSetTelemetryUrl,
  getStaffInstanceSetSignUpUrl,
  getStaffInstanceClearDefaultSendCapUrl,
  getStaffInstanceClearActivityDestinationUrl,
  getStaffInstanceListAuditEntriesUrl,
} from '../generated/staff-orval/staffmember-instance/staffmember-instance.ts'
import { Route as consoleInstanceRoute } from '../routes/console/_authed/instance.tsx'
import { answerOf } from '../test/answers.ts'
import { expectAccessible } from '../test/expectAccessible.ts'
import { staffLicense, testId } from '../test/payloads.ts'
import { staffProblem as problem } from '../test/problem.ts'
import { requestTarget } from '../test/recording.ts'
import { renderApp, renderWithRouter } from '../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../test/routeMount.ts'
import { signedInStaff } from '../test/staffSession.ts'
import { worker } from '../test/worker.ts'
import { ConsoleInstancePage } from './instance.tsx'

const PAGE = routeMount(consoleInstanceRoute)
const SWITCH = 'Send the anonymous usage report'

const state = (over: Partial<StaffInstanceState> = {}): StaffInstanceState => ({
  build: { version: 'dev', line: 'sphericon dev (commit unknown, built unknown)' },
  telemetry: { enabled: true, locked: false },
  noticeAcknowledged: true,
  telemetrySchemaUrl: 'https://docs.example.test/telemetry-schema',
  signUp: { open: false, modeDefault: false, set: false },
  ...over,
})

beforeEach(() => {
  worker.use(
    signedInStaff(),
    getStaffInstanceListAuditEntriesMockHandler({
      items: [],
      page: 1,
      pageSize: 25,
      totalItems: 0,
      totalPages: 0,
    }),
    getStaffInstanceGetActivityDestinationMockHandler({}),
    getStaffInstanceGetLicenseMockHandler(staffLicense()),
    getStaffInstanceGetEmailFiguresMockHandler({ accepted: 0, unconfirmed: 0 }),
  )
})

test('the activity destination suggests workspaces for the typed search', async () => {
  const acme = { name: 'Acme', id: testId(101) }
  const globex = { name: 'Globex', id: testId(102) }
  let current: StaffActivityDestination = { workspace: acme }
  const searches: (string | null)[] = []
  const idResult = Promise.withResolvers<Response>()
  const results = new Map<string | null, Response | Promise<Response>>([
    ['Glob', HttpResponse.json({ items: [globex] })],
    ['00102', idResult.promise],
  ])
  worker.use(
    getStaffInstanceGetStateMockHandler(state()),
    http.get(getStaffInstanceGetActivityDestinationUrl(), () => HttpResponse.json(current)),
    http.get(getStaffInstanceListActivityWorkspacesUrl(), async ({ request }) => {
      const search = new URL(request.url).searchParams.get('search')
      searches.push(search)
      return answerOf(results, search)
    }),
    http.put<PathParams, StaffActivityDestinationInput>(
      getStaffInstanceSetActivityDestinationUrl(),
      async ({ request }) => {
        const body = await request.json()
        expect(body).toEqual({ workspaceId: globex.id })
        current = { workspace: globex }
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleInstancePage />, PAGE)
  const destination = screen.getByRole('combobox', { name: 'Destination workspace' })
  await destination.click()
  await expect.element(destination).toHaveValue('Acme (101)')
  expect(screen.getByRole('option').query()).toBeNull()

  await destination.fill('Glob')
  const suggestion = screen.getByRole('option', { name: 'Globex (102)' })
  await expect.element(suggestion).toBeVisible()

  await destination.fill(' 00102 ')
  await expect.poll(() => searches).toEqual(['Glob', '00102'])
  expect(suggestion.query()).toBeNull()
  idResult.resolve(HttpResponse.json({ items: [globex] }))
  await expect.element(suggestion).toBeVisible()
  await suggestion.click()
  await expect.element(destination).toHaveValue('Globex (102)')
  await screen.getByRole('button', { name: 'Save destination' }).click()

  await expect.element(screen.getByText('Recording in Globex (102)')).toBeVisible()
  expect(searches).toEqual(['Glob', '00102'])
})

test('a Staff member switches the report off', async () => {
  let current = state()
  worker.use(
    http.get(getStaffInstanceGetStateUrl(), () => HttpResponse.json(current)),
    http.put<PathParams, StaffInstanceTelemetryInput>(
      getStaffInstanceSetTelemetryUrl(),
      async ({ request }) => {
        const { enabled } = await request.json()
        current = state({ telemetry: { enabled, locked: false } })
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleInstancePage />, PAGE)
  const toggle = screen.getByRole('switch', { name: SWITCH })
  await expect.element(toggle).toBeChecked()
  await expectAccessible()

  await toggle.click()

  await expect.element(toggle).not.toBeChecked()
})

test('a Staff member opens sign-up', async () => {
  let current = state()
  const bodies: unknown[] = []
  worker.use(
    http.get(getStaffInstanceGetStateUrl(), () => HttpResponse.json(current)),
    http.put<PathParams, StaffInstanceSignUpInput>(
      getStaffInstanceSetSignUpUrl(),
      async ({ request }) => {
        const body = await request.json()
        bodies.push(body)
        current = state({ signUp: { open: body.open, modeDefault: false, set: true } })
        return HttpResponse.json(current.signUp)
      },
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleInstancePage />, PAGE)
  const toggle = screen.getByRole('switch', { name: 'Anyone can sign up' })
  await expect.element(toggle).not.toBeChecked()

  await toggle.click()

  await expect.element(toggle).toBeChecked()
  expect(bodies).toEqual([{ open: true }])
})

test('shows the default Send cap and removes it only after the confirm button', async () => {
  const clearRequests: string[] = []
  worker.use(
    getStaffInstanceGetStateMockHandler(state({ defaultSendCap: { perDay: 2000 } })),
    http.delete(getStaffInstanceClearDefaultSendCapUrl(), ({ request }) => {
      clearRequests.push(requestTarget(request))
      return HttpResponse.json({ changed: true, defaultSendCap: { perDay: null } })
    }),
  )
  const { screen } = await renderWithRouter(<ConsoleInstancePage />, PAGE)

  await expect.element(screen.getByText('2,000 messages per 24 hours')).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Remove default' }).click()
  await expect
    .element(screen.getByRole('dialog').getByText('Remove the default Send cap?'))
    .toBeInTheDocument()
  await expectAccessible()
  expect(clearRequests).toEqual([])

  await screen.getByRole('dialog').getByRole('button', { name: 'Remove default' }).click()

  await expect.poll(() => clearRequests).toEqual(['DELETE /ui-staff/instance/default-send-cap'])
})

test('the Instance audit log says from what to what a setting changed', async () => {
  worker.use(
    getStaffInstanceGetStateMockHandler(state({ defaultSendCap: { perDay: 2000 } })),
    getStaffInstanceListAuditEntriesMockHandler({
      page: 1,
      pageSize: 25,
      totalItems: 1,
      totalPages: 1,
      items: [
        {
          id: testId(2),
          occurredAt: '2026-10-31T12:00:00Z',
          actor: { id: testId(7), email: 'ops@example.com' },
          action: 'instance.default_send_cap_change',
          diff: { default_send_cap: { from: 500, to: 2000 } },
        },
        {
          id: testId(1),
          occurredAt: '2026-10-30T12:00:00Z',
          actor: { id: testId(7), email: 'ops@example.com' },
          action: 'instance.default_send_cap_change',
          diff: { default_send_cap: { to: 500 } },
        },
      ],
    }),
  )
  const { screen } = await renderWithRouter(<ConsoleInstancePage />, PAGE)

  await expect.element(screen.getByText('default_send_cap: 500 → 2000')).toBeInTheDocument()
  await expect.element(screen.getByText('default_send_cap: none → 500')).toBeInTheDocument()
})

test('a Staff member with just the destination grant opens its editor from the Staff console', async () => {
  worker.use(signedInStaff([StaffPermission.instance_activity_destinationwrite]))
  const { screen } = await renderApp('/console')

  await screen.getByRole('button', { name: 'Toggle navigation' }).click()
  await screen.getByRole('link', { name: 'Instance', exact: true }).click()
  await expect.element(screen.getByText('Activity collection is off')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('combobox', { name: 'Destination workspace' }))
    .toBeInTheDocument()
  await expect.element(screen.getByRole('switch', { name: SWITCH })).not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('heading', { name: 'Instance audit log' }))
    .not.toBeInTheDocument()
  await expectAccessible()
})

const acme = { id: testId(21), name: 'Acme' }

test('an Instance settings writer can make changes without reading settings', async () => {
  const reads: string[] = []
  const writes: boolean[] = []
  worker.use(
    signedInStaff([StaffPermission.instance_settingswrite]),
    http.get(getStaffInstanceGetStateUrl(), ({ request }) => {
      reads.push(request.url)
      return problem(403)
    }),
    getStaffInstanceGetWriteOptionsMockHandler({
      telemetryEditable: true,
      noticeAvailable: true,
      defaultSendCapAvailable: true,
    }),
    http.put<PathParams, StaffInstanceTelemetryInput>(
      getStaffInstanceSetTelemetryUrl(),
      async ({ request }) => {
        const { enabled } = await request.json()
        writes.push(enabled)
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleInstancePage />, PAGE)
  await screen.getByRole('button', { name: 'Disable usage report' }).click()

  await expect.poll(() => writes).toEqual([false])
  await expect.element(screen.getByRole('button', { name: 'Set default' })).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Remove default' })).toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Acknowledge usage report notice' }))
    .toBeVisible()
  expect(reads).toEqual([])
})

test('a permission refusal does not prompt for Staff session confirmation', async () => {
  worker.use(
    signedInStaff([StaffPermission.instance_activity_destinationwrite]),
    getStaffInstanceGetActivityDestinationMockHandler({ workspace: acme }),
    http.delete(getStaffInstanceClearActivityDestinationUrl(), () =>
      problem(403, {
        code: ProblemCode.permission_required,
        detail: 'Your Staff permissions have changed.',
      }),
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleInstancePage />, PAGE)

  await screen.getByRole('button', { name: 'Stop collecting' }).click()

  await expect.element(screen.getByText('Your Staff permissions have changed.')).toBeInTheDocument()
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
  await expect.element(screen.getByText(/Recording in Acme/)).toBeInTheDocument()
})

// The Instance audit log pages by the route's search (ADR 0342): a page opens from a link, moves by
// the URL, and a change of the action starts again from the first page.
test("pages the Instance audit log by the route's search, and an action change returns to the first page", async () => {
  const asked: (string | null)[][] = []
  worker.use(
    getStaffInstanceGetStateMockHandler(state()),
    http.get(getStaffInstanceListAuditEntriesUrl(), ({ request }) => {
      const query = new URL(request.url).searchParams
      asked.push([query.get('page'), query.get('pageSize'), query.get('action')])
      return HttpResponse.json({
        page: Number(query.get('page')),
        pageSize: 25,
        totalItems: 60,
        totalPages: 3,
        items: [
          {
            id: testId(2),
            occurredAt: '2026-10-31T12:00:00Z',
            actor: { id: testId(7), email: `ops-${query.get('page')}@example.com` },
            action: 'instance.default_send_cap_change',
            diff: { default_send_cap: { from: 500, to: 2000 } },
          },
        ],
      })
    }),
  )

  const { screen, router } = await renderWithRouter(
    <ConsoleInstancePage />,
    withSearch(PAGE, { page: '2' }),
  )
  await expect.element(screen.getByText('ops-2@example.com')).toBeVisible()
  // The sections above the log load on their own and push it down, which would hide an open list.
  await expect.element(screen.getByRole('heading', { name: 'Sign-up' })).toBeVisible()
  await expect
    .element(screen.getByRole('region', { name: 'Email in the last 30 days' }))
    .toBeVisible()
  await expect.element(screen.getByRole('heading', { name: 'Instance activity' })).toBeVisible()
  expect(asked).toContainEqual(['2', '25', null])

  // The router scrolls to the top as it reports the page rendered, which may come after the page's rows:
  // the filter leaves the screen then, and a list opened before it hides. It scrolls before it tells a
  // later subscriber.
  const rendered: unknown[] = []
  router.subscribe('onRendered', ({ toLocation }) => {
    rendered.push(toLocation.search)
  })

  await screen.getByRole('button', { name: 'Next page' }).click()

  await expect.element(screen.getByText('ops-3@example.com')).toBeVisible()
  await expect.poll(() => rendered).toContainEqual({ page: 3 })
  expect(asked).toContainEqual(['3', '25', null])

  await screen.getByRole('button', { name: 'Action', exact: true }).click()
  await screen.getByRole('option', { name: /default Send cap/i }).click()

  await expect.poll(() => asked).toContainEqual(['1', '25', 'instance.default_send_cap_change'])
  expect(router.state.location.search).toEqual({ action: 'instance.default_send_cap_change' })
})
