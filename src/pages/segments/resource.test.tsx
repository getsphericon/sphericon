import { useQuery } from '@tanstack/react-query'
import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import { SiteSegmentsUpdateBody as zSiteSegmentsUpdateBody } from '../../generated/site-orval/forms.ts'
import {
  NumberOperator,
  PresenceOperator,
  TextOperator,
} from '../../generated/site-orval/models.ts'
import type {
  ElementFilterNode,
  SegmentCondition,
  CreateSegmentInput,
  SiteUpdateSegmentInput,
  SitePreviewSegmentInput,
} from '../../generated/site-orval/models.ts'
import { getSiteCustomFieldsListMockHandler } from '../../generated/site-orval/site-custom-fields/site-custom-fields.msw.ts'
import {
  getSiteEventsActionsMockHandler,
  getSiteEventsPropertyKeysMockHandler,
} from '../../generated/site-orval/site-events/site-events.msw.ts'
import {
  getSiteSegmentUsesListMockHandler,
  getSiteSegmentsGetMockHandler,
} from '../../generated/site-orval/site-segments/site-segments.msw.ts'
import {
  getSiteSegmentsCreateUrl,
  getSiteSegmentsListUrl,
  getSiteSegmentsUpdateUrl,
  getSiteSegmentsGetUrl,
  getSiteSegmentsPreviewUrl,
} from '../../generated/site-orval/site-segments/site-segments.ts'
import {
  siteSegmentsGetOptions,
  siteSegmentsListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import { Route as segmentsEditRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/edit.tsx'
import { Route as segmentsDetailRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/index.tsx'
import { Route as segmentsCreateRoute } from '../../routes/workspaces/$workspaceId/segments/new.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  and,
  EMPTY_CONDITION,
  eventActions,
  page,
  propertyIs,
  testId,
  TIMESTAMPS,
} from '../../test/payloads.ts'
import { readAgain } from '../../test/queryClients.ts'
import { recording, requestTarget } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { revisioned } from '../../test/revisioned.ts'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { SegmentCreatePage, SegmentEditPage } from './resource.tsx'

const RULE: SegmentCondition = {
  kind: 'group',
  combinator: 'and',
  entries: [
    {
      kind: 'attribute',
      attribute: 'email',
      test: { kind: 'text', operator: 'contains', value: '@x' },
    },
  ],
}

// A Condition of one test: the email contains the text.
function containing(value: string): SegmentCondition {
  return {
    kind: 'group',
    combinator: 'and',
    entries: [
      {
        kind: 'attribute',
        attribute: 'email',
        test: { kind: 'text', operator: 'contains', value },
      },
    ],
  }
}

const CREATE_ROUTE = routeMount(segmentsCreateRoute, { workspaceId: '101' })

const EDIT_ROUTE = routeMount(segmentsEditRoute, { workspaceId: '101', segmentId: testId(7) })

const LIST_REQUEST = 'GET /site/workspaces/101/segments'
const DETAIL_REQUEST = `GET /site/workspaces/101/segments/${testId(7)}`

// Stands in for the segments list screen: an active list query, so invalidation after a save
// is observable as a refetch.
function ListProbe() {
  useQuery(siteSegmentsListOptions({ path: { workspaceId: '101' } }))
  return null
}

function DetailProbe() {
  useQuery(siteSegmentsGetOptions({ path: { workspaceId: '101', segmentId: testId(7) } }))
  return null
}

// Everything the segment form reads besides the segment itself (condition builder catalogues).
function serveCatalogue() {
  worker.use(
    getSiteEventsActionsMockHandler(eventActions()),
    getSiteCustomFieldsListMockHandler(page([])),
    getSiteSegmentUsesListMockHandler({ items: [] }),
  )
}

test('creating a segment sends name and a rule, refreshes the list and opens the edit page; there is no type selector', async () => {
  const bodies: unknown[] = []
  const listRequests: string[] = []
  serveCatalogue()
  worker.use(
    http.post<{ workspaceId: string }, CreateSegmentInput>(
      getSiteSegmentsCreateUrl(':workspaceId'),
      recording(bodies, { id: testId(42), name: 'Everyone' }, 201),
    ),
    http.get<{ workspaceId: string }>(getSiteSegmentsListUrl(':workspaceId'), ({ request }) => {
      listRequests.push(requestTarget(request))
      return HttpResponse.json(page([]))
    }),
  )

  const { screen, router } = await renderWithRouter(
    <>
      <ListProbe />
      <SegmentCreatePage />
    </>,
    CREATE_ROUTE,
  )
  await expect.poll(() => listRequests).toEqual([LIST_REQUEST])
  expect(screen.getByLabelText('Type').elements()).toEqual([])

  await screen.getByLabelText('Name', { exact: false }).fill('Everyone')
  await screen.getByRole('button', { name: 'Save' }).click()

  // A new segment starts as the empty rule group, which matches every contact.
  await expect.poll(() => bodies).toEqual([{ name: 'Everyone', condition: EMPTY_CONDITION }])
  await expect.element(screen.getByText('Segment created')).toBeInTheDocument()
  await expectAccessible()
  await expect.poll(() => listRequests).toEqual([LIST_REQUEST, LIST_REQUEST])
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(routeMount(segmentsEditRoute, { workspaceId: '101', segmentId: testId(42) }).initialPath)
})

// The name is sent as typed: the server trims it and refuses one that is blank (ADR 0206).
test('a blank name the server refuses shows under the name, and the form stays', async () => {
  const bodies: unknown[] = []
  serveCatalogue()
  worker.use(
    http.post<{ workspaceId: string }, CreateSegmentInput>(
      getSiteSegmentsCreateUrl(':workspaceId'),
      async ({ request }) => {
        bodies.push(await request.json())
        return siteRefusal(400, { fields: { name: 'Name must not be empty' } })
      },
    ),
  )

  const { screen, router } = await renderWithRouter(<SegmentCreatePage />, CREATE_ROUTE)

  await expect.element(screen.getByRole('heading', { level: 1, name: 'New segment' })).toBeVisible()
  await screen.getByLabelText('Name', { exact: false }).fill('  ')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('Name must not be empty')).toBeVisible()
  await expect.element(screen.getByLabelText('Name', { exact: false })).toBeInvalid()
  expect(bodies).toEqual([{ name: '  ', condition: EMPTY_CONDITION }])
  expect(router.state.location.pathname).toBe(CREATE_ROUTE.initialPath)
})

test('editing shows the stored rule untouched, saves a renamed segment and refreshes list and detail', async () => {
  const bodies: unknown[] = []
  const listRequests: string[] = []
  const detailRequests: string[] = []
  serveCatalogue()
  worker.use(
    http.put<{ workspaceId: string; segmentId: string }, SiteUpdateSegmentInput>(
      getSiteSegmentsUpdateUrl(':workspaceId', ':segmentId'),
      recording(bodies, { id: testId(7), name: 'Renamed', condition: RULE, revision: 2 }),
    ),
    http.get<{ workspaceId: string }>(getSiteSegmentsListUrl(':workspaceId'), ({ request }) => {
      listRequests.push(requestTarget(request))
      return HttpResponse.json(page([]))
    }),
    http.get<{ workspaceId: string; segmentId: string }>(
      getSiteSegmentsGetUrl(':workspaceId', ':segmentId'),
      ({ request }) => {
        detailRequests.push(requestTarget(request))
        return HttpResponse.json({
          id: testId(7),
          name: 'Mail users',
          condition: RULE,
          revision: 1,
        })
      },
    ),
  )

  const { screen } = await renderWithRouter(
    <>
      <ListProbe />
      <DetailProbe />
      <SegmentEditPage />
    </>,
    EDIT_ROUTE,
  )

  await expect.element(screen.getByLabelText('Name', { exact: false })).toHaveValue('Mail users')
  expect(screen.getByLabelText('Type').elements()).toEqual([])

  await screen.getByLabelText('Name', { exact: false }).fill('Renamed')
  await screen.getByRole('button', { name: 'Save' }).click()

  // The Segment is sent back as read with the edit: the server ignores what it does not take.
  await expect
    .poll(() => bodies)
    .toEqual([{ id: testId(7), name: 'Renamed', condition: RULE, revision: 1 }])
  await expect.element(screen.getByText('Segment updated')).toBeInTheDocument()
  await expect.poll(() => listRequests).toEqual([LIST_REQUEST, LIST_REQUEST])
  await expect.poll(() => detailRequests).toEqual([DETAIL_REQUEST, DETAIL_REQUEST])
})

// The builder shows the form's Condition: the one the server answered a Save with, and, while the
// form is untouched, a newer one read again after another window saved it.
test('the builder shows the Condition a Save was answered with, and one read again while the form is untouched', async () => {
  const stored = revisioned({
    archivedAt: null,
    id: testId(7),
    name: 'Mail users',
    condition: RULE,
    authors: [],
    revision: 1,
    ...TIMESTAMPS,
  })
  serveCatalogue()
  worker.use(
    http.get<{ workspaceId: string; segmentId: string }>(
      getSiteSegmentsGetUrl(':workspaceId', ':segmentId'),
      () => HttpResponse.json(stored.current),
    ),
    // The server answers what it stored, which is not the Condition sent: another test of the email.
    http.put<{ workspaceId: string; segmentId: string }, SiteUpdateSegmentInput>(
      getSiteSegmentsUpdateUrl(':workspaceId', ':segmentId'),
      () => stored.write(() => ({ name: 'Mailers', condition: containing('@saved') })),
    ),
  )

  const { screen } = await renderWithRouter(<SegmentEditPage />, EDIT_ROUTE)
  await expect.element(screen.getByRole('textbox', { name: 'Value' })).toHaveValue('@x')
  await screen.getByLabelText('Name', { exact: false }).fill('Mailers')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('Segment updated')).toBeInTheDocument()
  await expect.element(screen.getByRole('textbox', { name: 'Value' })).toHaveValue('@saved')

  // Another window saves another Condition; the page reads the Segment again when it is back.
  stored.changeElsewhere({ condition: containing('@elsewhere') })
  await readAgain()

  await expect.element(screen.getByRole('textbox', { name: 'Value' })).toHaveValue('@elsewhere')
})

