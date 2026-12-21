import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { page as browserPage, userEvent } from 'vitest/browser'

import { HostUse } from '../../generated/site-orval/models.ts'
import type {
  AutomationTrigger,
  SiteAutomationResource,
  SiteCustomFieldResource,
  SiteSegmentResource,
  RevisionInput,
} from '../../generated/site-orval/models.ts'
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
  getSiteAutomationsUnarchiveUrl,
  getSiteAutomationsArchiveUrl,
} from '../../generated/site-orval/site-automations/site-automations.ts'
import { getSiteCustomFieldsListMockHandler } from '../../generated/site-orval/site-custom-fields/site-custom-fields.msw.ts'
import { getSiteSegmentsListMockHandler } from '../../generated/site-orval/site-segments/site-segments.msw.ts'
import { Route as automationsRoute } from '../../routes/workspaces/$workspaceId/automations/index.tsx'
import { Route as domainsRoute } from '../../routes/workspaces/$workspaceId/settings/domains.tsx'
import { Route as settingsRoute } from '../../routes/workspaces/$workspaceId/settings/index.tsx'
import { answerOf, revisionChanged } from '../../test/answers.ts'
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
  DEFAULT_STYLE,
} from '../../test/payloads.ts'
import { confirmPublish } from '../../test/publishConfirmation.ts'
import { recording, requestTarget } from '../../test/recording.ts'
import { appShell, renderApp, renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { AutomationsListPage } from './list.tsx'

const LIST_ROUTE = routeMount(automationsRoute, { workspaceId: '101' })
const LIST_REQUEST = 'GET /site/workspaces/101/automations?page=1&pageSize=10&sort=updatedAt'

const PUBLISH_DIALOG = 'Publish this automation?'

const ARCHIVED_ROUTE = withSearch(LIST_ROUTE, { archived: 'true' })
const NOW = '2026-01-01T00:00:00Z'

const WELCOME: SiteAutomationResource = {
  archivedAt: null,
  revision: 1,
  id: testId(1),
  name: 'Welcome flow',
  publicName: 'Welcome messages',
  activityState: 'active',
  topicId: null,
  live: {
    number: 1,
    trigger: {
      kind: 'event',
      selection: { kind: 'system', action: 'contact.created' },
      entryPolicy: 'once',
      cooldownHours: 1,
      enrollmentKey: '',
    },
    exitEvents: [],
    goalEvent: null,
    steps: { id: stepId(1), steps: [] },
  },
  publicationDecision: 'nothingToPublish',
  draft: null,
  counts: { inProgress: 1234, entered: 5, failed: 2 },
  holdReason: null,
  createdAt: NOW,
  updatedAt: NOW,
}
const NURTURE: SiteAutomationResource = {
  ...WELCOME,
  id: testId(2),
  name: 'Nurture flow',
  activityState: 'inactive',
  live: null,
  counts: null,
  holdReason: null,
  publicationDecision: 'publish',
  draft: {
    number: 1,
    trigger: {
      kind: 'event',
      selection: { kind: 'system', action: 'email.opened' },
      entryPolicy: 'once',
      cooldownHours: 1,
      enrollmentKey: '',
    },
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
  holdReason: null,
}

test('lists automations with their status: Draft until first published', async () => {
  worker.use(getSiteAutomationsListMockHandler(page([WELCOME, NURTURE, PAUSED])))

  const { screen } = await renderWithRouter(<AutomationsListPage />, LIST_ROUTE)

  await expect
    .element(screen.getByRole('link', { name: 'Welcome flow' }))
    .toHaveAttribute('href', `/workspaces/101/automations/${testId(1)}/report`)
  await expectAccessible()
  // In the table: the state filter above it offers the same words.
  const table = screen.getByRole('table')
  await expect.element(table.getByText('Active', { exact: true })).toBeInTheDocument()
  await expect.element(table.getByText('Draft', { exact: true })).toBeInTheDocument()
  await expect.element(table.getByText('Inactive', { exact: true })).toBeInTheDocument()
})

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

test('shows the Enrollment counts, the failed ones under Entered only above zero, and a dash for a Draft', async () => {
  worker.use(getSiteAutomationsListMockHandler(page([WELCOME, NURTURE, PAUSED])))

  const { screen } = await renderWithRouter(<AutomationsListPage />, LIST_ROUTE)

  const table = screen.getByRole('table')
  await expect.element(table.getByText('In progress')).toBeInTheDocument()
  await expect.element(table.getByText('Entered (7 days)')).toBeInTheDocument()
  await expect.element(table.getByText('1,234')).toBeInTheDocument()
  // Only Welcome has failed Enrollments; Paused counts zero and says nothing; Nurture is a Draft.
  // A locator that matches more than one element fails: the 2 failed of Welcome is the only line.
  await expect.element(table.getByText(/failed/)).toHaveTextContent('2 failed')
  // A Draft has no Enrollments to count: it gives a dash, not a zero.
  await expect.element(table.getByText('-', { exact: true }).first()).toBeInTheDocument()
  await expectAccessible()
})

test("shows Can't send in place of Active, with the reason in the status's details", async () => {
  const held: SiteAutomationResource = { ...WELCOME, holdReason: 'unverified_domain' }
  worker.use(
    getSiteAutomationsListMockHandler(page([held, { ...WELCOME, id: testId(9), name: 'Healthy' }])),
  )

  const { screen } = await renderWithRouter(<AutomationsListPage />, LIST_ROUTE)

  const table = screen.getByRole('table')
  const badge = table.getByRole('button', { name: "Can't send" })
  await expect.element(badge).toBeInTheDocument()
  await expect.element(table.getByText('Active', { exact: true })).toBeInTheDocument()
  // Reached by keyboard: focus, then Enter.
  badge.element().focus()
  await userEvent.keyboard('{Enter}')
  await expect.element(screen.getByText('The sending domain is not verified.')).toBeInTheDocument()
  await expectAccessible()
})

test("keeps the unpublished changes as a detail of the Can't send status", async () => {
  const draft = NURTURE.draft
  worker.use(
    getSiteAutomationsListMockHandler(page([{ ...WELCOME, draft, holdReason: 'no_integration' }])),
  )

  const { screen } = await renderWithRouter(<AutomationsListPage />, LIST_ROUTE)
  await screen.getByRole('table').getByRole('button', { name: "Can't send" }).click()

  await expect.element(screen.getByText(/No integration can send it/)).toBeInTheDocument()
  await expect.element(screen.getByText(/It runs its last published version/)).toBeInTheDocument()
  await expect
    .element(screen.getByRole('table').getByText('Active', { exact: true }))
    .not.toBeInTheDocument()
})

test("the Status filter keeps its three states, and a row that can't send stays under Active", async () => {
  const requested: Record<string, string>[] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteAutomationsListUrl(':workspaceId'), ({ request }) => {
      requested.push(Object.fromEntries(new URL(request.url).searchParams))
      return HttpResponse.json(page([{ ...WELCOME, holdReason: 'provider_stopped' }]))
    }),
  )

  const { screen } = await renderWithRouter(
    <AutomationsListPage />,
    withSearch(LIST_ROUTE, { state: JSON.stringify(['active']) }),
  )

  await expect
    .element(screen.getByRole('table').getByRole('button', { name: "Can't send" }))
    .toBeInTheDocument()
  await expect.poll(() => requested[0]).toMatchObject({ state: 'active' })
  await screen.getByRole('button', { name: /^Status/ }).click()
  await expect.element(screen.getByRole('checkbox', { name: 'Draft' })).toBeInTheDocument()
  await expect.element(screen.getByRole('checkbox', { name: 'Active' })).toBeChecked()
  await expect.element(screen.getByRole('checkbox', { name: 'Inactive' })).toBeInTheDocument()
  await expect.element(screen.getByRole('checkbox', { name: "Can't send" })).not.toBeInTheDocument()
})

