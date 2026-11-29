import { useQuery } from '@tanstack/react-query'
import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  siteSegmentsGetOptions,
  siteSegmentsListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import {
  handleSiteCustomFieldsList,
  handleSiteEventsActions,
  handleSiteSegmentsCreate,
  handleSiteSegmentsGet,
  handleSiteSegmentsList,
  handleSiteSegmentsUpdate,
} from '../../generated/site/msw.gen.ts'
import { NumberOperator, PresenceOperator, TextOperator } from '../../generated/site/types.gen.ts'
import type { SegmentCondition } from '../../generated/site/types.gen.ts'
import { zSiteSegmentsUpdateBody } from '../../generated/site/zod.gen.ts'
import { Route as segmentsEditRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/edit.tsx'
import { Route as segmentsDetailRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/index.tsx'
import { Route as segmentsCreateRoute } from '../../routes/workspaces/$workspaceId/segments/new.tsx'
import { page, TIMESTAMPS, testId } from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { routeMount } from '../../test/routeMount.ts'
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

const CREATE_ROUTE = routeMount(segmentsCreateRoute, { workspaceId: 'TestWs01' })

const EDIT_ROUTE = routeMount(segmentsEditRoute, { workspaceId: 'TestWs01', segmentId: testId(7) })

// Stands in for the segments list screen: an active list query, so invalidation after a save
// is observable as a refetch.
function ListProbe() {
  useQuery(siteSegmentsListOptions({ path: { workspaceId: 'TestWs01' } }))
  return null
}

function DetailProbe() {
  useQuery(siteSegmentsGetOptions({ path: { workspaceId: 'TestWs01', id: testId(7) } }))
  return null
}

// Everything the segment form reads besides the segment itself (condition builder catalogues).
function serveCatalogue() {
  worker.use(
    handleSiteEventsActions({
      body: { actions: [], eventsKeptDays: 400, messageActions: [], keptActions: [] },
    }),
    handleSiteCustomFieldsList({ body: page([], 0) }),
  )
}

test('creating a segment sends name and a rule, refreshes the list and opens the edit page; there is no type selector', async () => {
  const bodies: unknown[] = []
  let listFetches = 0
  serveCatalogue()
  worker.use(
    handleSiteSegmentsCreate(async ({ request }) => {
      bodies.push(await request.json())
      return HttpResponse.json({ id: testId(42), name: 'Everyone' }, { status: 201 })
    }),
    handleSiteSegmentsList(() => {
      listFetches++
      return HttpResponse.json({ items: [], totalItems: 0 })
    }),
  )

  const { screen, navigate } = await renderWithRouter(
    <>
      <ListProbe />
      <SegmentCreatePage />
    </>,
    CREATE_ROUTE,
  )
  await expect.poll(() => listFetches).toBe(1)
  expect(screen.getByLabelText('Type').elements()).toEqual([])

  await screen.getByLabelText('Name', { exact: false }).fill('Everyone')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => bodies.length).toBe(1)
  // A new segment starts as the empty rule group, which matches every contact.
  expect(bodies).toEqual([
    { name: 'Everyone', condition: { kind: 'group', combinator: 'and', entries: [] } },
  ])
  await expect.element(screen.getByText('Segment created')).toBeInTheDocument()
  await expect.poll(() => listFetches).toBe(2)
  await expect.poll(() => navigate.mock.calls.length).toBe(1)
  expect(navigate.mock.calls[0]?.[0]).toMatchObject({
    params: { workspaceId: 'TestWs01', segmentId: testId(42) },
  })
})

test('a blank name is rejected before anything is sent', async () => {
  const bodies: unknown[] = []
  serveCatalogue()
  worker.use(
    handleSiteSegmentsCreate(async ({ request }) => {
      bodies.push(await request.json())
      return HttpResponse.json({ id: testId(1) }, { status: 201 })
    }),
  )

  const { screen } = await renderWithRouter(<SegmentCreatePage />, CREATE_ROUTE)

  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByLabelText('Name', { exact: false })).toBeInvalid()
  expect(bodies).toEqual([])
})

