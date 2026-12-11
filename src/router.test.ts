import { QueryClient } from '@tanstack/react-query'
import { createMemoryHistory } from '@tanstack/react-router'
import { delay, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  handleSiteIntegrationsList,
  handleSiteUserGetMe,
  handleSiteWorkspacesList,
} from './generated/site/msw.gen.ts'
import { zIntegrationChannel } from './generated/site/zod.gen.ts'
import { handleStaffInstanceGetState, handleStaffMeGet } from './generated/staff/msw.gen.ts'
import { StaffLicenseFeature, StaffPermission } from './generated/staff/types.gen.ts'
import { handleStaffWorkspacesList } from './generated/staffee/msw.gen.ts'
import { createAppRouter } from './router.ts'
import { Route as consoleWorkspacesRoute } from './routes/console/_authed/_enterprise/workspaces.index.tsx'
import { Route as consoleHomeRoute } from './routes/console/_authed/index.tsx'
import { Route as consoleLoginRoute } from './routes/console/login.tsx'
import { Route as indexRoute } from './routes/index.tsx'
import { Route as loginRoute } from './routes/login.tsx'
import { Route as oauthConsentRoute } from './routes/oauth/consent.tsx'
import { Route as signupSurveyRoute } from './routes/signup-survey.tsx'
import { Route as emailReportRoute } from './routes/workspaces/$workspaceId/analytics/email/index.tsx'
import { Route as analyticsRoute } from './routes/workspaces/$workspaceId/analytics/index.tsx'
import { Route as smsReportRoute } from './routes/workspaces/$workspaceId/analytics/sms.tsx'
import { Route as telegramReportRoute } from './routes/workspaces/$workspaceId/analytics/telegram.tsx'
import { Route as workspaceRoute } from './routes/workspaces/$workspaceId/route.tsx'
import { Route as newWorkspaceRoute } from './routes/workspaces/new.tsx'
import { emailIntegration, page, testId, workspace as workspacePayload } from './test/payloads.ts'
import { problem } from './test/problem.ts'
import { worker } from './test/worker.ts'

// A router with a cache of its own: the guards read the workspaces through it.
const newRouter = () =>
  createAppRouter(
    new QueryClient({ defaultOptions: { queries: { retry: false } } }),
    createMemoryHistory(),
  )

const workspace = (workspaceId: string) =>
  workspacePayload({
    id: workspaceId,
    name: workspaceId,
    collectKey: 'omck',
    postalAddress: null,
  })

// The guards read the signed-in user and then the workspaces list. The setup signs a user in by
// default, so a signed-out visitor is a 401 on both: with only the list refused, the login page would
// see a signed-in user and send the visitor back to the app.
function serveWorkspaces(ids: string[] | 'unauthorized') {
  if (ids === 'unauthorized') {
    worker.use(
      handleSiteUserGetMe(() => problem(401, { detail: 'unauthorized' })),
      handleSiteWorkspacesList(() => problem(401, { detail: 'unauthorized' })),
    )
    return
  }
  worker.use(handleSiteWorkspacesList({ body: ids.map((workspaceId) => workspace(workspaceId)) }))
}

test('the check-email route sends a signed-in user to their workspace', async () => {
  const router = newRouter()
  serveWorkspaces(['1'])
  await router.navigate({ to: '/sign-up/check-email' })
  expect(router.state.location.pathname).toBe(workspaceRoute.fullPath.replace('$workspaceId', '1'))
})

test('the index route sends a signed-in user to their first workspace', async () => {
  const router = newRouter()
  serveWorkspaces(['1', '103'])

  await router.navigate({ to: indexRoute.to })

  expect(router.state.location.pathname).toBe(workspaceRoute.fullPath.replace('$workspaceId', '1'))
})

test('the index route sends a user without workspaces to the create screen', async () => {
  const router = newRouter()
  serveWorkspaces([])

  await router.navigate({ to: indexRoute.to })

  expect(router.state.location.pathname).toBe(newWorkspaceRoute.to)
})

test('the index route sends an unauthorized user to login', async () => {
  const router = newRouter()
  serveWorkspaces('unauthorized')

  await router.navigate({ to: indexRoute.to })

  expect(router.state.location.pathname).toBe(loginRoute.to)
})

test('an unknown workspace workspaceId falls back to the first workspace', async () => {
  const router = newRouter()
  serveWorkspaces(['1'])

  await router.navigate({ to: workspaceRoute.to, params: { workspaceId: 'nope' } })

  expect(router.state.location.pathname).toBe(workspaceRoute.fullPath.replace('$workspaceId', '1'))
})

test('an unknown workspace workspaceId with no workspaces goes to the create screen', async () => {
  const router = newRouter()
  serveWorkspaces([])

  await router.navigate({ to: workspaceRoute.to, params: { workspaceId: 'nope' } })

  expect(router.state.location.pathname).toBe(newWorkspaceRoute.to)
})