test('shows an error alert when the list fails to load', async () => {
  worker.use(
    http.get<{ workspaceId: string }>(getSiteAutomationsListUrl(':workspaceId'), () =>
      siteRefusal(500),
    ),
  )

  const { screen } = await renderWithRouter(<AutomationsListPage />, LIST_ROUTE)

  await expect
    .element(screen.getByRole('alert').getByText('Failed to load automations'))
    .toBeInTheDocument()
})

test('publishing an inactive automation calls the API and refreshes the list', async () => {
  const published: string[] = []
  const listRequests: string[] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteAutomationsListUrl(':workspaceId'), ({ request }) => {
      listRequests.push(requestTarget(request))
      return HttpResponse.json(page([NURTURE]))
    }),
    getSiteAutomationsReviewMockHandler(EMPTY_PUBLICATION_REVIEW),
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
  await confirmPublish(screen, PUBLISH_DIALOG)

  await expect.poll(() => published).toEqual([testId(2)])
  await expect.element(screen.getByText('Automation published')).toBeInTheDocument()
  await expect.poll(() => listRequests).toEqual([LIST_REQUEST, LIST_REQUEST])
})

// A row's Publish names the revision its review was read on, not the row's (ADR 0205); a draft
// changed again while the review is open is refused, and the refusal is said.
test('Publish from the row menu names the revision its review was read on, and a refusal is said', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSiteAutomationsListMockHandler(page([NURTURE])),
    getSiteAutomationsReviewMockHandler({ ...EMPTY_PUBLICATION_REVIEW, revision: 3 }),
    getSiteAutomationsGetMockHandler(NURTURE),
    http.post<{ workspaceId: string; automationId: string }, RevisionInput>(
      getSiteAutomationsPublishUrl(':workspaceId', ':automationId'),
      recording(bodies, revisionChanged),
    ),
  )

  const { screen } = await renderWithRouter(<AutomationsListPage />, LIST_ROUTE)
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Publish' }).click()
  await confirmPublish(screen, PUBLISH_DIALOG)

  await expect.poll(() => bodies).toEqual([{ revision: 3 }])
  await expect.element(screen.getByText('Failed to change automation status')).toBeInTheDocument()
})