test('editing shows the stored rule untouched, saves a renamed segment and refreshes list and detail', async () => {
  const bodies: unknown[] = []
  let detailFetches = 0
  let listFetches = 0
  serveCatalogue()
  worker.use(
    handleSiteSegmentsUpdate(async ({ request }) => {
      bodies.push(await request.json())
      return HttpResponse.json({ id: testId(7), name: 'Renamed', condition: RULE, revision: 2 })
    }),
    handleSiteSegmentsList(() => {
      listFetches++
      return HttpResponse.json({ items: [], totalItems: 0 })
    }),
    handleSiteSegmentsGet(() => {
      detailFetches++
      return HttpResponse.json({ id: testId(7), name: 'Mail users', condition: RULE, revision: 1 })
    }),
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

  await expect.poll(() => bodies).toEqual([{ revision: 1, name: 'Renamed', condition: RULE }])
  await expect.element(screen.getByText('Segment updated')).toBeInTheDocument()
  await expect.poll(() => listFetches).toBe(2)
  await expect.poll(() => detailFetches).toBeGreaterThan(1)
})

test('editing shows an error alert when the segment cannot be loaded', async () => {
  serveCatalogue()
  worker.use(
    handleSiteSegmentsGet(() => problem(404, { title: 'Not Found', detail: 'segment not found' })),
  )

  const { screen } = await renderWithRouter(<SegmentEditPage />, EDIT_ROUTE)

  await expect.element(screen.getByText('Failed to load segments')).toBeVisible()
  await expect.element(screen.getByText('segment not found')).toBeVisible()
})

test('a successful save reloads the Condition editor from the saved definition', async () => {
  serveCatalogue()
  worker.use(
    handleSiteSegmentsGet({
      body: {
        id: testId(7),
        name: 'Mail users',
        condition: RULE,
        authors: [],
        revision: 1,
        ...TIMESTAMPS,
      },
    }),
    handleSiteSegmentsUpdate({
      body: {
        id: testId(7),
        name: 'Everyone',
        condition: { kind: 'group', combinator: 'and', entries: [] },
        authors: [],
        revision: 1,
        ...TIMESTAMPS,
      },
    }),
  )

  const { screen } = await renderWithRouter(<SegmentEditPage />, EDIT_ROUTE)
  await expect.element(screen.getByTestId('value-editor')).toHaveValue('@x')
  await screen.getByLabelText('Name', { exact: false }).fill('Everyone')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('Segment updated')).toBeInTheDocument()
  await expect.element(screen.getByTestId('value-editor')).not.toBeInTheDocument()
})

test('an unfinished Condition is refused, then saves its completed structured edit', async () => {
  const bodies: unknown[] = []
  const condition: SegmentCondition = {
    kind: 'group',
    combinator: 'and',
    entries: [{ kind: 'event', action: 'purchased', operator: 'atLeast', times: 2, withinDays: 7 }],
  }
  serveCatalogue()
  worker.use(
    handleSiteEventsActions({
      body: { actions: ['purchased'], eventsKeptDays: 400, messageActions: [], keptActions: [] },
    }),
    handleSiteSegmentsGet({
      body: { id: testId(7), name: 'Buyers', condition, authors: [], revision: 1, ...TIMESTAMPS },
    }),
    handleSiteSegmentsUpdate(async ({ request }) => {
      const body: unknown = await request.json()
      bodies.push(body)
      return HttpResponse.json({
        id: testId(7),
        name: 'Buyers',
        condition,
        revision: 2,
        ...TIMESTAMPS,
      })
    }),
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
        revision: 1,
        name: 'Buyers',
        condition: {
          kind: 'group',
          combinator: 'and',
          entries: [
            { kind: 'event', action: 'purchased', operator: 'atLeast', times: 3, withinDays: 7 },
          ],
        },
      },
    ])
})

test('editing shows no form while the segment loads, then the loaded values', async () => {
  const gate = Promise.withResolvers<undefined>()
  serveCatalogue()
  worker.use(
    handleSiteSegmentsGet(async () => {
      await gate.promise
      return HttpResponse.json({ id: testId(7), name: 'Mail users', condition: RULE, revision: 1 })
    }),
  )

  const { screen } = await renderWithRouter(<SegmentEditPage />, EDIT_ROUTE)

  await expect.element(screen.getByLabelText('Name', { exact: false })).not.toBeInTheDocument()
  gate.resolve(undefined)

  await expect.element(screen.getByLabelText('Name', { exact: false })).toHaveValue('Mail users')
})

test('an edit made while Save is pending stays after the acknowledgement, and leaving asks first', async () => {
  const gate = requestGate()
  let stored = { id: testId(7), name: 'Mail users', condition: RULE, revision: 1, ...TIMESTAMPS }
  serveCatalogue()
  worker.use(
    handleSiteSegmentsGet(() => HttpResponse.json(stored)),
    handleSiteSegmentsUpdate(async ({ request }) => {
      const body = zSiteSegmentsUpdateBody.parse(await request.json())
      await gate.hold()
      stored = { ...stored, name: body.name ?? stored.name, revision: stored.revision + 1 }
      return HttpResponse.json(stored)
    }),
  )

  const { screen, router } = await renderWithRouter(<SegmentEditPage />, EDIT_ROUTE)
  await screen.getByLabelText('Name', { exact: false }).fill('Saved name')
  await screen.getByRole('button', { name: 'Save' }).click()
  await gate.received
  await screen.getByLabelText('Name', { exact: false }).fill('Newer name')
  gate.release()

  await expect.element(screen.getByText('Segment updated')).toBeInTheDocument()
  await expect.element(screen.getByLabelText('Name', { exact: false })).toHaveValue('Newer name')
  router.history.push('/workspaces/TestWs01')
  await expect.element(screen.getByRole('dialog', { name: 'Leave without saving?' })).toBeVisible()
})

