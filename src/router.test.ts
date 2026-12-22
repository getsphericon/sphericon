import { QueryClient } from '@tanstack/react-query'
import { createMemoryHistory } from '@tanstack/react-router'
import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import { IntegrationChannel as zIntegrationChannel } from './generated/site-orval/forms.ts'
import { getSiteIntegrationsListMockHandler } from './generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteUserGetMeMockHandler } from './generated/site-orval/site-user/site-user.msw.ts'
import {
  getSiteUserGetMeQueryKey,
  getSiteUserGetMeUrl,
} from './generated/site-orval/site-user/site-user.ts'
import { getSiteWorkspacesListMockHandler } from './generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { getSiteWorkspacesListUrl } from './generated/site-orval/site-workspaces/site-workspaces.ts'
import { StaffLicenseFeature, StaffPermission } from './generated/staff-orval/models.ts'
import { getStaffMeGetMockHandler } from './generated/staff-orval/staff-member/staff-member.msw.ts'
import {
  getStaffMeGetUrl,
  getStaffMeGetQueryKey,
} from './generated/staff-orval/staff-member/staff-member.ts'
import { getStaffInstanceGetLicenseMockHandler } from './generated/staff-orval/staffmember-instance/staffmember-instance.msw.ts'
import { getStaffInstanceGetLicenseUrl } from './generated/staff-orval/staffmember-instance/staffmember-instance.ts'
import { getStaffWorkspacesListMockHandler } from './generated/staffee-orval/staffmember-workspaces/staffmember-workspaces.msw.ts'
import { createAppRouter } from './router.ts'
import { Route as consoleWorkspacesRoute } from './routes/console/_authed/_enterprise/workspaces.index.tsx'
import { Route as consoleHomeRoute } from './routes/console/_authed/index.tsx'
import { Route as newInvitationRoute } from './routes/console/_authed/invitations.new.tsx'
import { Route as newSignupItemRoute } from './routes/console/_authed/sign-up-items.new.tsx'
import { Route as consoleLoginRoute } from './routes/console/sign-in.tsx'
import { Route as indexRoute } from './routes/index.tsx'
import { Route as oauthConsentRoute } from './routes/oauth/consent.tsx'
import { Route as loginRoute } from './routes/sign-in.tsx'
import { Route as signupSurveyRoute } from './routes/sign-up_/survey.tsx'
import { Route as emailReportRoute } from './routes/workspaces/$workspaceId/analytics/email/index.tsx'
import { Route as analyticsRoute } from './routes/workspaces/$workspaceId/analytics/index.tsx'
import { Route as smsReportRoute } from './routes/workspaces/$workspaceId/analytics/sms.tsx'
import { Route as telegramReportRoute } from './routes/workspaces/$workspaceId/analytics/telegram.tsx'
import { Route as newAutomationRoute } from './routes/workspaces/$workspaceId/automations/new.tsx'
import { Route as newBroadcastRoute } from './routes/workspaces/$workspaceId/broadcasts/new.tsx'
import { Route as contactsRoute } from './routes/workspaces/$workspaceId/contacts.tsx'
import { Route as newContactRoute } from './routes/workspaces/$workspaceId/contacts/new.tsx'
import { Route as contactRoute } from './routes/workspaces/$workspaceId/contacts_/$contactId/index.tsx'
import { Route as importContactsRoute } from './routes/workspaces/$workspaceId/contacts_/imports/$importId.tsx'
import { Route as newImportRoute } from './routes/workspaces/$workspaceId/contacts_/imports/new.tsx'
import { Route as newOnsiteFormRoute } from './routes/workspaces/$workspaceId/onsite-forms/new.tsx'
import { Route as workspaceRoute } from './routes/workspaces/$workspaceId/route.tsx'
import { Route as newApiTokenRoute } from './routes/workspaces/$workspaceId/settings/api-keys/api-tokens/new.tsx'
import { Route as newPersonalTokenRoute } from './routes/workspaces/$workspaceId/settings/api-keys/personal-tokens/new.tsx'
import { Route as dataSourcesRoute } from './routes/workspaces/$workspaceId/settings/data-sources.tsx'
import { Route as newDataSourceRoute } from './routes/workspaces/$workspaceId/settings/data-sources/new.tsx'
import { Route as newConnectionRoute } from './routes/workspaces/$workspaceId/settings/data-sources_/platforms/$platform/connections/new.tsx'
import { Route as newInputRoute } from './routes/workspaces/$workspaceId/settings/data-sources_/platforms/$platform/inputs/new.tsx'
import { Route as newSendingDomainRoute } from './routes/workspaces/$workspaceId/settings/domains/new.tsx'
import { Route as newProviderRoute } from './routes/workspaces/$workspaceId/settings/sending-providers/new.tsx'
import { Route as newChannelProviderRoute } from './routes/workspaces/$workspaceId/settings/sending-providers/new_.$channel.tsx'
import { Route as teamAccessRoute } from './routes/workspaces/$workspaceId/settings/team/access.tsx'
import { Route as newJoinDomainRoute } from './routes/workspaces/$workspaceId/settings/team/access/join-domains/new.tsx'
import { Route as teamMembersRoute } from './routes/workspaces/$workspaceId/settings/team/index.tsx'
import { Route as teamInvitationsRoute } from './routes/workspaces/$workspaceId/settings/team/invitations.tsx'
import { Route as newTeamInvitationRoute } from './routes/workspaces/$workspaceId/settings/team/invitations/new.tsx'
import { Route as newWebhookRoute } from './routes/workspaces/$workspaceId/settings/webhooks/new.tsx'
import { Route as newSuppressionRoute } from './routes/workspaces/$workspaceId/suppressions/new.tsx'
import { Route as newTopicRoute } from './routes/workspaces/$workspaceId/topics/new.tsx'
import { Route as newWorkspaceRoute } from './routes/workspaces/new.tsx'
import {
  emailIntegration,
  page,
  staffLicense,
  staffMe,
  testId,
  workspace as workspacePayload,
} from './test/payloads.ts'
import { staffProblem } from './test/problem.ts'
import { requestGate } from './test/requestGate.ts'
import { siteRefusal } from './test/siteRefusal.ts'
import { signedInStaff } from './test/staffSession.ts'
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
      http.get(getSiteUserGetMeUrl(), () => siteRefusal(401, { fields: {}, form: 'unauthorized' })),
      http.get(getSiteWorkspacesListUrl(), () =>
        siteRefusal(401, { fields: {}, form: 'unauthorized' }),
      ),
    )
    return
  }
  worker.use(getSiteWorkspacesListMockHandler(ids.map((workspaceId) => workspace(workspaceId))))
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