// Publish from a row asks first, as on the detail page, with the review of that row's draft.
test('Publish from the row menu confirms with the draft review and publishes only once confirmed', async () => {
  const published: string[] = []
  const reviewed: string[] = []
  worker.use(
    getSiteAutomationsListMockHandler(page([NURTURE])),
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
})

// A list row holds no lint warnings: the row menu's confirmation reads the Automation for the
// Content checks of the version Publish arms (ADR 0188) and shows them beside the review, as the
// detail page does (spec #1606: #1759's checks and the review in one dialog).
test('Publish from the row menu shows the Content checks beside the review', async () => {
  const missingAlt = {
    code: 'missing_alt' as const,
    message: 'Image has no alt text',
    element: '<img src="https://cdn.example.com/hero.png">',
  }
  const warned: SiteAutomationResource = {
    ...NURTURE,
    publicationDecision: 'publish',
    draft: {
      number: 1,
      trigger: {
        kind: 'event',
        selection: { kind: 'system', action: 'email.opened' },
        entryPolicy: 'once',
        cooldownHours: 1,
        enrollmentKey: '',
      },
      exitEvents: [],
      goalEvent: null,
      steps: {
        id: stepId(1),
        steps: [
          {
            id: stepId(11),
            type: 'email',
            subject: 'Hi',
            previewText: '',
            style: DEFAULT_STYLE,
            body: '<img src="https://cdn.example.com/hero.png">',
            integrationId: null,
            doc: null,
          },
        ],
      },
    },
    warnings: [{ stepId: stepId(11), warnings: [missingAlt] }],
  }
  worker.use(
    getSiteAutomationsListMockHandler(page([NURTURE])),
    getSiteAutomationsReviewMockHandler({
      ...EMPTY_PUBLICATION_REVIEW,
      authors: [inAppAuthor('Ada')],
    }),
    getSiteAutomationsGetMockHandler(warned),
  )

  const { screen } = await renderWithRouter(<AutomationsListPage />, LIST_ROUTE)
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Publish' }).click()

  const dialog = screen.getByRole('dialog', { name: PUBLISH_DIALOG })
  await expect.element(dialog.getByText('Send email: Hi')).toBeVisible()
  await expectAccessible()
  await expect.element(dialog.getByText('Image has no alt text')).toBeVisible()
  await expect
    .element(dialog.getByRole('list', { name: 'Authors' }).getByText('Ada in the app'))
    .toBeVisible()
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
  await screen.getByRole('button', { name: 'Set the postal address' }).click()
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(routeMount(settingsRoute, { workspaceId: '101' }).initialPath)
})

test('a Publish refused for an unverified From links to Domains', async () => {
  worker.use(
    getSiteAutomationsListMockHandler(page([NURTURE])),
    getSiteAutomationsReviewMockHandler(EMPTY_PUBLICATION_REVIEW),
    getSiteAutomationsGetMockHandler(NURTURE),
    http.post<{ workspaceId: string; automationId: string }, RevisionInput>(
      getSiteAutomationsPublishUrl(':workspaceId', ':automationId'),
      () =>
        siteRefusal(409, {
          fields: {},
          form: 'a send step sends from an unverified from: Mailpit sends from hello@example.com',
          code: 'unverified_from',
        }),
    ),
  )

  const { screen, router } = await renderWithRouter(<AutomationsListPage />, LIST_ROUTE)
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Publish' }).click()
  await confirmPublish(screen, PUBLISH_DIALOG)

  await expect.element(screen.getByText(/Mailpit sends from hello@example.com/)).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Open domains' }).click()
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(routeMount(domainsRoute, { workspaceId: '101' }).initialPath)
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
  await expect.element(screen.getByRole('dialog')).toBeVisible()
  await expect
    .element(screen.getByRole('dialog').getByText(/7 active enrollments end now/))
    .toBeInTheDocument()
  await expectAccessible()
  expect(counted).toEqual([`${testId(1)} active`])
  expect(deactivated).toEqual([])
  await screen.getByRole('dialog').getByRole('button', { name: 'Deactivate' }).click()

  await expect.poll(() => deactivated).toEqual([testId(1)])
  await expect
    .element(screen.getByText('Automation deactivated, 7 enrollments ended'))
    .toBeInTheDocument()
})

test('the Archived chip filters the list through the URL, and a second press clears it', async () => {
  worker.use(getSiteAutomationsListMockHandler(page([])))

  const { screen, router } = await renderWithRouter(
    <AutomationsListPage />,
    withSearch(LIST_ROUTE, { name: 'flow', page: '2' }),
  )
  const chip = screen.getByRole('button', { name: 'Archived', exact: true })
  await chip.click()

  await expect.poll(() => router.state.location.search).toEqual({ archived: true, name: 'flow' })
  await expect.element(chip).toHaveAttribute('aria-pressed', 'true')
  await chip.click()
  await expect.poll(() => router.state.location.search).toEqual({ name: 'flow' })
})

test('the archived filter lists archived automations and restores one', async () => {
  const flags: (string | null)[] = []
  const restored: string[] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteAutomationsListUrl(':workspaceId'), ({ request }) => {
      flags.push(new URL(request.url).searchParams.get('archived'))
      return HttpResponse.json(
        page([{ ...NURTURE, publicationDecision: 'archived', archivedAt: NOW }]),
      )
    }),
    http.post<{ workspaceId: string; automationId: string }>(
      getSiteAutomationsUnarchiveUrl(':workspaceId', ':automationId'),
      ({ params }) => {
        restored.push(params.automationId)
        return HttpResponse.json(NURTURE)
      },
    ),
  )

  const { screen } = await renderWithRouter(<AutomationsListPage />, ARCHIVED_ROUTE)
  await expect.poll(() => flags).toEqual(['true'])

  await screen.getByRole('button', { name: 'More actions' }).click()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Report' }))
    .toHaveAttribute('href', `/workspaces/101/automations/${testId(2)}/report`)
  await screen.getByRole('menuitem', { name: 'Restore' }).click()

  await expect.poll(() => restored).toEqual([testId(2)])
  await expect.element(screen.getByText('Automation restored')).toBeInTheDocument()
})