test('the console sends a visitor without a staff member session to the console login', async () => {
  const router = newRouter()
  worker.use(
    handleStaffMeGet(() => problem(401, { detail: 'unauthorized' })),
    handleStaffInstanceGetState(() => problem(401, { detail: 'unauthorized' })),
  )

  await router.navigate({ to: consoleHomeRoute.to })

  expect(router.state.location.pathname).toBe(consoleLoginRoute.fullPath)
})

test('the console leads to the login on an Instance without the Staff sign-in, whose surface is a 404', async () => {
  const router = newRouter()
  worker.use(
    handleStaffMeGet(() => problem(404, { detail: 'not found' })),
    handleStaffInstanceGetState(() => problem(404, { detail: 'not found' })),
  )

  await router.navigate({ to: consoleHomeRoute.to })

  expect(router.state.location.pathname).toBe(consoleLoginRoute.fullPath)
})

const signedInStaff = () =>
  handleStaffMeGet({
    body: { id: testId(1), email: 'ops@example.com', permissions: Object.values(StaffPermission) },
  })

// The Instance state with the License features in effect.
const instanceWith = (...licenseFeatures: StaffLicenseFeature[]) =>
  handleStaffInstanceGetState({
    body: {
      telemetry: { enabled: false, locked: false },
      noticeAcknowledged: true,
      licenseFeatures,
      telemetrySchemaUrl: 'https://example.com/schema',
    },
  })

test('the console opens for a signed-in staff member without the staff feature', async () => {
  const router = newRouter()
  worker.use(signedInStaff(), instanceWith())

  await router.navigate({ to: consoleHomeRoute.to })

  expect(router.state.location.pathname).toBe('/console')
})

test('the console sends an Enterprise section of an Instance without the staff feature to the console home', async () => {
  const router = newRouter()
  worker.use(signedInStaff(), instanceWith(StaffLicenseFeature.AUDIT))

  await router.navigate({ to: consoleWorkspacesRoute.to })

  expect(router.state.location.pathname).toBe('/console')
})

test('the console opens an Enterprise section of an Instance with the staff feature', async () => {
  const router = newRouter()
  worker.use(
    signedInStaff(),
    instanceWith(StaffLicenseFeature.STAFF),
    handleStaffWorkspacesList({ body: page([]) }),
  )

  await router.navigate({ to: consoleWorkspacesRoute.to })

  expect(router.state.location.pathname).toBe(consoleWorkspacesRoute.to)
})

test('a Staff member without the section permission cannot open the Enterprise section of a licensed Instance', async () => {
  const router = newRouter()
  worker.use(
    handleStaffMeGet({
      body: { id: testId(1), email: 'ops@example.com', permissions: [] },
    }),
    instanceWith(StaffLicenseFeature.STAFF),
  )

  await router.navigate({ to: consoleHomeRoute.to })
  expect(router.state.location.pathname).toBe('/console')

  await router.navigate({ to: consoleWorkspacesRoute.to })
  expect(router.state.location.pathname).toBe('/console')
})

test('a Staff member who may not read the Instance state sees no Enterprise section', async () => {
  const router = newRouter()
  worker.use(
    handleStaffMeGet({
      body: {
        id: testId(1),
        email: 'ops@example.com',
        permissions: [StaffPermission.WORKSPACES_READ],
      },
    }),
    handleStaffInstanceGetState(() => problem(403, { detail: 'permission required' })),
  )

  await router.navigate({ to: consoleWorkspacesRoute.to })

  expect(router.state.location.pathname).toBe('/console')
})

test('a console of an Instance with the staff feature opens on the Workspaces, as before the core home', async () => {
  const router = newRouter()
  worker.use(
    signedInStaff(),
    instanceWith(StaffLicenseFeature.STAFF),
    handleStaffWorkspacesList({ body: page([]) }),
  )

  await router.navigate({ to: consoleHomeRoute.to })

  expect(router.state.location.pathname).toBe(consoleWorkspacesRoute.to)
})

test('the console reads the Staff profile and the Instance state together', async () => {
  const router = newRouter()
  const started: string[] = []
  worker.use(
    handleStaffMeGet(async () => {
      started.push('profile')
      await delay(50)
      started.push('profile answered')
      return HttpResponse.json({
        id: testId(1),
        email: 'ops@example.com',
        permissions: Object.values(StaffPermission),
      })
    }),
    handleStaffInstanceGetState(() => {
      started.push('instance')
      return problem(403, { detail: 'permission required' })
    }),
  )

  await router.navigate({ to: consoleHomeRoute.to })

  expect(started).toEqual(['profile', 'instance', 'profile answered'])
})