test('a protected route preserves the return path when an expired Site session has no error body', async () => {
  const router = newRouter()
  worker.use(http.get(getSiteUserGetMeUrl(), () => new HttpResponse(null, { status: 401 })))

  await router.navigate({ to: workspaceRoute.to, params: { workspaceId: '1' } })

  expect(router.state.location.pathname).toBe(loginRoute.to)
  expect(router.state.location.search).toMatchObject({ redirect: '/workspaces/1' })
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
    http.get(getStaffMeGetUrl(), () => staffProblem(401, { detail: 'unauthorized' })),
    http.get(getStaffInstanceGetLicenseUrl(), () => staffProblem(401, { detail: 'unauthorized' })),
  )

  await router.navigate({ to: consoleHomeRoute.to })

  expect(router.state.location.pathname).toBe(consoleLoginRoute.fullPath)
})

test('the console leads to the login on an Instance without the Staff sign-in, whose surface is a 404', async () => {
  const router = newRouter()
  worker.use(
    http.get(getStaffMeGetUrl(), () => staffProblem(404, { detail: 'not found' })),
    http.get(getStaffInstanceGetLicenseUrl(), () => staffProblem(404, { detail: 'not found' })),
  )

  await router.navigate({ to: consoleHomeRoute.to })

  expect(router.state.location.pathname).toBe(consoleLoginRoute.fullPath)
})

// The License with its features in effect.
const instanceWith = (...features: StaffLicenseFeature[]) =>
  getStaffInstanceGetLicenseMockHandler(staffLicense({ features }))

test('the console opens for a signed-in staff member without the staff feature', async () => {
  const router = newRouter()
  worker.use(signedInStaff(), instanceWith())

  await router.navigate({ to: consoleHomeRoute.to })

  expect(router.state.location.pathname).toBe('/console')
})