test('archiving an automation calls archive and refreshes the list', async () => {
  const archived: string[] = []
  const listRequests: string[] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteAutomationsListUrl(':workspaceId'), ({ request }) => {
      listRequests.push(requestTarget(request))
      return HttpResponse.json(page([NURTURE]))
    }),
    http.post<{ workspaceId: string; automationId: string }>(
      getSiteAutomationsArchiveUrl(':workspaceId', ':automationId'),
      ({ params }) => {
        archived.push(params.automationId)
        return HttpResponse.json({ ...NURTURE, publicationDecision: 'archived', archivedAt: NOW })
      },
    ),
  )

  const { screen } = await renderWithRouter(<AutomationsListPage />, LIST_ROUTE)
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Archive' }).click()

  await expect.poll(() => archived).toEqual([testId(2)])
  await expect.element(screen.getByText('Automation archived')).toBeInTheDocument()
  await expect.poll(() => listRequests).toEqual([LIST_REQUEST, LIST_REQUEST])
})

test('an automation with active enrollments is not archived and their count is shown', async () => {
  worker.use(
    getSiteAutomationsListMockHandler(page([WELCOME])),
    http.post<{ workspaceId: string; automationId: string }>(
      getSiteAutomationsArchiveUrl(':workspaceId', ':automationId'),
      () =>
        siteRefusal(409, {
          fields: {},
          usedBy: [{ kind: 'enrollment', id: testId(1), name: 'Welcome flow', count: 3 }],
        }),
    ),
  )

  const { screen } = await renderWithRouter(<AutomationsListPage />, LIST_ROUTE)
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Archive' }).click()

  await expect.element(screen.getByText(/3 enrollments of "Welcome flow"/)).toBeInTheDocument()
})