test('an unfinished Condition is refused, then saves its completed structured edit', async () => {
  const bodies: unknown[] = []
  const condition: SegmentCondition = {
    kind: 'group',
    combinator: 'and',
    entries: [
      {
        kind: 'event',
        selection: { kind: 'customer', action: 'purchased' },
        operator: 'atLeast',
        times: 2,
        withinDays: 7,
      },
    ],
  }
  serveCatalogue()
  worker.use(
    getSiteEventsActionsMockHandler(eventActions(['purchased'])),
    getSiteSegmentsGetMockHandler({
      archivedAt: null,
      id: testId(7),
      name: 'Buyers',
      condition,
      authors: [],
      revision: 1,
      version: 1,
      ...TIMESTAMPS,
    }),
    http.put<{ workspaceId: string; segmentId: string }, SiteUpdateSegmentInput>(
      getSiteSegmentsUpdateUrl(':workspaceId', ':segmentId'),
      async ({ request }) => {
        const body: unknown = await request.json()
        bodies.push(body)
        return HttpResponse.json({
          id: testId(7),
          name: 'Buyers',
          condition,
          revision: 2,
          ...TIMESTAMPS,
        })
      },
    ),
  )

  const { screen } = await renderWithRouter(<SegmentEditPage />, EDIT_ROUTE)
  await expect.element(screen.getByLabelText('Times')).toHaveValue('2')
  await screen.getByLabelText('Times').fill('')
  await screen.getByRole('button', { name: 'Save' }).click()
  await expect.element(screen.getByText('This field is required')).toBeInTheDocument()
  expect(bodies).toEqual([])

  await screen.getByLabelText('Times').fill('3')
  await screen.getByRole('button', { name: 'Save' }).click()
  await expect
    .poll(() => bodies)
    .toEqual([
      {
        archivedAt: null,
        id: testId(7),
        name: 'Buyers',
        condition: {
          kind: 'group',
          combinator: 'and',
          entries: [
            {
              kind: 'event',
              selection: { kind: 'customer', action: 'purchased' },
              operator: 'atLeast',
              times: 3,
              withinDays: 7,
            },
          ],
        },
        authors: [],
        revision: 1,
        version: 1,
        ...TIMESTAMPS,
      },
    ])
})

