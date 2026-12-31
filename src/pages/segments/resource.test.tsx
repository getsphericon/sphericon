import { isEqual } from 'es-toolkit'
import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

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
  SiteSegmentResource,
} from '../../generated/site-orval/models.ts'
import { getSiteCustomFieldsListMockHandler } from '../../generated/site-orval/site-custom-fields/site-custom-fields.msw.ts'
import {
  getSiteEventsActionsMockHandler,
  getSiteEventsPropertyKeysMockHandler,
} from '../../generated/site-orval/site-events/site-events.msw.ts'
import {
  getSiteSegmentUsesListMockHandler,
  getSiteSegmentsGetMockHandler,
  getSiteSegmentsPreviewMockHandler,
} from '../../generated/site-orval/site-segments/site-segments.msw.ts'
import {
  getSiteSegmentsCreateUrl,
  getSiteSegmentsGetUrl,
  getSiteSegmentsPreviewUrl,
  getSiteSegmentsUpdateUrl,
} from '../../generated/site-orval/site-segments/site-segments.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as segmentsDuplicateRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/duplicate.tsx'
import { Route as segmentsEditRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/edit.tsx'
import { Route as segmentsDetailRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/index.tsx'
import { Route as segmentsCreateRoute } from '../../routes/workspaces/$workspaceId/segments/new.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  and,
  EMPTY_CONDITION,
  eventActions,
  NO_CONTACT_FIELDS,
  page,
  propertyIs,
  testId,
  TIMESTAMPS,
  workspace,
} from '../../test/payloads.ts'
import { readAgain } from '../../test/queryClients.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { revisioned } from '../../test/revisioned.ts'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { SegmentDetailPage } from './detail.tsx'
import { SegmentCreatePage, SegmentDuplicatePage, SegmentEditPage } from './resource.tsx'

const RULE = containing('@x')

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

// A stored Segment as it is read.
function segment(fields: Partial<SiteSegmentResource> = {}): SiteSegmentResource {
  return {
    archivedAt: null,
    id: testId(7),
    name: 'Mail users',
    condition: RULE,
    authors: [],
    revision: 1,
    version: 1,
    ...TIMESTAMPS,
    ...fields,
  }
}

const CREATE_ROUTE = routeMount(segmentsCreateRoute, { workspaceId: '101' })

const EDIT_ROUTE = routeMount(segmentsEditRoute, { workspaceId: '101', segmentId: testId(7) })

// Everything the segment form reads besides the segment itself (condition builder catalogues).
function serveCatalogue() {
  worker.use(
    getSiteEventsActionsMockHandler(eventActions()),
    getSiteCustomFieldsListMockHandler(page([])),
    getSiteSegmentUsesListMockHandler({ items: [] }),
    getSiteSegmentsPreviewMockHandler({ count: 0, contacts: [], unknownEngagement: 0 }),
  )
}

// The builder shows the form's Condition: the one the server answered a Save with, and, while the
// form is untouched, a newer one read again after another window saved it.
test('the builder shows the Condition a Save was answered with, and one read again while the form is untouched', async () => {
  const stored = revisioned(segment())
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
    getSiteSegmentsGetMockHandler(segment({ name: 'Buyers', condition })),
    http.put<{ workspaceId: string; segmentId: string }, SiteUpdateSegmentInput>(
      getSiteSegmentsUpdateUrl(':workspaceId', ':segmentId'),
      async ({ request }) => {
        const body: unknown = await request.json()
        bodies.push(body)
        return HttpResponse.json(segment({ name: 'Buyers', condition, revision: 2 }))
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
      segment({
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
      }),
    ])
})

// An archived Segment is read-only until it is unarchived (ADR 0100): its edit URL opens its page,
// which has no Edit, instead of a form whose Save would answer 409.
test('an archived segment opens its page instead of the form', async () => {
  serveCatalogue()
  worker.use(
    http.get<{ workspaceId: string; segmentId: string }>(
      getSiteSegmentsGetUrl(':workspaceId', ':segmentId'),
      () => HttpResponse.json(segment({ archivedAt: '2026-01-02T00:00:00Z' })),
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
    getSiteSegmentsGetMockHandler(segment({ name: 'Buyers', condition: EVERY_LEAF })),
    http.put<{ workspaceId: string; segmentId: string }, SiteUpdateSegmentInput>(
      getSiteSegmentsUpdateUrl(':workspaceId', ':segmentId'),
      recording(bodies, segment({ name: 'Buyers', condition: EVERY_LEAF, revision: 2 })),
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
        ...segment({ name: 'Buyers' }),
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

const BUYERS = segment({ name: 'Buyers', condition: BOUGHT_TWICE })

// The count of a Condition that only one Contact is shown for.
function matching(count: number, email: string, unknownEngagement: number) {
  return HttpResponse.json({
    count,
    contacts: [
      { ...NO_CONTACT_FIELDS, id: testId(count), email, tags: [], revision: 1, ...TIMESTAMPS },
    ],
    unknownEngagement,
  })
}

// Counts the stored Condition of BUYERS one way and any other, the edited one, another.
function previewOf(answers: { saved: () => Response; edited: () => Response }) {
  return http.post<{ workspaceId: string }, SitePreviewSegmentInput>(
    getSiteSegmentsPreviewUrl(':workspaceId'),
    async ({ request }) => {
      const { condition } = await request.json()
      return isEqual(condition, BOUGHT_TWICE) ? answers.saved() : answers.edited()
    },
  )
}

test('the edited Condition is counted by itself, once it is complete, beside what the saved one matches', async () => {
  serveCatalogue()
  worker.use(
    getSiteEventsActionsMockHandler(eventActions(['purchase'])),
    getSiteSegmentsGetMockHandler(BUYERS),
    previewOf({
      saved: () => matching(5, 'twice@example.com', 0),
      edited: () => matching(3, 'thrice@example.com', 2),
    }),
  )
  const { screen } = await renderWithRouter(<SegmentEditPage />, EDIT_ROUTE)
  const match = screen.getByRole('region', { name: 'Matching contacts' })
  await expect.element(match.getByText('5 matching contacts')).toBeVisible()
  await expect.element(match.getByRole('link', { name: 'twice@example.com' })).toBeVisible()

  await screen.getByLabelText('Times').clear()
  await expect.element(match.getByText('Complete the condition to see who matches')).toBeVisible()
  await screen.getByLabelText('Times').fill('3')

  await expect.element(match.getByText('3 matching contacts')).toBeVisible()
  await expect.element(match.getByText('With the saved condition: 5')).toBeVisible()
  await expect.element(match.getByRole('link', { name: 'thrice@example.com' })).toBeVisible()
  await expect
    .element(match.getByText('2 contacts left out: their opens and clicks are not tracked'))
    .toBeVisible()
  await expectAccessible()
})

test('a duplicate starts from the condition under a name that says so, and is made on Save', async () => {
  const creates: unknown[] = []
  serveCatalogue()
  worker.use(
    getSiteEventsActionsMockHandler(eventActions(['purchase'])),
    getSiteSegmentsGetMockHandler(BUYERS),
    http.post<{ workspaceId: string }, CreateSegmentInput>(
      getSiteSegmentsCreateUrl(':workspaceId'),
      recording(
        creates,
        segment({ id: testId(42), name: 'Copy of Buyers', condition: BOUGHT_TWICE }),
        201,
      ),
    ),
  )
  const { screen, router } = await renderWithRouter(
    <SegmentDuplicatePage />,
    routeMount(segmentsDuplicateRoute, { workspaceId: '101', segmentId: testId(7) }),
  )

  await expect
    .element(screen.getByLabelText('Name', { exact: false }))
    .toHaveValue('Copy of Buyers')
  expect(creates).toEqual([])
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => creates).toEqual([{ name: 'Copy of Buyers', condition: BOUGHT_TWICE }])
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(
      routeMount(segmentsDetailRoute, { workspaceId: '101', segmentId: testId(42) }).initialPath,
    )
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
  const stored = segment({ name: 'Repeat buyers', condition: purchasesWithQuantityOver(1) })
  const creates: unknown[] = []
  const updates: unknown[] = []
  serveCatalogue()
  worker.use(
    getSiteWorkspacesListMockHandler([workspace()]),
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
    destinations: [
      { route: segmentsDetailRoute, ui: <SegmentDetailPage /> },
      { route: segmentsEditRoute, ui: <SegmentEditPage /> },
    ],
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
  await screen.getByRole('link', { name: 'Edit' }).click()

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
  const stored = segment({ version: 2 })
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
        {
          id: testId(3),
          kind: 'onsiteForm',
          name: 'Footer form',
          channel: null,
          segmentVersion: 2,
        },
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
    .element(screen.getByText('1 broadcast and 1 on-site form stay on version 2'))
    .toBeVisible()

  await screen.getByRole('button', { name: 'Save' }).click()
  await expect
    .poll(() => bodies)
    .toEqual([{ ...stored, name: 'Renamed', condition: containing('@y') }])
})