test('the list asks the API with the search, the state and the order in the URL', async () => {
  const requested: Record<string, string>[] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteAutomationsListUrl(':workspaceId'), ({ request }) => {
      requested.push(Object.fromEntries(new URL(request.url).searchParams))
      return HttpResponse.json(page([WELCOME]))
    }),
  )

  const { screen } = await renderWithRouter(
    <AutomationsListPage />,
    withSearch(LIST_ROUTE, {
      search: 'welcome',
      state: JSON.stringify(['active']),
      sort: 'name',
      direction: 'desc',
    }),
  )

  await expect
    .element(screen.getByRole('textbox', { name: 'Search by name' }))
    .toHaveValue('welcome')
  await expect
    .element(screen.getByRole('button', { name: /^Status/ }).getByText('Active', { exact: true }))
    .toBeVisible()
  await expect
    .poll(() => requested[0])
    .toMatchObject({
      search: 'welcome',
      state: 'active',
      sort: 'name',
      direction: 'desc',
    })
})

test('the Updated column shows the last change, and the plain URL asks for that order', async () => {
  const requested: Record<string, string>[] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteAutomationsListUrl(':workspaceId'), ({ request }) => {
      requested.push(Object.fromEntries(new URL(request.url).searchParams))
      return HttpResponse.json(page([{ ...WELCOME, updatedAt: '2026-01-02T03:04:05Z' }]))
    }),
  )

  const { screen } = await renderWithRouter(<AutomationsListPage />, LIST_ROUTE)

  await expect
    .element(screen.getByRole('table').getByRole('time'))
    .toHaveAttribute('datetime', '2026-01-02T03:04:05Z')
  await expect.poll(() => requested[0]).toMatchObject({ sort: 'updatedAt' })
})