// A Save blocks the form (ADR 0205): nothing is edited while it is pending, and once it is
// answered the form holds what was saved, so leaving asks nothing until the next edit.
test('the form waits while Save is pending, and is clean once it is saved', async () => {
  const gate = requestGate()
  let stored = { id: testId(7), name: 'Mail users', condition: RULE, revision: 1, ...TIMESTAMPS }
  serveCatalogue()
  worker.use(
    http.get<{ workspaceId: string; segmentId: string }>(
      getSiteSegmentsGetUrl(':workspaceId', ':segmentId'),
      () => HttpResponse.json(stored),
    ),
    http.put<{ workspaceId: string; segmentId: string }, SiteUpdateSegmentInput>(
      getSiteSegmentsUpdateUrl(':workspaceId', ':segmentId'),
      async ({ request }) => {
        const body = zSiteSegmentsUpdateBody.parse(await request.json())
        await gate.hold()
        stored = { ...stored, name: body.name ?? stored.name, revision: stored.revision + 1 }
        return HttpResponse.json(stored)
      },
    ),
  )

  const { screen, router } = await renderWithRouter(<SegmentEditPage />, EDIT_ROUTE)
  const name = screen.getByLabelText('Name', { exact: false })
  await name.fill('Saved name')
  await screen.getByRole('button', { name: 'Save' }).click()
  await gate.received
  await expect.element(name).toBeDisabled()
  gate.release()

  await expect.element(screen.getByText('Segment updated')).toBeInTheDocument()
  await expect.element(name).toBeEnabled()
  await expect.element(name).toHaveValue('Saved name')
  router.history.push('/workspaces/101')
  await expect.poll(() => router.history.location.pathname).toBe('/workspaces/101')
  expect(screen.getByRole('dialog', { name: 'Leave without saving?' }).elements()).toEqual([])
})