test('the OAuth consent screen sends a signed-out user to login and remembers where to return', async () => {
  const router = newRouter()
  serveWorkspaces('unauthorized')

  await router.navigate({
    to: oauthConsentRoute.to,
    search: {
      client_id: 'c',
      redirect_uri: 'https://x.test/cb',
      code_challenge: 'p',
      state: 's',
      scope: 'a',
    },
  })

  expect(router.state.location.pathname).toBe(loginRoute.to)
  expect(router.state.location.search).toMatchObject({
    redirect: expect.stringContaining(oauthConsentRoute.to),
  })
})

const user = (signupSurveyDue: boolean) => ({
  id: 'UserDefault01',
  name: 'Test User',
  email: 'user@example.test',
  emailVerified: true,
  timezone: null,
  regionalFormat: null,
  signupSurveyDue,
  createdAt: '2026-01-01T00:00:00Z',
})

test('a user who owes the Sign-up survey is sent to it from the index route', async () => {
  const router = newRouter()
  serveWorkspaces(['1'])
  worker.use(handleSiteUserGetMe({ body: user(true) }))

  await router.navigate({ to: indexRoute.to })

  expect(router.state.location.pathname).toBe(signupSurveyRoute.to)
})

test('a user who does not owe the Sign-up survey is never sent to it', async () => {
  const router = newRouter()
  serveWorkspaces(['1'])
  worker.use(handleSiteUserGetMe({ body: user(false) }))

  await router.navigate({ to: signupSurveyRoute.to })

  expect(router.state.location.pathname).toBe(workspaceRoute.fullPath.replace('$workspaceId', '1'))
})

test.each(zIntegrationChannel.options)('the %s channel has a settings page', (channel) => {
  const matches = newRouter().matchRoutes(`/workspaces/1/settings/${channel}`)
  expect(matches.at(-1)?.fullPath).toBe(`/workspaces/$workspaceId/settings/${channel}`)
})

test.each(['channels', 'channels/email'])('the Channels index page %s is gone', (gone) => {
  const matches = newRouter().matchRoutes(`/workspaces/1/settings/${gone}`)
  expect(matches.some(({ _notFound: missing }) => missing)).toBe(true)
})

test.each([
  { channel: 'email', route: emailReportRoute },
  { channel: 'telegram', route: telegramReportRoute },
  { channel: 'sms', route: smsReportRoute },
])('the $channel analytics report has a page', ({ channel, route }) => {
  const matches = newRouter().matchRoutes(`/workspaces/1/analytics/${channel}`)
  expect(matches.at(-1)?.fullPath).toBe(route.fullPath)
})

// An Integration of the channel, enabled or not; the section reads only its channel and whether
// it is enabled.
const integrationIds = { email: 1, telegram: 2, sms: 3 } as const
const integrationOf = (channel: keyof typeof integrationIds, enabled = true) =>
  emailIntegration(testId(integrationIds[channel]), channel, { channel, enabled })

test.each([
  { workspace: 'only an SMS Integration', integrations: [integrationOf('sms')], lands: '/sms' },
  {
    workspace: 'Telegram and SMS Integrations',
    integrations: [integrationOf('sms'), integrationOf('telegram')],
    lands: '/telegram',
  },
  {
    workspace: 'an email Integration beside the others',
    integrations: [integrationOf('sms'), integrationOf('telegram'), integrationOf('email')],
    lands: '/email',
  },
  {
    workspace: 'a disabled Telegram Integration and an SMS one',
    integrations: [integrationOf('telegram', false), integrationOf('sms')],
    lands: '/sms',
  },
  { workspace: 'no Integration', integrations: [], lands: '/email' },
])('a Workspace with $workspace opens the analytics on $lands', async ({ integrations, lands }) => {
  const router = newRouter()
  serveWorkspaces(['1'])
  worker.use(handleSiteIntegrationsList({ body: integrations }))

  await router.navigate({ to: analyticsRoute.to, params: { workspaceId: '1' } })

  expect(router.state.location.pathname).toBe(`/workspaces/1/analytics${lands}`)
})

test('an analytics report of a channel the app does not know has no page', () => {
  const unknown = newRouter().matchRoutes('/workspaces/1/analytics/fax')
  expect(unknown.some(({ _notFound: missing }) => missing)).toBe(true)
})

// The route tree is typed: a path no route has, or a route without its params, fails to compile.
// A tree whose imports do not resolve (the generator writing them without their extension, which
// module nodenext refuses and the tree's @ts-nocheck hides) types every route as any; then the
// expectations below stop being errors and tsc fails on them. The navigations are never run.
test('navigation is checked against the route tree', () => {
  const router = newRouter()
  const unchecked = () => [
    // @ts-expect-error a path no route has
    router.navigate({ to: '/no-such-page' }),
    // @ts-expect-error the route's workspaceId is missing
    router.navigate({ to: workspaceRoute.to, params: {} }),
  ]
  expect(unchecked).toBeTypeOf('function')
})
