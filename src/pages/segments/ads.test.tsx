import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import type {
  Permission,
  SiteAdAudienceList,
  SiteAdAudienceResource,
  SiteSegmentResource,
} from '../../generated/site-orval/models.ts'
import { getSiteAdAudiencesListMockHandler } from '../../generated/site-orval/site-ad-audiences/site-ad-audiences.msw.ts'
import {
  getSiteAdAudiencesLeaveUrl,
  getSiteAdAudiencesTakeVersionUrl,
  getSiteAdAudiencesTurnOffUrl,
  getSiteAdAudiencesTurnOnUrl,
} from '../../generated/site-orval/site-ad-audiences/site-ad-audiences.ts'
import { getSiteConnectionsCatalogMockHandler } from '../../generated/site-orval/site-connections/site-connections.msw.ts'
import { getSiteIntegrationsListMockHandler } from '../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteSegmentsGetMockHandler } from '../../generated/site-orval/site-segments/site-segments.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as segmentsDetailRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/index.tsx'
import { inTurn } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  EMPTY_CONDITION,
  siteProvider,
  testId,
  TIMESTAMPS,
  workspace,
} from '../../test/payloads.ts'
import { recording, requestTarget } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { siteFields, siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { SegmentDetailPage } from './detail.tsx'

const ADS = withSearch(
  routeMount(segmentsDetailRoute, { workspaceId: '101', segmentId: testId(1) }),
  { tab: 'ads' },
)

const SEGMENT: SiteSegmentResource = {
  archivedAt: null,
  id: testId(1),
  name: 'VIP customers',
  condition: EMPTY_CONDITION,
  authors: [],
  revision: 1,
  version: 2,
  ...TIMESTAMPS,
}

const PLATFORM = {
  providerId: 'fixture-ad-platform',
  providerName: 'Example Ad Platform',
  minimumMembers: 100,
}

const CONNECTION = { connectionId: testId(7), name: 'Brand account', ...PLATFORM }

function audience(extra: Partial<SiteAdAudienceResource> = {}): SiteAdAudienceResource {
  return {
    id: testId(3),
    connectionId: CONNECTION.connectionId,
    connectionName: CONNECTION.name,
    ...PLATFORM,
    name: 'VIP customers x1',
    segmentVersion: 2,
    wanted: 'on',
    state: 'ready',
    issue: null,
    hold: null,
    listMayStand: true,
    peopleSent: 1234,
    lastListAt: new Date().toISOString(),
    nextSyncAt: new Date().toISOString(),
    statedAt: '2026-03-01T00:00:00Z',
    statedBy: 'john@example.com',
    ...extra,
  }
}

function serve(
  list: SiteAdAudienceList,
  {
    permissions = ['ad_audiences:manage', 'integrations:manage'],
    segment = SEGMENT,
  }: { permissions?: Permission[]; segment?: SiteSegmentResource } = {},
) {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions })]),
    getSiteSegmentsGetMockHandler(segment),
    getSiteAdAudiencesListMockHandler(list),
  )
}

const LISTED = { items: [audience()], connections: [CONNECTION] }

const STATEMENT = /may be passed on to Example Ad Platform/

beforeEach(() => {
  worker.use(
    getSiteConnectionsCatalogMockHandler([
      siteProvider({
        providerId: PLATFORM.providerId,
        displayName: PLATFORM.providerName,
        adAudiences: { minimumMembers: PLATFORM.minimumMembers },
      }),
    ]),
    getSiteIntegrationsListMockHandler([]),
  )
})

const render = async () => renderWithRouter(<SegmentDetailPage />, ADS)

