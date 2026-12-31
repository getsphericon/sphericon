import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { page as browserPage } from 'vitest/browser'

import { HostUse } from '../../generated/site-orval/models.ts'
import type { SiteAutomationResource, RevisionInput } from '../../generated/site-orval/models.ts'
import {
  getSiteAutomationsListMockHandler,
  getSiteAutomationsGetMockHandler,
  getSiteAutomationsReviewMockHandler,
} from '../../generated/site-orval/site-automations/site-automations.msw.ts'
import {
  getSiteAutomationsPublishUrl,
  getSiteAutomationsListUrl,
  getSiteAutomationsReviewUrl,
  getSiteEnrollmentsListUrl,
  getSiteAutomationsDeactivateUrl,
} from '../../generated/site-orval/site-automations/site-automations.ts'
import { Route as automationsRoute } from '../../routes/workspaces/$workspaceId/automations.tsx'
import { Route as settingsRoute } from '../../routes/workspaces/$workspaceId/settings/_general/index.tsx'
import { answerOf } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  agentConnectionAuthor,
  inAppAuthor,
  EMPTY_PUBLICATION_REVIEW,
  page,
  stepId,
  testId,
  TIMESTAMPS,
  eventTrigger,
  liveAutomation,
} from '../../test/payloads.ts'
import { confirmPublish } from '../../test/publishConfirmation.ts'
import { recording, requestTarget } from '../../test/recording.ts'
import { appShell, renderApp, renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { AutomationsListPage } from './list.tsx'

const LIST_ROUTE = routeMount(automationsRoute, { workspaceId: '101' })
const LIST_REQUEST = 'GET /ui/workspaces/101/automations?page=1&pageSize=10&sort=updatedAt'

const PUBLISH_DIALOG = 'Publish this automation?'

const WELCOME = liveAutomation({
  id: testId(1),
  name: 'Welcome flow',
  counts: { inProgress: 1234, entered: 5, failed: 2 },
})
const NURTURE: SiteAutomationResource = {
  ...WELCOME,
  id: testId(2),
  name: 'Nurture flow',
  activityState: 'inactive',
  live: null,
  counts: null,
  publicationDecision: 'publish',
  draft: {
    number: 1,
    trigger: eventTrigger('email.opened'),
    exitEvents: [],
    goalEvent: null,
    steps: { id: stepId(1), steps: [] },
  },
}

const PAUSED: SiteAutomationResource = {
  ...WELCOME,
  id: testId(3),
  name: 'Paused flow',
  publicationDecision: 'resume',
  activityState: 'inactive',
  counts: { inProgress: 0, entered: 0, failed: 0 },
}

test('a paused automation resumes the reviewed revision from its row menu', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSiteAutomationsListMockHandler(page([PAUSED])),
    getSiteAutomationsGetMockHandler(PAUSED),
    getSiteAutomationsReviewMockHandler({
      ...EMPTY_PUBLICATION_REVIEW,
      publicationDecision: 'resume',
      revision: 7,
    }),
    http.post<{ workspaceId: string; automationId: string }, RevisionInput>(
      getSiteAutomationsPublishUrl(':workspaceId', ':automationId'),
      recording(bodies, {
        ...PAUSED,
        activityState: 'active',
        publicationDecision: 'nothingToPublish',
      }),
    ),
  )

  const { screen } = await renderWithRouter(<AutomationsListPage />, LIST_ROUTE)
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Resume' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Resume this automation?' })
  await dialog.getByRole('button', { name: 'Resume' }).click()
  await expect.poll(() => bodies).toEqual([{ revision: 7 }])
})

// Publish from a row asks first, as on the detail page, with the review of that row's draft.
test('Publish from the row menu confirms with the draft review and publishes only once confirmed', async () => {
  const published: string[] = []
  const reviewed: string[] = []
  const listRequests: string[] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteAutomationsListUrl(':workspaceId'), ({ request }) => {
      listRequests.push(requestTarget(request))
      return HttpResponse.json(page([NURTURE]))
    }),
    http.get<{ workspaceId: string; automationId: string }>(
      getSiteAutomationsReviewUrl(':workspaceId', ':automationId'),
      ({ params }) => {
        reviewed.push(params.automationId)
        return HttpResponse.json({
          publicationDecision: 'publish',
          revision: 1,
          authors: [agentConnectionAuthor(null), inAppAuthor('Ada Lovelace')],
          hosts: [{ host: 'api.shopfront.io', new: true, uses: [HostUse.http] }],
        })
      },
    ),
    getSiteAutomationsGetMockHandler(NURTURE),
    http.post<{ workspaceId: string; automationId: string }, RevisionInput>(
      getSiteAutomationsPublishUrl(':workspaceId', ':automationId'),
      ({ params }) => {
        published.push(params.automationId)
        return HttpResponse.json({ ...NURTURE, activityState: 'active' })
      },
    ),
  )

  const { screen } = await renderWithRouter(<AutomationsListPage />, LIST_ROUTE)
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Publish' }).click()

  const dialog = screen.getByRole('dialog', { name: PUBLISH_DIALOG })
  const authors = dialog.getByRole('list', { name: 'Authors' })
  await expect.element(authors.getByText('Agent connection acting for Lena Park')).toBeVisible()
  await expectAccessible()
  await expect.element(authors.getByText('no host')).toBeVisible()
  await expect.element(authors.getByText('Ada Lovelace in the app')).toBeVisible()
  const host = dialog.getByRole('list', { name: 'Hosts' }).getByRole('listitem')
  await expect.element(host.getByText('api.shopfront.io', { exact: true })).toBeVisible()
  await expect.element(host.getByText('HTTP', { exact: true })).toBeVisible()
  expect(reviewed).toEqual([testId(2)])
  await dialog.getByRole('button', { name: 'Cancel' }).click()
  await expect.element(dialog).not.toBeInTheDocument()
  expect(published).toEqual([])

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Publish' }).click()
  await confirmPublish(screen, PUBLISH_DIALOG)

  await expect.poll(() => published).toEqual([testId(2)])
  await expect.element(screen.getByText('Automation published')).toBeInTheDocument()
  // The second confirmation read the review again, not the one the first showed.
  expect(reviewed).toEqual([testId(2), testId(2)])
  await expect.poll(() => listRequests).toEqual([LIST_REQUEST, LIST_REQUEST])
})