test('leaving with an edit not saved asks first', async () => {
  serveCatalogue()
  worker.use(
    getSiteSegmentsGetMockHandler({
      archivedAt: null,
      id: testId(7),
      name: 'Mail users',
      condition: RULE,
      authors: [],
      revision: 1,
      version: 1,
      ...TIMESTAMPS,
    }),
  )

  const { screen, router } = await renderWithRouter(<SegmentEditPage />, EDIT_ROUTE)
  await screen.getByLabelText('Name', { exact: false }).fill('Newer name')
  router.history.push('/workspaces/101')

  await expect.element(screen.getByRole('dialog', { name: 'Leave without saving?' })).toBeVisible()
  await expectAccessible()
})

test('leaving while Save is pending does not ask when nothing was edited since', async () => {
  const gate = requestGate()
  const segment = {
    id: testId(7),
    name: 'Mail users',
    condition: RULE,
    authors: [],
    revision: 1,
    version: 1,
    archivedAt: null,
    ...TIMESTAMPS,
  }
  serveCatalogue()
  worker.use(
    getSiteSegmentsGetMockHandler(segment),
    http.put<{ workspaceId: string; segmentId: string }, SiteUpdateSegmentInput>(
      getSiteSegmentsUpdateUrl(':workspaceId', ':segmentId'),
      async () => {
        await gate.hold()
        return HttpResponse.json(segment)
      },
    ),
  )

  const { screen, router } = await renderWithRouter(<SegmentEditPage />, EDIT_ROUTE)
  await screen.getByLabelText('Name', { exact: false }).fill('Saved name')
  await screen.getByRole('button', { name: 'Save' }).click()
  await gate.received
  router.history.push('/workspaces/101')

  await expect.poll(() => router.history.location.pathname).toBe('/workspaces/101')
  expect(screen.getByRole('dialog', { name: 'Leave without saving?' }).elements()).toEqual([])
  // Answered only now, so the write was pending through all of the above.
  gate.release()
})

// An archived Segment is read-only until it is unarchived (ADR 0100): its edit URL opens its page,
// which has no Edit, instead of a form whose Save would answer 409.
test('an archived segment opens its page instead of the form', async () => {
  serveCatalogue()
  worker.use(
    http.get<{ workspaceId: string; segmentId: string }>(
      getSiteSegmentsGetUrl(':workspaceId', ':segmentId'),
      () =>
        HttpResponse.json({
          id: testId(7),
          name: 'Mail users',
          condition: RULE,
          archivedAt: '2026-01-02T00:00:00Z',
        }),
    ),
  )

  const { screen, router } = await renderWithRouter(<SegmentEditPage />, EDIT_ROUTE)

  await expect
    .poll(() => router.state.location.pathname)
    .toBe(routeMount(segmentsDetailRoute, { workspaceId: '101', segmentId: testId(7) }).initialPath)
  const canReturnToPreviousPage = router.history.canGoBack()
  expect(canReturnToPreviousPage).toBe(false)
  await expect.element(screen.getByRole('button', { name: 'Save' })).not.toBeInTheDocument()
})