test('turning on takes a Connection the Segment does not use and the statement', async () => {
  const sent: unknown[] = []
  const answer = inTurn(
    () =>
      siteRefusal(422, {
        fields: siteFields({ statementAccepted: ['Confirm the statement'] }),
        form: '',
      }),
    () => HttpResponse.json(audience(), { status: 201 }),
  )
  serve({ items: [], connections: [CONNECTION] })
  worker.use(
    http.post(getSiteAdAudiencesTurnOnUrl('101', testId(1)), async (info) => {
      return recording(sent, answer)(info)
    }),
  )
  const { screen } = await render()

  await screen.getByRole('button', { name: 'Turn on ad audience' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Turn on ad audience' })
  await expect.element(dialog.getByText(/hashes of the email addresses/)).toBeVisible()
  await expect.element(dialog.getByText(/at least 100 people/)).toBeVisible()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Turn on ad audience' }).click()
  await expect.element(dialog.getByText('Confirm the statement')).toBeVisible()

  await dialog.getByRole('checkbox', { name: STATEMENT }).click()
  await dialog.getByRole('button', { name: 'Turn on ad audience' }).click()

  await expect.element(dialog).not.toBeInTheDocument()
  expect(sent.at(-1)).toEqual({
    connectionId: CONNECTION.connectionId,
    segmentVersion: 2,
    statementAccepted: true,
  })
})

test('a newer version is said on the Ad audience and taken with the statement again', async () => {
  const sent: unknown[] = []
  serve({ items: [audience({ segmentVersion: 1 })], connections: [CONNECTION] })
  worker.use(
    http.post(
      getSiteAdAudiencesTakeVersionUrl('101', testId(1), testId(3)),
      recording(sent, audience()),
    ),
  )
  const { screen } = await render()

  await expect.element(screen.getByText(/Version 2 of the segment is newer/)).toBeVisible()
  await screen.getByRole('button', { name: 'Take version 2' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Take the newer version' })
  await dialog.getByRole('checkbox', { name: STATEMENT }).click()
  await dialog.getByRole('button', { name: 'Take version 2' }).click()

  await expect.element(dialog).not.toBeInTheDocument()
  expect(sent).toEqual([{ segmentVersion: 2, statementAccepted: true }])
})

test.each([
  {
    item: 'Turn off',
    title: 'Turn off ad audience',
    says: /Take it out of running ads first/,
    confirm: 'Turn off',
    url: getSiteAdAudiencesTurnOffUrl('101', testId(1), testId(3)),
  },
  {
    item: 'Leave list at platform',
    title: 'Leave list at platform',
    says: /People who unsubscribe later stay in that list/,
    confirm: 'Leave list',
    url: getSiteAdAudiencesLeaveUrl('101', testId(1), testId(3)),
  },
])('$item asks first and says what becomes of the list', async (action) => {
  const asked: string[] = []
  serve(LISTED)
  worker.use(
    http.post(action.url, ({ request }) => {
      asked.push(requestTarget(request))
      return new HttpResponse(null, { status: 204 })
    }),
  )
  const { screen } = await render()

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: action.item, exact: true }).click()
  const dialog = screen.getByRole('dialog', { name: action.title })
  await expect.element(dialog.getByText(action.says)).toBeVisible()
  await dialog.getByRole('button', { name: action.confirm, exact: true }).click()

  await expect.poll(() => asked).toEqual([`POST ${action.url}`])
})

test('a list nothing replaces says who is still in it and what to do', async () => {
  serve({ items: [audience({ hold: 'connectionPaused' })], connections: [CONNECTION] })
  const { screen } = await render()

  await expect.element(screen.getByText(/The connection is paused/)).toBeVisible()
  await expect.element(screen.getByText(/still in the list at Example Ad Platform/)).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Open connection' })).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Sync now' })).not.toBeInTheDocument()
  await expectAccessible()
})

test('a Member without the permission reads the Ad audiences and is offered no action', async () => {
  serve(
    { items: [audience({ segmentVersion: 1 })], connections: [CONNECTION] },
    { permissions: [] },
  )
  const { screen } = await render()

  await expect.element(screen.getByText('VIP customers x1')).toBeVisible()
  await expect.element(screen.getByText(/john@example.com/)).toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: /Sync now|Take version|Turn on|More actions/ }))
    .not.toBeInTheDocument()
})

test('an archived Segment keeps its Ad audiences and offers no new one and no newer version', async () => {
  const other = { ...CONNECTION, connectionId: testId(8), name: 'Second account' }
  serve(
    { items: [audience({ segmentVersion: 1 })], connections: [CONNECTION, other] },
    { segment: { ...SEGMENT, archivedAt: '2026-03-01T00:00:00Z' } },
  )
  const { screen } = await render()

  await expect.element(screen.getByRole('button', { name: 'Sync now' })).toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: /Take version|Turn on/ }))
    .not.toBeInTheDocument()
})