test('the console sends an Enterprise section of an Instance without the staff feature to the console home', async () => {
  const router = newRouter()
  worker.use(signedInStaff(), instanceWith(StaffLicenseFeature.audit))

  await router.navigate({ to: consoleWorkspacesRoute.to })

  expect(router.state.location.pathname).toBe('/console')
})

test('the console opens an Enterprise section of an Instance with the staff feature', async () => {
  const router = newRouter()
  worker.use(
    signedInStaff(),
    instanceWith(StaffLicenseFeature.staff),
    getStaffWorkspacesListMockHandler(page([])),
  )

  await router.navigate({ to: consoleWorkspacesRoute.to })

  expect(router.state.location.pathname).toBe(consoleWorkspacesRoute.to)
})

test('a Staff member without the section permission cannot open the Enterprise section of a licensed Instance', async () => {
  const router = newRouter()
  worker.use(signedInStaff([]), instanceWith(StaffLicenseFeature.staff))

  await router.navigate({ to: consoleHomeRoute.to })
  expect(router.state.location.pathname).toBe('/console')

  await router.navigate({ to: consoleWorkspacesRoute.to })
  expect(router.state.location.pathname).toBe('/console')
})

test('a Staff member without the Instance settings read grant opens the Enterprise section they may use', async () => {
  const router = newRouter()
  worker.use(
    signedInStaff([StaffPermission.workspacesread]),
    instanceWith(StaffLicenseFeature.staff),
    getStaffWorkspacesListMockHandler(page([])),
  )

  await router.navigate({ to: consoleWorkspacesRoute.to })

  expect(router.state.location.pathname).toBe(consoleWorkspacesRoute.to)
})

test('a console of an Instance with the staff feature opens on the Workspaces, as before the core home', async () => {
  const router = newRouter()
  worker.use(
    signedInStaff(),
    instanceWith(StaffLicenseFeature.staff),
    getStaffWorkspacesListMockHandler(page([])),
  )

  await router.navigate({ to: consoleHomeRoute.to })

  expect(router.state.location.pathname).toBe(consoleWorkspacesRoute.to)
})

