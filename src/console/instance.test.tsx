import { http, HttpResponse } from 'msw'
import type { PathParams } from 'msw'
import { beforeEach, expect, test, vi } from 'vitest'

import {
  ProblemCode,
  StaffInstanceTelemetryLock,
  StaffPermission,
} from '../generated/staff-orval/models.ts'
import type {
  StaffActivityDestination,
  StaffActivityDestinationInput,
  StaffDefaultSendCapInput,
  StaffInstanceState,
  StaffInstanceTelemetryInput,
  StaffInstanceSignUpInput,
  StaffReconfirmTOTPInput,
} from '../generated/staff-orval/models.ts'
import { getStaffSessionTotpConfirmationCreateUrl } from '../generated/staff-orval/staffmember-auth/staffmember-auth.ts'
import {
  getStaffInstanceListAuditEntriesMockHandler,
  getStaffInstanceGetActivityDestinationMockHandler,
  getStaffInstanceGetLicenseMockHandler,
  getStaffInstanceGetEmailFiguresMockHandler,
  getStaffInstanceGetStateMockHandler,
  getStaffInstanceGetWriteOptionsMockHandler,
  getStaffInstanceListActivityWorkspacesMockHandler,
} from '../generated/staff-orval/staffmember-instance/staffmember-instance.msw.ts'
import {
  getStaffInstanceGetActivityDestinationUrl,
  getStaffInstanceListActivityWorkspacesUrl,
  getStaffInstanceSetActivityDestinationUrl,
  getStaffInstanceGetStateUrl,
  getStaffInstanceSetTelemetryUrl,
  getStaffInstanceSetSignUpUrl,
  getStaffInstanceAcknowledgeNoticeUrl,
  getStaffInstanceSetDefaultSendCapUrl,
  getStaffInstanceClearDefaultSendCapUrl,
  getStaffInstanceClearActivityDestinationUrl,
  getStaffInstanceListAuditEntriesUrl,
} from '../generated/staff-orval/staffmember-instance/staffmember-instance.ts'
import { Route as consoleInstanceRoute } from '../routes/console/_authed/instance.tsx'
import { answerOf, inTurn } from '../test/answers.ts'
import { expectAccessible } from '../test/expectAccessible.ts'
import { staffLicense, testId } from '../test/payloads.ts'
import { staffProblem as problem } from '../test/problem.ts'
import { recording, requestTarget } from '../test/recording.ts'
import { renderApp, renderWithRouter } from '../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../test/routeMount.ts'
import {
  confirmStaffSession,
  reconfirmationRequired,
  signedInStaff,
  staffSessionDialog,
} from '../test/staffSession.ts'
import { worker } from '../test/worker.ts'
import { ConsoleInstancePage } from './instance.tsx'
import { InstanceNotice } from './InstanceNotice.tsx'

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

test('the email card shows the exact accepted and Unconfirmed counts and says Unconfirmed is not accepted', async () => {
  worker.use(
    getStaffInstanceGetStateMockHandler(state()),
    getStaffInstanceGetEmailFiguresMockHandler({ accepted: 12345, unconfirmed: 7 }),
  )
  const { screen } = await renderWithRouter(<ConsoleInstancePage />, PAGE)

  const section = screen.getByRole('region', { name: 'Email in the last 30 days' })
  await expect
    .element(section.getByRole('article', { name: 'Accepted' }).getByText('12,345'))
    .toBeVisible()
  await expect
    .element(section.getByRole('article', { name: 'Unconfirmed' }).getByText('7'))
    .toBeVisible()
  await expect.element(section.getByText(/Unconfirmed is not counted as accepted/)).toBeVisible()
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
  await expect.element(screen.getByText('Usage report setting saved')).toBeInTheDocument()
})