// Every leaf a Segment's Condition admits, the Tag first, as the server stores it.
const EVERY_LEAF: SegmentCondition = {
  kind: 'group',
  combinator: 'or',
  not: true,
  entries: [
    { kind: 'tag', name: 'vip', operator: 'has' },
    {
      kind: 'attribute',
      attribute: 'email',
      test: { kind: 'text', operator: 'contains', value: '@x' },
    },
    { kind: 'attribute', attribute: 'city', test: { kind: 'presence', operator: 'notSet' } },
    { kind: 'birthday', test: { kind: 'withinLast', days: 7 } },
    { kind: 'channelState', channel: 'telegram', operator: 'isNot', states: ['none'] },
    { kind: 'channelState', channel: 'sms', operator: 'is', states: ['may_receive'] },
    {
      kind: 'group',
      combinator: 'and',
      entries: [
        { kind: 'customField', key: 'seats', test: { kind: 'number', operator: 'gte', value: 10 } },
        { kind: 'customField', key: 'seats', test: { kind: 'presence', operator: 'set' } },
        {
          kind: 'event',
          selection: { kind: 'customer', action: 'purchased' },
          operator: 'atLeast',
          times: 3,
          withinDays: 7,
        },
      ],
    },
  ],
}

test("a Segment's Condition edited in the builder is saved in the typed shape it was read in", async () => {
  const bodies: unknown[] = []
  serveCatalogue()
  worker.use(
    getSiteEventsActionsMockHandler(eventActions(['purchased'])),
    getSiteCustomFieldsListMockHandler(
      page([
        {
          id: testId(1),
          key: 'seats',
          name: 'Seats',
          type: 'number',
          conditionTests: {
            text: [TextOperator.eq, TextOperator.neq],
            number: [NumberOperator.gt, NumberOperator.gte, NumberOperator.lt, NumberOperator.lte],
            moment: [],
            withinLast: false,
            presence: [PresenceOperator.set],
          },
          revision: 1,
          ...TIMESTAMPS,
        },
      ]),
    ),
    getSiteSegmentsGetMockHandler({
      archivedAt: null,
      id: testId(7),
      name: 'Buyers',
      condition: EVERY_LEAF,
      authors: [],
      revision: 1,
      version: 1,
      ...TIMESTAMPS,
    }),
    http.put<{ workspaceId: string; segmentId: string }, SiteUpdateSegmentInput>(
      getSiteSegmentsUpdateUrl(':workspaceId', ':segmentId'),
      recording(bodies, {
        id: testId(7),
        name: 'Buyers',
        condition: EVERY_LEAF,
        revision: 2,
        ...TIMESTAMPS,
      }),
    ),
  )

  const { screen } = await renderWithRouter(<SegmentEditPage />, EDIT_ROUTE)
  // The first rule is the first entry, the tag vip.
  const tag = screen
    .getByRole('group', { name: 'Rule 1', exact: true })
    .getByRole('textbox', { name: 'Value' })
  await expect.element(tag).toHaveValue('vip')
  await tag.fill('churned')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        archivedAt: null,
        id: testId(7),
        name: 'Buyers',
        authors: [],
        revision: 1,
        version: 1,
        ...TIMESTAMPS,
        condition: {
          ...EVERY_LEAF,
          entries: [
            { kind: 'tag', name: 'churned', operator: 'has' },
            ...EVERY_LEAF.entries.slice(1),
          ],
        },
      },
    ])
})

// A Channel state is tested as a Channel's field (ADR 0213): is or is not one of the states picked.
test('the builder offers a Channel state test: a Channel, is or is not, and the states picked', async () => {
  const bodies: unknown[] = []
  serveCatalogue()
  worker.use(
    http.post<{ workspaceId: string }, CreateSegmentInput>(
      getSiteSegmentsCreateUrl(':workspaceId'),
      recording(bodies, { id: testId(42), name: 'Blocked' }, 201),
    ),
  )

  const { screen } = await renderWithRouter(<SegmentCreatePage />, CREATE_ROUTE)
  await screen.getByLabelText('Name', { exact: false }).fill('Blocked')
  await screen.getByRole('button', { name: 'Add rule' }).click()
  await screen.getByRole('combobox', { name: 'Field' }).click()
  await screen.getByRole('option', { name: 'Email state' }).click()
  await expect.element(screen.getByRole('combobox', { name: 'Operator' })).toHaveValue('is one of')
  await screen.getByRole('combobox', { name: 'Operator' }).click()
  await screen.getByRole('option', { name: 'is not one of' }).click()
  // The states' list opens from the box around the picked ones, which covers its input.
  await screen.getByRole('combobox', { name: 'Value' }).click({ force: true })
  await screen.getByRole('option', { name: 'Opted out' }).click()
  await screen.getByRole('option', { name: 'Suppressed' }).click()
  await userEvent.keyboard('{Escape}')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        name: 'Blocked',
        condition: {
          ...EMPTY_CONDITION,
          entries: [
            {
              kind: 'channelState',
              channel: 'email',
              operator: 'isNot',
              states: ['opted_out', 'suppressed'],
            },
          ],
        },
      },
    ])
})