test('with no Connection to an Ad platform, who may add one is sent to the catalog', async () => {
  serve({ items: [], connections: [] })
  const { screen } = await render()

  await expect.element(screen.getByText('No ad platform connections')).toBeVisible()
  await expect
    .element(screen.getByRole('link', { name: 'Connect ad platform' }))
    .toHaveAttribute('href', '/workspaces/101/settings/integrations/catalog')
  await expectAccessible()
})

test('a version saved while the dialog is open is the one stated, with the box ticked again', async () => {
  const sent: unknown[] = []
  serve({ items: [], connections: [CONNECTION] })
  worker.use(
    http.post(getSiteAdAudiencesTurnOnUrl('101', testId(1)), recording(sent, audience(), 201)),
  )
  const { screen, queryClient } = await render()
  await screen.getByRole('button', { name: 'Turn on ad audience' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Turn on ad audience' })
  await dialog.getByRole('checkbox', { name: STATEMENT }).click()

  worker.use(getSiteSegmentsGetMockHandler({ ...SEGMENT, version: 3 }))
  await queryClient.invalidateQueries()

  await expect.element(dialog.getByRole('checkbox', { name: STATEMENT })).not.toBeChecked()
  await dialog.getByRole('checkbox', { name: STATEMENT }).click()
  await dialog.getByRole('button', { name: 'Turn on ad audience' }).click()
  await expect.element(dialog).not.toBeInTheDocument()
  expect(sent).toEqual([
    { connectionId: CONNECTION.connectionId, segmentVersion: 3, statementAccepted: true },
  ])
})

test('choosing another Connection asks for the statement again', async () => {
  const other = {
    ...CONNECTION,
    connectionId: testId(8),
    name: 'Second account',
    providerName: 'Other Ad Platform',
  }
  serve({ items: [], connections: [CONNECTION, other] })
  const { screen } = await render()
  await screen.getByRole('button', { name: 'Turn on ad audience' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Turn on ad audience' })
  const connection = dialog.getByRole('combobox', { name: 'Connection' })
  await connection.click()
  await screen.getByRole('option', { name: /Brand account/ }).click()
  await dialog.getByRole('checkbox', { name: STATEMENT }).click()

  await connection.click()
  await screen.getByRole('option', { name: /Second account/ }).click()

  await expect
    .element(dialog.getByRole('checkbox', { name: /passed on to Other Ad Platform/ }))
    .not.toBeChecked()
})

test.each([
  {
    name: 'a call that did not go through',
    extra: { issue: 'temporarilyUnavailable' },
    says: /did not go through/,
  },
  {
    name: 'something to do at the platform',
    extra: { issue: 'setupRequired' },
    says: /taking the list out of what uses it/,
  },
] as const)('says of $name what is true of it', async ({ extra, says }) => {
  serve({ items: [audience(extra)], connections: [CONNECTION] })
  const { screen } = await render()

  await expect.element(screen.getByText(says)).toBeVisible()
})

test.each([
  { issue: 'connectionUnavailable' },
  { issue: 'invalidCredentials' },
  { issue: 'permissionDenied' },
] as const)('$issue leads to the Connection', async ({ issue }) => {
  serve({ items: [audience({ issue })], connections: [CONNECTION] })
  const { screen } = await render()

  await expect
    .element(screen.getByRole('link', { name: 'Open connection' }))
    .toHaveAttribute(
      'href',
      '/workspaces/101/settings/integrations/fixture-ad-platform/connections/7',
    )
})

test('a newer version of a list that was never made says nothing of who is in it', async () => {
  serve({
    items: [audience({ segmentVersion: 1, listMayStand: false, lastListAt: null })],
    connections: [CONNECTION],
  })
  const { screen } = await render()

  await expect.element(screen.getByText(/Version 2 of the segment is newer/)).toBeVisible()
  await expect.element(screen.getByText(/The list holds the people/)).not.toBeInTheDocument()
})