test('a Publish refused for the missing postal address links to the setting', async () => {
  worker.use(
    getSiteAutomationsListMockHandler(page([NURTURE])),
    getSiteAutomationsReviewMockHandler(EMPTY_PUBLICATION_REVIEW),
    getSiteAutomationsGetMockHandler(NURTURE),
    http.post<{ workspaceId: string; automationId: string }, RevisionInput>(
      getSiteAutomationsPublishUrl(':workspaceId', ':automationId'),
      () =>
        siteRefusal(409, {
          fields: {},
          form: 'the workspace has no postal address',
          code: 'postal_address_required',
        }),
    ),
  )

  const { screen, router } = await renderWithRouter(<AutomationsListPage />, LIST_ROUTE)
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Publish' }).click()
  await confirmPublish(screen, PUBLISH_DIALOG)

  await expect.element(screen.getByText(/the workspace has no postal address/)).toBeInTheDocument()
  await screen.getByRole('link', { name: 'Set the postal address' }).click()
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(routeMount(settingsRoute, { workspaceId: '101' }).initialPath)
})

test('deactivating an active automation asks first with the active enrollments it ends, then calls the API', async () => {
  const deactivated: string[] = []
  const counted: string[] = []
  worker.use(
    getSiteAutomationsListMockHandler(page([WELCOME])),
    http.get<{ workspaceId: string; automationId: string }>(
      getSiteEnrollmentsListUrl(':workspaceId', ':automationId'),
      ({ request, params }) => {
        counted.push(
          `${params.automationId} ${new URL(request.url).searchParams.get('progressState')}`,
        )
        return HttpResponse.json(page([], 7))
      },
    ),
    http.post<{ workspaceId: string; automationId: string }>(
      getSiteAutomationsDeactivateUrl(':workspaceId', ':automationId'),
      ({ params }) => {
        deactivated.push(params.automationId)
        return HttpResponse.json({
          ...WELCOME,
          publicationDecision: 'resume',
          activityState: 'inactive',
          ended: 7,
        })
      },
    ),
  )

  const { screen } = await renderWithRouter(<AutomationsListPage />, LIST_ROUTE)
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Deactivate' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Deactivate automation' })
  await expect.element(dialog.getByText('Welcome flow', { exact: true })).toBeVisible()
  await expect.element(dialog.getByText(/7 active enrollments end now/)).toBeInTheDocument()
  await expectAccessible()
  expect(counted).toEqual([`${testId(1)} active`])
  expect(deactivated).toEqual([])
  await dialog.getByRole('button', { name: 'Deactivate' }).click()

  await expect.poll(() => deactivated).toEqual([testId(1)])
  await expect
    .element(screen.getByText('Automation deactivated, 7 enrollments ended'))
    .toBeInTheDocument()
})

// The whole app, as a person presses the Archived chip: the route's loader reads the archived
// list, so the kept rows stay on screen until it is in, and the page asks for each list once.
test('the Archived chip keeps the kept rows until the archived list is in', async () => {
  const gate = requestGate()
  const requests: string[] = []
  // The list of each filter, answered once it is ready: the archived one is held until the test
  // lets it go.
  const views = new Map<string | null, { list: object; ready: () => unknown }>([
    [null, { list: page([WELCOME]), ready: () => undefined }],
    [
      'true',
      {
        list: page([
          { ...NURTURE, publicationDecision: 'archived', archivedAt: TIMESTAMPS.updatedAt },
        ]),
        ready: gate.hold,
      },
    ],
  ])
  worker.use(
    ...appShell(),
    http.get<{ workspaceId: string }>(
      getSiteAutomationsListUrl(':workspaceId'),
      async ({ request }) => {
        requests.push(requestTarget(request))
        const { list, ready } = answerOf(views, new URL(request.url).searchParams.get('archived'))
        await ready()
        return HttpResponse.json(list)
      },
    ),
  )
  await renderApp('/workspaces/101/automations')
  const current = browserPage.getByRole('row', { name: /Welcome flow/ })
  await expect.element(current).toBeVisible()

  await browserPage.getByRole('button', { name: 'Archived', exact: true }).click()
  await gate.received
  try {
    await expect.element(current).toBeVisible()
  } finally {
    gate.release()
  }

  await expect.element(browserPage.getByRole('row', { name: /Nurture flow/ })).toBeVisible()
  await expect.element(current).not.toBeInTheDocument()
  expect(requests).toEqual([
    LIST_REQUEST,
    'GET /ui/workspaces/101/automations?page=1&pageSize=10&archived=true&sort=updatedAt',
  ])
})