test('a stored Channel state test reads as its Channel, is or is not, and its states', async () => {
  serveCatalogue()
  worker.use(
    getSiteSegmentsGetMockHandler({
      archivedAt: null,
      id: testId(7),
      name: 'Unreachable on Telegram',
      condition: {
        ...EMPTY_CONDITION,
        entries: [
          {
            kind: 'channelState',
            channel: 'telegram',
            operator: 'isNot',
            states: ['may_receive', 'needs_confirmation'],
          },
        ],
      },
      authors: [],
      revision: 1,
      version: 1,
      ...TIMESTAMPS,
    }),
  )

  const { screen } = await renderWithRouter(<SegmentEditPage />, EDIT_ROUTE)
  const rule = screen.getByRole('group', { name: 'Rule 1', exact: true })

  await expect.element(rule.getByRole('combobox', { name: 'Field' })).toHaveValue('Telegram state')
  await expect
    .element(rule.getByRole('combobox', { name: 'Operator' }))
    .toHaveValue('is not one of')
  // Each state picked shows as a pill; the closed list of the states offered stays hidden.
  await expect.element(rule.getByText('Can receive', { exact: true }).first()).toBeVisible()
  await expect.element(rule.getByText('Needs confirmation', { exact: true }).first()).toBeVisible()
  await expect.element(rule.getByText('Opted out', { exact: true }).first()).not.toBeVisible()
})

// A stored Segment that counts purchases over all time.
const BOUGHT_TWICE: SegmentCondition = {
  ...EMPTY_CONDITION,
  entries: [
    {
      kind: 'event',
      selection: { kind: 'customer', action: 'purchase' },
      operator: 'atLeast',
      times: 2,
    },
  ],
}
const BUYERS = {
  archivedAt: null,
  id: testId(7),
  name: 'Buyers',
  condition: BOUGHT_TWICE,
  authors: [],
  revision: 1,
  version: 1,
  ...TIMESTAMPS,
}

test('the preview counts the Contacts the Condition being edited matches, once it is complete', async () => {
  const previews: unknown[] = []
  serveCatalogue()
  worker.use(
    getSiteEventsActionsMockHandler(eventActions(['purchase'])),
    getSiteSegmentsGetMockHandler(BUYERS),
    http.post<{ workspaceId: string }, SitePreviewSegmentInput>(
      getSiteSegmentsPreviewUrl(':workspaceId'),
      recording(previews, { count: 3, unknownEngagement: 2 }),
    ),
  )
  const { screen } = await renderWithRouter(<SegmentEditPage />, EDIT_ROUTE)
  const preview = screen.getByRole('button', { name: 'Preview segment' })

  await screen.getByLabelText('Times').clear()
  await expect.element(preview).toBeDisabled()
  await screen.getByLabelText('Times').fill('3')
  await preview.click()

  await expect
    .poll(() => previews)
    .toEqual([
      {
        condition: {
          ...EMPTY_CONDITION,
          entries: [
            {
              kind: 'event',
              selection: { kind: 'customer', action: 'purchase' },
              operator: 'atLeast',
              times: 3,
            },
          ],
        },
      },
    ])
  await expect.element(screen.getByText('3 matching contacts')).toBeInTheDocument()
  await expect
    .element(screen.getByText('2 contacts left out: their opens and clicks are not tracked'))
    .toBeInTheDocument()
})

test('a preview the server refuses says so', async () => {
  serveCatalogue()
  worker.use(
    getSiteEventsActionsMockHandler(eventActions(['purchase'])),
    getSiteSegmentsGetMockHandler(BUYERS),
    http.post<{ workspaceId: string }, SitePreviewSegmentInput>(
      getSiteSegmentsPreviewUrl(':workspaceId'),
      () => siteRefusal(500),
    ),
  )
  const { screen } = await renderWithRouter(<SegmentEditPage />, EDIT_ROUTE)

  await screen.getByRole('button', { name: 'Preview segment' }).click()

  await expect.element(screen.getByText('Failed to preview segment')).toBeInTheDocument()
})