test('leaving while Save is pending does not ask when nothing was edited since', async () => {
  const received = Promise.withResolvers<undefined>()
  serveCatalogue()
  worker.use(
    handleSiteSegmentsGet({
      body: {
        id: testId(7),
        name: 'Mail users',
        condition: RULE,
        authors: [],
        revision: 1,
        ...TIMESTAMPS,
      },
    }),
    handleSiteSegmentsUpdate(async () => {
      received.resolve(undefined)
      // The write is never answered.
      return Promise.withResolvers<never>().promise
    }),
  )

  const { screen, router } = await renderWithRouter(<SegmentEditPage />, EDIT_ROUTE)
  await screen.getByLabelText('Name', { exact: false }).fill('Saved name')
  await screen.getByRole('button', { name: 'Save' }).click()
  await received.promise
  router.history.push('/workspaces/TestWs01')

  await expect.poll(() => router.history.location.pathname).toBe('/workspaces/TestWs01')
  expect(screen.getByRole('dialog', { name: 'Leave without saving?' }).elements()).toEqual([])
})

// An archived Segment is read-only until it is unarchived (ADR 0100): its edit URL opens its page,
// which has no Edit, instead of a form whose Save would answer 409.
test('an archived segment opens its page instead of the form', async () => {
  serveCatalogue()
  worker.use(
    handleSiteSegmentsGet(() =>
      HttpResponse.json({
        id: testId(7),
        name: 'Mail users',
        condition: RULE,
        archivedAt: '2026-01-02T00:00:00Z',
      }),
    ),
  )

  const { screen, navigate } = await renderWithRouter(<SegmentEditPage />, EDIT_ROUTE)

  await expect
    .poll(() => navigate)
    .toHaveBeenCalledWith({
      to: segmentsDetailRoute.to,
      params: { workspaceId: 'TestWs01', segmentId: testId(7) },
      replace: true,
    })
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
    { kind: 'telegram', operator: 'has' },
    { kind: 'sms', operator: 'doesNotHave' },
    {
      kind: 'group',
      combinator: 'and',
      entries: [
        { kind: 'customField', key: 'seats', test: { kind: 'number', operator: 'gte', value: 10 } },
        { kind: 'customField', key: 'seats', test: { kind: 'presence', operator: 'set' } },
        { kind: 'event', action: 'purchased', operator: 'atLeast', times: 3, withinDays: 7 },
      ],
    },
  ],
}

test("a Segment's Condition edited in the builder is saved in the typed shape it was read in", async () => {
  const bodies: unknown[] = []
  serveCatalogue()
  worker.use(
    handleSiteEventsActions({
      body: { actions: ['purchased'], eventsKeptDays: 400, messageActions: [], keptActions: [] },
    }),
    handleSiteCustomFieldsList({
      body: page([
        {
          id: testId(1),
          key: 'seats',
          name: 'Seats',
          type: 'number',
          conditionTests: {
            text: [TextOperator.EQ, TextOperator.NEQ],
            number: [NumberOperator.GT, NumberOperator.GTE, NumberOperator.LT, NumberOperator.LTE],
            moment: [],
            withinLast: false,
            presence: [PresenceOperator.SET],
          },
          revision: 1,
          ...TIMESTAMPS,
        },
      ]),
    }),
    handleSiteSegmentsGet({
      body: {
        id: testId(7),
        name: 'Buyers',
        condition: EVERY_LEAF,
        authors: [],
        revision: 1,
        ...TIMESTAMPS,
      },
    }),
    handleSiteSegmentsUpdate(async ({ request }) => {
      bodies.push(await request.json())
      return HttpResponse.json({
        id: testId(7),
        name: 'Buyers',
        condition: EVERY_LEAF,
        revision: 2,
        ...TIMESTAMPS,
      })
    }),
  )

  const { screen } = await renderWithRouter(<SegmentEditPage />, EDIT_ROUTE)
  await expect.element(screen.getByTestId('value-editor').first()).toHaveValue('vip')
  await screen.getByTestId('value-editor').first().fill('churned')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        revision: 1,
        name: 'Buyers',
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