// No column sorts by creation: the order is kept in the URL (the route accepts every sort of the
// contract), so a link or a bookmark of the order a person uses today still works.
test('the creation order, kept in the URL, is asked for as it is', async () => {
  const requested: Record<string, string>[] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteAutomationsListUrl(':workspaceId'), ({ request }) => {
      requested.push(Object.fromEntries(new URL(request.url).searchParams))
      return HttpResponse.json(page([WELCOME]))
    }),
  )

  const { screen, router } = await renderWithRouter(
    <AutomationsListPage />,
    withSearch(LIST_ROUTE, { sort: 'createdAt', direction: 'asc' }),
  )

  await expect.element(screen.getByText('Welcome flow')).toBeInTheDocument()
  await expect.poll(() => requested[0]).toMatchObject({ sort: 'createdAt', direction: 'asc' })
  expect(router.state.location.search).toEqual({ sort: 'createdAt', direction: 'asc' })
})

test('typing a name and picking states put them in the URL search and keep the order', async () => {
  worker.use(getSiteAutomationsListMockHandler(page([WELCOME])))

  const { screen, router } = await renderWithRouter(
    <AutomationsListPage />,
    withSearch(LIST_ROUTE, { sort: 'name', page: '2' }),
  )
  // Typed once the list has loaded, so the page does not render anew under the pending search.
  await expect.element(screen.getByText('Welcome flow')).toBeInTheDocument()
  await screen.getByRole('textbox', { name: 'Search by name' }).fill(' welcome ')
  await expect.poll(() => router.state.location.search).toEqual({ sort: 'name', search: 'welcome' })

  await screen.getByRole('button', { name: 'Status', exact: true }).click()
  await screen.getByRole('checkbox', { name: 'Draft' }).click()
  await screen.getByRole('checkbox', { name: 'Active' }).click()
  await expect
    .poll(() => router.state.location.search)
    .toEqual({ sort: 'name', search: 'welcome', state: ['draft', 'active'] })
})

test('a search that matches nothing offers to clear it and keeps the order, not to create an automation', async () => {
  worker.use(getSiteAutomationsListMockHandler(page([])))

  const { screen, router } = await renderWithRouter(
    <AutomationsListPage />,
    withSearch(LIST_ROUTE, { search: 'nothing', state: JSON.stringify(['draft']), sort: 'name' }),
  )

  await expect.element(screen.getByText('No matching records')).toBeInTheDocument()
  await expect.element(screen.getByText('No automations', { exact: true })).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Clear filter', exact: true }).click()
  await expect.poll(() => router.state.location.search).toEqual({ sort: 'name' })
})

test('a sortable header orders the list; the default order is the plain URL', async () => {
  worker.use(getSiteAutomationsListMockHandler(page([WELCOME])))

  const { screen, router } = await renderWithRouter(<AutomationsListPage />, LIST_ROUTE)
  await screen.getByRole('columnheader', { name: /^Name/ }).getByRole('button').click()
  await expect.poll(() => router.state.location.search).toEqual({ sort: 'name' })

  // Back to the last changed first, the default order, is the plain URL; turned round, the oldest.
  await screen
    .getByRole('columnheader', { name: /^Updated/ })
    .getByRole('button')
    .click()
  await expect.poll(() => router.state.location.search).toEqual({})
  await screen
    .getByRole('columnheader', { name: /^Updated/ })
    .getByRole('button')
    .click()
  await expect.poll(() => router.state.location.search).toEqual({ direction: 'asc' })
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
        list: page([{ ...NURTURE, publicationDecision: 'archived', archivedAt: NOW }]),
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
    'GET /site/workspaces/101/automations?page=1&pageSize=10&archived=true&sort=updatedAt',
  ])
})

// A Custom field of the catalogue, a date.
const RENEWAL: SiteCustomFieldResource = {
  id: testId(40),
  key: 'renews_on',
  name: 'Renewal date',
  type: 'datetime',
  conditionTests: { text: [], number: [], moment: [], withinLast: false, presence: [] },
  revision: 1,
  ...TIMESTAMPS,
}