// The Condition builder's caveat on a test of an open (ADR 0189).
const WEAK_OPEN_WARNING =
  'Email opens are a weak signal because mail apps can open messages automatically or block tracking images. Clicks are a stronger signal.'

test.each([
  ['email.opened', [WEAK_OPEN_WARNING]],
  ['message.clicked', []],
] as const)('saving a Segment that counts %s explains weak opens', async (action, warnings) => {
  const condition: SegmentCondition = {
    ...EMPTY_CONDITION,
    entries: [
      {
        kind: 'event',
        selection: { kind: 'system', action, channels: ['email'] },
        operator: 'atLeast',
        times: 1,
      },
    ],
  }
  const stored = {
    archivedAt: null,
    id: testId(7),
    name: 'Openers',
    condition,
    authors: [],
    revision: 1,
    version: 1,
    ...TIMESTAMPS,
  }
  const bodies: unknown[] = []
  serveCatalogue()
  worker.use(
    getSiteEventsActionsMockHandler(eventActions([action, 'signed_up'])),
    getSiteSegmentsGetMockHandler(stored),
    http.put<{ workspaceId: string; segmentId: string }, SiteUpdateSegmentInput>(
      getSiteSegmentsUpdateUrl(':workspaceId', ':segmentId'),
      recording(bodies, stored),
    ),
  )
  const { screen } = await renderWithRouter(<SegmentEditPage />, EDIT_ROUTE)
  await screen.getByLabelText('Name', { exact: false }).fill('Engaged')
  const warning = screen.getByText(/clicks are a stronger signal/i)
  await expect.poll(() => warning.elements().map((el) => el.textContent)).toEqual(warnings)
  await screen.getByRole('button', { name: 'Save' }).click()
  await expect.poll(() => bodies).toMatchObject([{ name: 'Engaged', condition }])
})

const purchasesWithQuantityOver = (quantity: number): SegmentCondition =>
  and({
    kind: 'event',
    selection: { kind: 'customer', action: 'purchase' },
    operator: 'atLeast',
    times: 2,
    withinDays: 7,
    filter: and({
      kind: 'property',
      key: 'products',
      test: {
        kind: 'list',
        filter: and<ElementFilterNode>(propertyIs('sku', 'Y'), {
          kind: 'property',
          key: 'quantity',
          test: { kind: 'number', operator: 'gt', value: quantity },
        }),
      },
    }),
  })