test('the console reads the Staff profile and the License together', async () => {
  const router = newRouter()
  const started: string[] = []
  const profile = requestGate()
  worker.use(
    http.get(getStaffMeGetUrl(), async () => {
      started.push('profile')
      await profile.hold()
      started.push('profile answered')
      return HttpResponse.json(staffMe())
    }),
    http.get(getStaffInstanceGetLicenseUrl(), () => {
      started.push('license')
      profile.release()
      return HttpResponse.json({ features: [] })
    }),
  )

  await router.navigate({ to: consoleHomeRoute.to })

  expect(started).toEqual(['profile', 'license', 'profile answered'])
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

test('a refused Staff session clears Staff data while retaining the signed-in Site user', async () => {
  const router = newRouter()
  const { queryClient } = router.options.context
  serveWorkspaces(['1'])
  worker.use(
    getSiteUserGetMeMockHandler(user(false)),
    getStaffMeGetMockHandler(staffMe()),
    instanceWith(),
  )
  await router.navigate({ to: indexRoute.to })
  const siteUser = queryClient.getQueryData(getSiteUserGetMeQueryKey())
  expect(siteUser).toMatchObject({ emailVerified: true })

  await router.navigate({ to: consoleHomeRoute.to })
  expect(queryClient.getQueryData(getStaffMeGetQueryKey())).toBeDefined()
  worker.use(http.get(getStaffMeGetUrl(), () => staffProblem(401)))
  await router.invalidate()

  expect(router.state.location.pathname).toBe(consoleLoginRoute.fullPath)
  expect(queryClient.getQueryData(getStaffMeGetQueryKey())).toBeUndefined()
  expect(queryClient.getQueryData(getSiteUserGetMeQueryKey())).toEqual(siteUser)
})

test('a user who owes the Sign-up survey is sent to it from the index route', async () => {
  const router = newRouter()
  serveWorkspaces(['1'])
  worker.use(getSiteUserGetMeMockHandler(user(true)))

  await router.navigate({ to: indexRoute.to })

  expect(router.state.location.pathname).toBe(signupSurveyRoute.to)
})

test('a user who does not owe the Sign-up survey is never sent to it', async () => {
  const router = newRouter()
  serveWorkspaces(['1'])
  worker.use(getSiteUserGetMeMockHandler(user(false)))

  await router.navigate({ to: signupSurveyRoute.to })

  expect(router.state.location.pathname).toBe(workspaceRoute.fullPath.replace('$workspaceId', '1'))
})

test.each([
  { address: 'data-sources/new', route: newDataSourceRoute },
  { address: 'domains/new', route: newSendingDomainRoute },
  { address: 'team/invitations/new', route: newTeamInvitationRoute },
  { address: 'team/access/join-domains/new', route: newJoinDomainRoute },
  { address: 'data-sources/platforms/segment/inputs/new', route: newInputRoute },
  { address: 'data-sources/platforms/segment/connections/new', route: newConnectionRoute },
  { address: 'api-keys/api-tokens/new', route: newApiTokenRoute },
  { address: 'api-keys/personal-tokens/new', route: newPersonalTokenRoute },
  { address: 'webhooks/new', route: newWebhookRoute },
  { address: 'sending-providers/new', route: newProviderRoute },
  ...zIntegrationChannel.options.map((channel) => ({
    address: `sending-providers/new/${channel}`,
    route: newChannelProviderRoute,
  })),
])('the dialog at settings/$address has a route of its own', ({ address, route }) => {
  const matches = newRouter().matchRoutes(`/workspaces/1/settings/${address}`)
  expect(matches.at(-1)?.fullPath).toBe(route.fullPath)
})

test.each([
  // The bare path is the members, so a link in a sent mail keeps working.
  { address: 'team', route: teamMembersRoute },
  { address: 'team/invitations', route: teamInvitationsRoute },
  { address: 'team/access', route: teamAccessRoute },
])('the Team tab at settings/$address has a route of its own', ({ address, route }) => {
  const matches = newRouter().matchRoutes(`/workspaces/1/settings/${address}`)
  expect(matches.at(-1)?.routeId).toBe(route.id)
})

test.each([
  { address: 'automations/new', route: newAutomationRoute },
  { address: 'broadcasts/new', route: newBroadcastRoute },
  { address: 'onsite-forms/new', route: newOnsiteFormRoute },
  { address: 'suppressions/new', route: newSuppressionRoute },
  { address: 'topics/new', route: newTopicRoute },
])('the dialog at $address has a route of its own, not a record’s', ({ address, route }) => {
  const matches = newRouter().matchRoutes(`/workspaces/1/${address}`)
  expect(matches.at(-1)?.fullPath).toBe(route.fullPath)
})

test.each([
  { address: 'contacts/new', route: newContactRoute },
  { address: 'contacts/imports/new', route: newImportRoute },
  { address: `contacts/imports/${testId(7)}`, route: importContactsRoute },
  { address: `contacts/${testId(7)}`, route: contactRoute },
])('the address $address has a route of its own', ({ address, route }) => {
  const matches = newRouter().matchRoutes(`/workspaces/1/${address}`)
  expect(matches.at(-1)?.fullPath).toBe(route.fullPath)
})

test.each(['imports/new', testId(7)])(
  'the list of Contacts does not wrap the page at contacts/%s',
  (sibling) => {
    const matches = newRouter().matchRoutes(`/workspaces/1/contacts/${sibling}`)
    const ids = matches.map(({ routeId }) => routeId)
    expect(ids).not.toContain(contactsRoute.id)
  },
)

test.each([
  { address: 'invitations/new', route: newInvitationRoute },
  { address: 'sign-up-items/new', route: newSignupItemRoute },
])('the dialog at /console/$address has a route of its own', ({ address, route }) => {
  const matches = newRouter().matchRoutes(`/console/${address}`)
  expect(matches.at(-1)?.fullPath).toBe(route.fullPath)
})

test.each(['website', 'mobile', 'platforms/segment'])(
  'the list of Data sources does not wrap the page at data-sources/%s',
  (sibling) => {
    const matches = newRouter().matchRoutes(`/workspaces/1/settings/data-sources/${sibling}`)
    const ids = matches.map(({ routeId }) => routeId)
    expect(ids).not.toContain(dataSourcesRoute.id)
  },
)

test.each([
  ...zIntegrationChannel.options,
  'data-sources/stores/new',
  'channels',
  'channels/email',
  'tracking',
  'tracking/identity',
  'tracking/sources',
  'connections',
])('the retired Settings route %s is gone', (gone) => {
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
  worker.use(getSiteIntegrationsListMockHandler(integrations))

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