function withTrigger(id: number, name: string, trigger: AutomationTrigger): SiteAutomationResource {
  return liveAutomation({
    id: testId(id),
    name,
    live: {
      number: 1,
      trigger,
      exitEvents: [],
      goalEvent: null,
      steps: { id: stepId(1), steps: [] },
    },
  })
}

const DATE_TRIGGER = {
  kind: 'date',
  recurrence: 'yearly',
  offsetDays: 0,
  localTime: '09:00',
} as const

// The Segment the Buyer flow's Trigger pinned at version 1, saved since as version 2.
const PAST_BUYERS: SiteSegmentResource = {
  id: testId(16),
  name: 'Past buyers',
  revision: 3,
  version: 2,
  condition: { kind: 'group', combinator: 'and', entries: [] },
  archivedAt: null,
  authors: [],
  ...TIMESTAMPS,
}

test('the Trigger cell names its kind: System and customer Events, dates and Segment entry', async () => {
  worker.use(
    getSiteCustomFieldsListMockHandler(page([RENEWAL])),
    getSiteSegmentsListMockHandler(page([PAST_BUYERS])),
    getSiteAutomationsListMockHandler(
      page([
        withTrigger(11, 'System flow', eventTrigger('contact.created')),
        withTrigger(12, 'Own flow', eventTrigger('lesson_completed')),
        withTrigger(13, 'Renewal flow', {
          ...DATE_TRIGGER,
          field: { kind: 'customField', key: 'renews_on' },
        }),
        withTrigger(14, 'Birthday flow', { ...DATE_TRIGGER, field: { kind: 'birthday' } }),
        withTrigger(15, 'Buyer flow', {
          kind: 'segment',
          segment: { id: testId(16), name: 'Past buyers', archivedAt: null, version: 2 },
          segmentVersion: 1,
          entryPolicy: 'once',
          cooldownHours: 1,
        }),
        withTrigger(16, 'Lapsed flow', {
          kind: 'segment',
          segment: {
            id: testId(17),
            name: 'Lapsed buyers',
            archivedAt: '2026-10-01T00:00:00Z',
            version: 1,
          },
          segmentVersion: 1,
          entryPolicy: 'once',
          cooldownHours: 1,
        }),
      ]),
    ),
  )

  const { screen } = await renderWithRouter(<AutomationsListPage />, LIST_ROUTE)

  const row = (name: string) => screen.getByRole('row', { name: new RegExp(name) })
  const system = row('System flow')
  await expect.element(system.getByText('An event', { exact: true })).toBeInTheDocument()
  await expect.element(system.getByText('contact.created', { exact: true })).toBeInTheDocument()
  const own = row('Own flow')
  await expect.element(own.getByText('An event', { exact: true })).toBeInTheDocument()
  await expect.element(own.getByText('lesson_completed', { exact: true })).toBeInTheDocument()
  await expect.element(own.getByText('Custom event', { exact: true })).toBeInTheDocument()
  const renewal = row('Renewal flow')
  await expect.element(renewal.getByText('A date', { exact: true })).toBeInTheDocument()
  await expect.element(renewal.getByText('Renewal date', { exact: true })).toBeInTheDocument()
  const buyers = row('Buyer flow')
  await expect.element(buyers.getByText('Segment entry', { exact: true })).toBeInTheDocument()
  await expect.element(buyers.getByText('Past buyers', { exact: true })).toBeInTheDocument()
  await expect.element(buyers.getByText(/version 1, a newer one is available/)).toBeInTheDocument()
  const lapsed = row('Lapsed flow')
  await expect.element(lapsed.getByText('Lapsed buyers', { exact: true })).toBeInTheDocument()
  await expect.element(lapsed.getByText('Archived', { exact: true })).toBeInTheDocument()
  const birthday = row('Birthday flow')
  await expect.element(birthday.getByText('A date', { exact: true })).toBeInTheDocument()
  await expect.element(birthday.getByText('Birthday', { exact: true })).toBeInTheDocument()
  await expectAccessible()
})