test('creates and reopens a Segment counting purchases with a qualifying line, then edits the line', async () => {
  const stored = {
    name: 'Repeat buyers',
    id: testId(7),
    archivedAt: null,
    authors: [],
    revision: 1,
    version: 1,
    ...TIMESTAMPS,
    condition: purchasesWithQuantityOver(1),
  }
  const creates: unknown[] = []
  const updates: unknown[] = []
  serveCatalogue()
  worker.use(
    getSiteEventsActionsMockHandler(eventActions(['purchase'])),
    getSiteEventsPropertyKeysMockHandler({ keys: [] }),
    http.post<{ workspaceId: string }, CreateSegmentInput>(
      getSiteSegmentsCreateUrl(':workspaceId'),
      recording(creates, stored, 201),
    ),
    getSiteSegmentsGetMockHandler(stored),
    http.put<{ workspaceId: string; segmentId: string }, SiteUpdateSegmentInput>(
      getSiteSegmentsUpdateUrl(':workspaceId', ':segmentId'),
      recording(updates, { ...stored, revision: 2, condition: purchasesWithQuantityOver(3) }),
    ),
  )
  const { screen } = await renderWithRouter(<SegmentCreatePage />, {
    ...CREATE_ROUTE,
    destinations: [{ route: segmentsEditRoute, ui: <SegmentEditPage /> }],
  })
  await screen.getByLabelText('Name', { exact: false }).fill(stored.name)
  await screen.getByRole('button', { name: 'Add rule' }).click()
  await screen.getByRole('combobox', { name: 'Field' }).click()
  await screen.getByRole('option', { name: 'Did "purchase"' }).click()
  await screen.getByRole('combobox', { name: 'Operator' }).click()
  await screen.getByRole('option', { name: 'at least (times)', exact: true }).click()
  await screen.getByLabelText('Times').fill('2')
  await screen.getByLabelText('In the last (days)').fill('7')
  await screen.getByRole('button', { name: 'Filter', exact: true }).click()

  const events = screen.getByRole('dialog', { name: 'Which events count' })
  await events.getByRole('button', { name: 'Add rule' }).click()
  await events.getByLabelText('Event property name').fill('products')
  await events.getByRole('combobox', { name: 'Operator' }).click()
  await screen.getByRole('option', { name: 'has an element matching' }).click()
  await events.getByRole('button', { name: 'Edit element filter' }).click()
  const line = screen.getByRole('dialog', { name: 'List element filter' })
  await line.getByRole('button', { name: 'Add rule' }).click()
  await line.getByLabelText('Element property name').fill('sku')
  await line.getByRole('textbox', { name: 'Value' }).fill('Y')
  await line.getByRole('button', { name: 'Add rule' }).click()
  const quantity = line.getByRole('group', { name: 'Rule 2' })
  await quantity.getByLabelText('Element property name').fill('quantity')
  await quantity.getByRole('combobox', { name: 'Operator' }).click()
  await screen.getByRole('option', { name: 'greater than', exact: true }).click()
  await quantity.getByRole('textbox', { name: 'Value' }).fill('1')
  await line.getByRole('button', { name: 'Done' }).click()
  await events.getByRole('button', { name: 'Done' }).click()
  await screen.getByRole('button', { name: 'Save', exact: true }).click()
  await expect
    .poll(() => creates)
    .toEqual([{ name: stored.name, condition: purchasesWithQuantityOver(1) }])

  await screen.getByRole('button', { name: 'Filter (1 test)', exact: true }).click()
  await events.getByRole('button', { name: 'Element filter (2 tests)', exact: true }).click()
  await expect.element(line.getByRole('textbox', { name: 'Value' }).first()).toHaveValue('Y')
  await expect.element(quantity.getByRole('textbox', { name: 'Value' })).toHaveValue('1')
  await expectAccessible()
  await quantity.getByRole('textbox', { name: 'Value' }).fill('3')
  await line.getByRole('button', { name: 'Done' }).click()
  await events.getByRole('button', { name: 'Done' }).click()
  await screen.getByRole('button', { name: 'Save', exact: true }).click()
  await expect.poll(() => updates).toEqual([{ ...stored, condition: purchasesWithQuantityOver(3) }])
})

// Saving a changed Condition makes the next version, and the uses on the current one stay on it
// (ADR 0316): the editor says so before the Save, and does not block it.
test('a changed Condition says which uses stay on the current version; a rename says nothing; Save still goes through', async () => {
  const bodies: unknown[] = []
  const stored = {
    archivedAt: null,
    id: testId(7),
    name: 'Mail users',
    condition: RULE,
    authors: [],
    revision: 1,
    version: 2,
    ...TIMESTAMPS,
  }
  serveCatalogue()
  worker.use(
    http.get<{ workspaceId: string; segmentId: string }>(
      getSiteSegmentsGetUrl(':workspaceId', ':segmentId'),
      () => HttpResponse.json(stored),
    ),
    getSiteSegmentUsesListMockHandler({
      items: [
        { id: testId(1), kind: 'broadcast', name: 'Sale', channel: 'email', segmentVersion: 2 },
        { id: testId(2), kind: 'broadcast', name: 'Old', channel: 'email', segmentVersion: 1 },
        { id: testId(3), kind: 'automation', name: 'Welcome', channel: null, segmentVersion: 2 },
      ],
    }),
    http.put<{ workspaceId: string; segmentId: string }, SiteUpdateSegmentInput>(
      getSiteSegmentsUpdateUrl(':workspaceId', ':segmentId'),
      recording(bodies, { ...stored, revision: 2 }),
    ),
  )

  const { screen } = await renderWithRouter(<SegmentEditPage />, EDIT_ROUTE)
  await expect.element(screen.getByRole('textbox', { name: 'Value' })).toHaveValue('@x')

  await screen.getByLabelText('Name', { exact: false }).fill('Renamed')
  expect(screen.getByText('Saving a changed condition', { exact: false }).elements()).toEqual([])

  await screen.getByRole('textbox', { name: 'Value' }).fill('@y')
  await expect.element(screen.getByText('Saving a changed condition makes version 3')).toBeVisible()
  await expect
    .element(screen.getByText('1 broadcast and 1 automation stay on version 2'))
    .toBeVisible()

  await screen.getByRole('button', { name: 'Save' }).click()
  await expect
    .poll(() => bodies)
    .toEqual([{ ...stored, name: 'Renamed', condition: containing('@y') }])
})