test('the Sign-up card shows the switch and the default of the Mode, and a Staff member opens sign-up', async () => {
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
  await expect
    .element(screen.getByText('Following the default of this deployment: closed'))
    .toBeInTheDocument()
  expect(screen.getByText('Open sign-up on a self-hosted instance').query()).toBeNull()

  await toggle.click()

  await expect.element(toggle).toBeChecked()
  expect(bodies).toEqual([{ open: true }])
  await expect
    .element(screen.getByText('Set by a Staff member (the default of this deployment is closed)'))
    .toBeInTheDocument()
  await expect.element(screen.getByText('Open sign-up on a self-hosted instance')).toBeVisible()
})

test('the Sign-up card warns only of an open sign-up on a self-hosted Instance', async () => {
  worker.use(
    getStaffInstanceGetStateMockHandler(
      state({ signUp: { open: true, modeDefault: true, set: false } }),
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleInstancePage />, PAGE)

  await expect
    .element(screen.getByText('Following the default of this deployment: open'))
    .toBeInTheDocument()
  expect(screen.getByText('Open sign-up on a self-hosted instance').query()).toBeNull()
})

test('a Staff member without the write permission sees the Sign-up switch but cannot set it', async () => {
  worker.use(
    signedInStaff([StaffPermission.instance_settingsread]),
    getStaffInstanceGetStateMockHandler(state()),
  )
  const { screen } = await renderWithRouter(<ConsoleInstancePage />, PAGE)

  await expect.element(screen.getByRole('switch', { name: 'Anyone can sign up' })).toBeDisabled()
})

test('SPHERICON_DO_NOT_TRACK locks the setting off and says why', async () => {
  worker.use(
    getStaffInstanceGetStateMockHandler(
      state({
        telemetry: {
          enabled: false,
          locked: true,
          lockedBy: StaffInstanceTelemetryLock.do_not_track,
        },
      }),
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleInstancePage />, PAGE)

  const toggle = screen.getByRole('switch', { name: SWITCH })
  await expect.element(toggle).toBeDisabled()
  await expect.element(toggle).not.toBeChecked()
  await expect
    .element(screen.getByText(/SPHERICON_DO_NOT_TRACK environment variable/))
    .toBeInTheDocument()
})

test('a Staff member copies the build of the instance for a bug report', async () => {
  const line = 'sphericon 0.4.2 (commit abc1234, built 2026-10-18T10:00:00Z)'
  const writeText = vi.spyOn(navigator.clipboard, 'writeText').mockResolvedValue()
  worker.use(
    getStaffInstanceGetStateMockHandler(
      state({
        build: { version: '0.4.2', commit: 'abc1234', builtAt: '2026-10-18T10:00:00Z', line },
      }),
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleInstancePage />, PAGE)

  await expect.element(screen.getByText('abc1234', { exact: true })).toBeVisible()
  await screen.getByRole('button', { name: 'Copy build details' }).click()

  await expect.poll(() => writeText.mock.calls).toEqual([[line]])
})

test('the page tells of a newer release and of an expired license key', async () => {
  worker.use(
    getStaffInstanceGetStateMockHandler(
      state({
        latestRelease: '0.4.0',
        build: { version: '0.3.1', line: 'sphericon 0.3.1 (commit unknown, built unknown)' },
      }),
    ),
    getStaffInstanceGetLicenseMockHandler(staffLicense({ expiredAt: '2026-06-01T00:00:00Z' })),
  )
  const { screen } = await renderWithRouter(<ConsoleInstancePage />, PAGE)

  await expect.element(screen.getByText(/Version 0\.4\.0 of Sphericon/)).toBeInTheDocument()
  await expect.element(screen.getByText(/this instance runs 0\.3\.1/)).toBeInTheDocument()
  await expect.element(screen.getByText('The license key has expired')).toBeInTheDocument()
})

test('the notice shows until a Staff member acknowledges it', async () => {
  let current = state({ noticeAcknowledged: false })
  worker.use(
    http.get(getStaffInstanceGetStateUrl(), () => HttpResponse.json(current)),
    http.post(getStaffInstanceAcknowledgeNoticeUrl(), () => {
      current = state({ noticeAcknowledged: true })
      return new HttpResponse(null, { status: 204 })
    }),
  )
  const { screen } = await renderWithRouter(<InstanceNotice />)

  await expect.element(screen.getByText('Anonymous usage report')).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Got it' }).click()

  await expect.element(screen.getByText('Anonymous usage report')).not.toBeInTheDocument()
})

test('the notice is not shown while the environment keeps the report off', async () => {
  worker.use(
    getStaffInstanceGetStateMockHandler(
      state({
        noticeAcknowledged: false,
        telemetry: {
          enabled: false,
          locked: true,
          lockedBy: StaffInstanceTelemetryLock.environment,
        },
      }),
    ),
  )
  const { screen } = await renderWithRouter(<InstanceNotice />)

  await expect.poll(() => screen.getByText('Anonymous usage report').query()).toBeNull()
})

test('an instance without Send caps shows no default Send cap and no warning', async () => {
  worker.use(getStaffInstanceGetStateMockHandler(state()))
  const { screen } = await renderWithRouter(<ConsoleInstancePage />, PAGE)

  await expect.element(screen.getByRole('switch', { name: SWITCH })).toBeInTheDocument()
  expect(screen.getByText('Default Send cap').query()).toBeNull()
  expect(screen.getByText('No default Send cap').query()).toBeNull()
})

test('warns while no default Send cap is set, and a Staff member sets one', async () => {
  let current = state({ defaultSendCap: { perDay: null } })
  const set: StaffDefaultSendCapInput[] = []
  worker.use(
    http.get(getStaffInstanceGetStateUrl(), () => HttpResponse.json(current)),
    http.put<PathParams, StaffDefaultSendCapInput>(
      getStaffInstanceSetDefaultSendCapUrl(),
      async ({ request }) => {
        const body = await request.json()
        set.push(body)
        current = state({ defaultSendCap: { perDay: body.perDay } })
        return HttpResponse.json({ changed: true, defaultSendCap: { perDay: body.perDay } })
      },
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleInstancePage />, PAGE)

  await expect.element(screen.getByText('No default Send cap')).toBeInTheDocument()
  await expect
    .element(screen.getByText(/New workspaces have no Send cap\. Set a default/))
    .toBeInTheDocument()
  await screen.getByRole('button', { name: 'Set default' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByRole('textbox', { name: /Messages per 24 hours/ }).fill('5000')
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => set).toEqual([{ perDay: 5000 }])
  await expect.element(screen.getByText('Default Send cap saved')).toBeInTheDocument()
  await expect.element(screen.getByText('5,000 messages per 24 hours')).toBeInTheDocument()
  await expect.element(screen.getByText('No default Send cap')).not.toBeInTheDocument()
})

test('a default Send cap outside the bounds is refused before anything is sent', async () => {
  const set: unknown[] = []
  worker.use(
    getStaffInstanceGetStateMockHandler(state({ defaultSendCap: { perDay: null } })),
    http.put<PathParams, StaffDefaultSendCapInput>(
      getStaffInstanceSetDefaultSendCapUrl(),
      recording(set, { changed: true, defaultSendCap: { perDay: 1 } }),
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleInstancePage />, PAGE)

  await screen.getByRole('button', { name: 'Set default' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByRole('textbox', { name: /Messages per 24 hours/ }).fill('0')
  await dialog.getByRole('button', { name: 'Save' }).click()
  await expect
    .element(dialog.getByText('Enter a whole number from 1 to 100,000,000'))
    .toBeInTheDocument()
  expect(set).toEqual([])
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
  expect(screen.getByText('No default Send cap').query()).toBeNull()
  await screen.getByRole('button', { name: 'Remove default' }).click()
  await expect
    .element(screen.getByRole('dialog').getByText('Remove the default Send cap?'))
    .toBeInTheDocument()
  await expectAccessible()
  expect(clearRequests).toEqual([])

  await screen.getByRole('dialog').getByRole('button', { name: 'Remove default' }).click()

  await expect.poll(() => clearRequests).toEqual(['DELETE /ui-staff/instance/default-send-cap'])
  await expect.element(screen.getByText('Default Send cap removed')).toBeInTheDocument()
})

test('the Instance audit log says who changed which setting from what to what', async () => {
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

  const latest = screen.getByRole('row').filter({ hasText: 'default_send_cap: 500 → 2000' })
  const first = screen.getByRole('row').filter({ hasText: 'default_send_cap: none → 500' })
  await expect.element(latest.getByText('Changed the default Send cap')).toBeInTheDocument()
  await expect.element(first.getByText('Changed the default Send cap')).toBeInTheDocument()
  await expect.element(latest.getByText('ops@example.com')).toBeInTheDocument()
  await expect.element(first.getByText('ops@example.com')).toBeInTheDocument()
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

test('Instance settings permission leaves the destination editor unavailable', async () => {
  worker.use(
    signedInStaff([StaffPermission.instance_settingsread, StaffPermission.instance_settingswrite]),
    getStaffInstanceGetStateMockHandler(state()),
    http.get(getStaffInstanceGetActivityDestinationUrl(), inTurn<Response>()),
  )
  const { screen } = await renderWithRouter(<ConsoleInstancePage />, PAGE)

  await expect.element(screen.getByRole('switch', { name: SWITCH })).toBeEnabled()
  await expect
    .element(screen.getByRole('combobox', { name: 'Destination workspace' }))
    .not.toBeInTheDocument()
  await expectAccessible()
})

test('Staff can save and clear the destination after confirming each stale session request', async () => {
  let current: StaffActivityDestination = {}
  const save = inTurn<(input: StaffActivityDestinationInput) => Response>(
    () => reconfirmationRequired,
    () => (input) => {
      current = { workspace: answerOf(new Map([[acme.id, acme]]), input.workspaceId) }
      return new HttpResponse(null, { status: 204 })
    },
  )
  worker.use(
    signedInStaff([StaffPermission.instance_activity_destinationwrite]),
    http.get(getStaffInstanceGetActivityDestinationUrl(), () => HttpResponse.json(current)),
    getStaffInstanceListActivityWorkspacesMockHandler({ items: [acme] }),
    http.put<PathParams, StaffActivityDestinationInput>(
      getStaffInstanceSetActivityDestinationUrl(),
      async ({ request }) => save()(await request.json()),
    ),
    http.delete(
      getStaffInstanceClearActivityDestinationUrl(),
      inTurn(reconfirmationRequired, () => {
        current = {}
        return new HttpResponse(null, { status: 204 })
      }),
    ),
    http.post<PathParams, StaffReconfirmTOTPInput>(
      getStaffSessionTotpConfirmationCreateUrl(),
      () => new HttpResponse(null, { status: 204 }),
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleInstancePage />, PAGE)

  await screen.getByRole('combobox', { name: 'Destination workspace' }).fill('Acme')
  await screen.getByRole('option', { name: /Acme/ }).click()
  await screen.getByRole('button', { name: 'Save destination' }).click()
  const dialog = staffSessionDialog(screen)
  await expect.element(dialog).toBeInTheDocument()
  await expect.element(screen.getByText('Activity collection is off')).toBeInTheDocument()
  await expectAccessible()
  await confirmStaffSession(screen, '123456')
  await expect.element(screen.getByText(/Recording in Acme/)).toBeInTheDocument()

  await screen.getByRole('button', { name: 'Stop collecting' }).click()
  await confirmStaffSession(screen, '654321')
  await expect.element(screen.getByText('Activity collection is off')).toBeInTheDocument()
  await expect.element(dialog).not.toBeInTheDocument()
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
