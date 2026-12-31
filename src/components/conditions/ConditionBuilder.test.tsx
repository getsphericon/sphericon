import { http, HttpResponse } from 'msw'
import { useState } from 'react'
import type { ComponentProps } from 'react'
import { beforeEach, expect, test, vi } from 'vitest'
import { userEvent } from 'vitest/browser'

import {
  EventCountOperator,
  LineKey,
  MomentOperator,
  NumberOperator,
  PresenceOperator,
  TextOperator,
} from '../../generated/site-orval/models.ts'
import type { RuleCondition, SegmentCondition } from '../../generated/site-orval/models.ts'
import { getSiteAutomationsListUrl } from '../../generated/site-orval/site-automations/site-automations.ts'
import { getSiteBroadcastsListUrl } from '../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { getSiteCustomFieldsListMockHandler } from '../../generated/site-orval/site-custom-fields/site-custom-fields.msw.ts'
import {
  getSiteEventsActionsMockHandler,
  getSiteEventsPropertyKeysMockHandler,
} from '../../generated/site-orval/site-events/site-events.msw.ts'
import { getSiteWorkspacesGetRevenueSettingsMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  broadcastSummary,
  and,
  eventActions,
  page,
  propertyIs,
  testId,
  TIMESTAMPS,
} from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { worker } from '../../test/worker.ts'
import { emptyGroup, toCondition } from './condition.ts'
import type { ConditionDraft } from './condition.ts'
import { ConditionBuilder } from './ConditionBuilder.tsx'

type Props = ComponentProps<typeof ConditionBuilder>

// The builder in the place given, holding its value as a form's field does: each edit is the value
// it shows next.
function Held({
  start,
  place,
  onChange,
}: { start: Props['value'] } & Pick<Props, 'place' | 'onChange'>) {
  const [value, setValue] = useState(start)
  return (
    <ConditionBuilder
      workspaceId="101"
      label="Condition"
      place={place}
      value={value}
      onChange={(draft) => {
        setValue(draft)
        onChange(draft)
      }}
    />
  )
}

// The builder of a Segment's Condition (or of the place given) in the Workspace 101, with the spy
// of the drafts it emits.
async function renderBuilder(
  value: Props['value'],
  { place = 'segment' }: Partial<Pick<Props, 'place'>> = {},
) {
  const onChange = vi.fn<Props['onChange']>()
  const { screen } = await renderWithRouter(
    <Held start={value} place={place} onChange={onChange} />,
  )
  return { screen, onChange }
}

// The Custom fields of each type, with what the server lists for the type.
function serve() {
  worker.use(
    getSiteEventsActionsMockHandler(eventActions(['purchase'])),
    getSiteCustomFieldsListMockHandler(
      page([
        {
          id: testId(1),
          key: 'plan',
          name: 'Plan',
          type: 'string',
          conditionTests: {
            text: [TextOperator.eq, TextOperator.neq, TextOperator.contains],
            number: [],
            moment: [],
            withinLast: false,
            presence: [PresenceOperator.set],
          },
          revision: 1,
          ...TIMESTAMPS,
        },
        {
          id: testId(2),
          key: 'age',
          name: 'Age',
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
        {
          id: testId(3),
          key: 'renews_at',
          name: 'Renews at',
          type: 'datetime',
          conditionTests: {
            text: [],
            number: [],
            moment: [MomentOperator.before, MomentOperator.after],
            withinLast: true,
            presence: [PresenceOperator.set],
          },
          revision: 1,
          ...TIMESTAMPS,
        },
      ]),
    ),
  )
}

beforeEach(serve)

const emailContains: SegmentCondition = and({
  kind: 'attribute',
  attribute: 'email',
  test: { kind: 'text', operator: 'contains', value: '@x' },
})

test("a Segment's builder offers no test of the triggering Event", async () => {
  const { screen } = await renderBuilder(emailContains)

  await screen.getByRole('combobox', { name: 'Field' }).click()

  await expect.element(screen.getByRole('option', { name: 'Plan', exact: true })).toBeVisible()
  await expect
    .element(screen.getByRole('option', { name: 'Event property' }))
    .not.toBeInTheDocument()
})

// An event field reads as its action: a System event by its words, a tracked action by its name.
test('an event field names a System event by its words and a tracked action as it was tracked', async () => {
  worker.use(
    getSiteEventsActionsMockHandler(
      eventActions(['purchase', 'email.opened', 'contact.consent_superseded']),
    ),
  )
  const { screen } = await renderBuilder(emailContains)

  await screen.getByRole('combobox', { name: 'Field' }).click()

  await expect.element(screen.getByRole('option', { name: 'Opened an email' })).toBeVisible()
  await expect.element(screen.getByRole('option', { name: 'Did "purchase"' })).toBeVisible()
  await expect
    .element(screen.getByRole('option', { name: 'Submitted an on-site form' }))
    .toBeVisible()
  await expect
    .element(
      screen.getByRole('option', { name: 'Consent change that arrived late and changed nothing' }),
    )
    .not.toBeInTheDocument()
})

test("a Rule's builder offers the test of the triggering Event, with its key", async () => {
  const { screen, onChange } = await renderBuilder(emptyGroup, { place: 'rule' })

  await screen.getByRole('button', { name: 'Add rule' }).click()
  await screen.getByRole('combobox', { name: 'Field' }).click()
  await screen.getByRole('option', { name: 'Event property' }).click()
  await screen.getByLabelText('Event property name').fill('url')
  await screen.getByRole('textbox', { name: 'Value' }).fill('/pricing')

  await expect
    .poll(() => onChange.mock.lastCall?.[0])
    .toEqual(
      and({
        kind: 'property',
        of: { kind: 'trigger' },
        key: 'url',
        test: { kind: 'text', operator: 'eq', value: '/pricing' },
      }),
    )
})

test("a property's presence test keeps its key and asks for no value", async () => {
  const value: RuleCondition = and({
    kind: 'property',
    of: { kind: 'trigger' },
    key: 'coupon',
    test: { kind: 'text', operator: 'eq', value: 'x' },
  })
  const { screen, onChange } = await renderBuilder(value, { place: 'rule' })

  await screen.getByRole('combobox', { name: 'Operator' }).click()
  await screen.getByRole('option', { name: 'is set' }).click()

  await expect.element(screen.getByLabelText('Event property name')).toHaveValue('coupon')
  await expect.element(screen.getByTitle('Value', { exact: true })).not.toBeInTheDocument()
  await expect
    .poll(() => onChange.mock.lastCall?.[0].entries)
    .toEqual([
      {
        kind: 'property',
        of: { kind: 'trigger' },
        key: 'coupon',
        test: { kind: 'presence', operator: 'set' },
      },
    ])
})

test('adding a rule emits the typed Condition', async () => {
  const { screen, onChange } = await renderBuilder(emptyGroup)

  await screen.getByRole('button', { name: 'Add rule' }).click()

  await expect.poll(() => onChange).toHaveBeenCalled()
  expect(onChange.mock.calls[0]?.[0]).toEqual(
    and({
      kind: 'attribute',
      attribute: 'email',
      test: { kind: 'text', operator: 'eq', value: '' },
    }),
  )
})

const counted: SegmentCondition = and({
  kind: 'event',
  selection: { kind: 'customer', action: 'purchase' },
  operator: 'atLeast',
  times: 2,
  withinDays: 7,
})

test('an event rule edits its count and its window', async () => {
  const { screen, onChange } = await renderBuilder(counted)

  await screen.getByLabelText('Times').fill('3')
  await screen.getByLabelText('In the last (days)').fill('14')

  await expect.element(screen.getByLabelText('Times')).toHaveValue('3')
  await expect.element(screen.getByLabelText('In the last (days)')).toHaveValue('14')
  await expect
    .poll(() => onChange.mock.lastCall?.[0].entries)
    .toEqual([
      {
        kind: 'event',
        selection: { kind: 'customer', action: 'purchase' },
        operator: 'atLeast',
        times: 3,
        withinDays: 14,
      },
    ])
})

// The operator the user picked stays picked while the count is typed: "at least 1" on the way to
// 15 is not turned into the "performed" preset, and an emptied count stays empty.
test('a count is typed digit by digit and can be emptied', async () => {
  const { screen, onChange } = await renderBuilder(counted)
  const times = screen.getByLabelText('Times')

  await userEvent.clear(times)
  await userEvent.type(times, '15')

  await expect.element(times).toHaveValue('15')
  await expect
    .element(screen.getByRole('combobox', { name: 'Operator' }))
    .toHaveValue('at least (times)')

  await userEvent.clear(times)

  await expect.element(times).toHaveValue('')
  await expect
    .element(screen.getByRole('combobox', { name: 'Operator' }))
    .toHaveValue('at least (times)')
  await expect
    .poll(() => onChange.mock.lastCall?.[0].entries)
    .toEqual([
      {
        kind: 'event',
        selection: { kind: 'customer', action: 'purchase' },
        operator: 'atLeast',
        withinDays: 7,
      },
    ])
})

test('a loaded count of at least once shows as the performed preset, with only its window', async () => {
  const value: SegmentCondition = and({
    kind: 'event',
    selection: { kind: 'customer', action: 'purchase' },
    operator: 'atLeast',
    times: 1,
  })
  const { screen } = await renderBuilder(value)

  await expect.element(screen.getByRole('combobox', { name: 'Operator' })).toHaveValue('performed')
  await expect.element(screen.getByLabelText('In the last (days)')).toHaveValue('')
  await expect.element(screen.getByLabelText('Times')).not.toBeInTheDocument()
})

const customFieldTests: SegmentCondition = and(
  { kind: 'customField', key: 'age', test: { kind: 'number', operator: 'gte', value: 30 } },
  { kind: 'customField', key: 'plan', test: { kind: 'text', operator: 'eq', value: 'pro' } },
  { kind: 'customField', key: 'renews_at', test: { kind: 'presence', operator: 'set' } },
)

test('a number Custom field shows a comparison with its number', async () => {
  const { screen } = await renderBuilder(customFieldTests)

  // The rules keep the order of the Condition's entries: the first is the age test.
  const age = screen.getByRole('group', { name: 'Rule 1' })
  await expect
    .element(age.getByRole('combobox', { name: 'Operator' }))
    .toHaveValue('greater than or equal to')
  await expect.element(age.getByRole('textbox', { name: 'Value' })).toHaveValue('30')
})

test('a rule picks a Channel state field: is one of the states picked, and is not', async () => {
  const { screen, onChange } = await renderBuilder(emptyGroup)

  await screen.getByRole('button', { name: 'Add rule' }).click()
  await screen.getByRole('combobox', { name: 'Field' }).click()
  await screen.getByRole('option', { name: 'SMS state' }).click()
  // The states' list opens from the box around the picked ones, which covers its input.
  await screen.getByRole('combobox', { name: 'Value' }).click({ force: true })
  await screen.getByRole('option', { name: 'Can receive' }).click()

  await expect
    .poll(() => onChange.mock.lastCall?.[0].entries)
    .toEqual([{ kind: 'channelState', channel: 'sms', operator: 'is', states: ['may_receive'] }])

  await screen.getByRole('option', { name: 'No destination' }).click()
  await screen.getByRole('combobox', { name: 'Operator' }).click()
  await screen.getByRole('option', { name: 'is not one of' }).click()

  await expect
    .poll(() => onChange.mock.lastCall?.[0].entries)
    .toEqual([
      { kind: 'channelState', channel: 'sms', operator: 'isNot', states: ['may_receive', 'none'] },
    ])
})

test('a rule picks a tracking consent field: is a state picked from the list, or is not set', async () => {
  const { screen, onChange } = await renderBuilder(emptyGroup)

  await screen.getByRole('button', { name: 'Add rule' }).click()
  await screen.getByRole('combobox', { name: 'Field' }).click()
  await screen.getByRole('option', { name: 'Email tracking consent' }).click()
  await screen.getByRole('combobox', { name: 'Value' }).click()
  await screen.getByRole('option', { name: 'denied' }).click()

  await expect
    .poll(() => onChange.mock.lastCall?.[0].entries)
    .toEqual([
      {
        kind: 'engagementTracking',
        channel: 'email',
        test: { kind: 'text', operator: 'eq', value: 'denied' },
      },
    ])

  await screen.getByRole('combobox', { name: 'Operator' }).click()
  await expect.element(screen.getByRole('option', { name: 'contains' })).not.toBeInTheDocument()
  await screen.getByRole('option', { name: 'is not set' }).click()

  await expect.element(screen.getByTitle('Value', { exact: true })).not.toBeInTheDocument()
  await expect
    .poll(() => onChange.mock.lastCall?.[0].entries)
    .toEqual([
      {
        kind: 'engagementTracking',
        channel: 'email',
        test: { kind: 'presence', operator: 'notSet' },
      },
    ])
})

test('a rule picks the kind of the last source, then asks whether it is unknown', async () => {
  const { screen, onChange } = await renderBuilder(emptyGroup)

  await screen.getByRole('button', { name: 'Add rule' }).click()
  await screen.getByRole('combobox', { name: 'Field' }).click()
  await screen.getByRole('option', { name: 'Last source: kind' }).click()
  await screen.getByRole('combobox', { name: 'Value' }).click()
  await screen.getByRole('option', { name: 'Direct' }).click()

  await expect
    .poll(() => onChange.mock.lastCall?.[0].entries)
    .toEqual([
      { kind: 'source', position: 'last', test: { kind: 'text', operator: 'eq', value: 'direct' } },
    ])

  await screen.getByRole('combobox', { name: 'Operator' }).click()
  await screen.getByRole('option', { name: 'is unknown' }).click()

  await expect.element(screen.getByTitle('Value', { exact: true })).not.toBeInTheDocument()
  await expect
    .poll(() => onChange.mock.lastCall?.[0].entries)
    .toEqual([{ kind: 'source', position: 'last', test: { kind: 'presence', operator: 'notSet' } }])
})

test('a loaded Tag shows its name and is edited as the Tag it tests', async () => {
  const value: SegmentCondition = and({ kind: 'tag', name: 'vip', operator: 'has' })
  const { screen, onChange } = await renderBuilder(value)

  await expect.element(screen.getByRole('combobox', { name: 'Field' })).toHaveValue('Tag')
  await expect.element(screen.getByRole('textbox', { name: 'Value' })).toHaveValue('vip')
  await screen.getByRole('textbox', { name: 'Value' }).fill('churned')

  await expect
    .poll(() => onChange.mock.lastCall?.[0].entries)
    .toEqual([{ kind: 'tag', name: 'churned', operator: 'has' }])
})

// An event test of a click with a filter that names an archived Broadcast and tests the link, over
// all time: it counts only the Events kept (ADR 0153).
const clickedLastMonth: SegmentCondition = and({
  kind: 'event',
  selection: { kind: 'system', action: 'message.clicked', channels: ['email'] },
  operator: 'atLeast',
  times: 2,
  filter: and(
    { kind: 'sentBy', sender: 'broadcast', id: testId(9) },
    {
      kind: 'property',
      key: 'url',
      test: { kind: 'text', operator: 'contains', value: '/pricing' },
    },
  ),
})

// What the filter of a click offers: the keys of recent clicks, the kept Broadcasts and, asked
// for, the archived ones.
function serveClicks() {
  worker.use(
    getSiteEventsActionsMockHandler(
      eventActions(['message.clicked'], { messageActions: ['message.clicked'] }),
    ),
    getSiteCustomFieldsListMockHandler(page([])),
    getSiteEventsPropertyKeysMockHandler({ keys: ['url'] }),
    http.get<{ workspaceId: string }>(getSiteBroadcastsListUrl(':workspaceId'), ({ request }) => {
      const archived = new URL(request.url).searchParams.get('archived') === 'true'
      const items = archived
        ? [{ id: testId(9), name: 'Last month', archivedAt: TIMESTAMPS.createdAt }]
        : [{ id: testId(8), name: 'Newsletter', archivedAt: null }]
      return HttpResponse.json({
        items: items.map((item) => broadcastSummary(item)),
        page: 1,
        pageSize: 100,
        totalItems: 1,
        totalPages: 1,
      })
    }),
    http.get<{ workspaceId: string }>(getSiteAutomationsListUrl(':workspaceId'), () =>
      HttpResponse.json(page([])),
    ),
  )
}

test("an event test's filter opens in its own builder, offering the senders of the message", async () => {
  serveClicks()
  const { screen } = await renderBuilder(clickedLastMonth)

  await screen.getByRole('button', { name: 'Filter (2 tests)' }).click()
  const archived = screen.getByLabelText('Offer archived broadcasts and automations')
  await expect.element(archived).toBeChecked()
  // Every Event is kept (ADR 0215): the test, with no window, carries no hint of a capped one.
  await expect.element(screen.getByText(/are kept/)).not.toBeInTheDocument()
  const sender = screen.getByRole('dialog').getByRole('combobox', { name: 'Value' })
  await expect.element(sender).toHaveValue('Last month (archived)')
  await expectAccessible()
  await screen.getByRole('button', { name: 'Done' }).click()

  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
})

test("a Branch path's event test opens its filter's builder as a Segment's does", async () => {
  serveClicks()
  const { screen } = await renderBuilder(clickedLastMonth, { place: 'branch' })

  await screen.getByRole('button', { name: 'Filter (2 tests)' }).click()

  const sender = screen.getByRole('dialog').getByRole('combobox', { name: 'Value' })
  await expect.element(sender).toHaveValue('Last month (archived)')
})

// The filter's builder is a field of its event test: what is typed in it stays with the test, a
// rule still being typed included, and shows when the filter is opened again.
test("an event test's filter keeps what was typed in it when it is opened again", async () => {
  worker.use(getSiteEventsPropertyKeysMockHandler({ keys: [] }))
  const { screen, onChange } = await renderBuilder(counted)

  await screen.getByRole('button', { name: 'Filter' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Add rule' }).click()
  await screen.getByRole('dialog').getByLabelText('Event property name').fill('coupon')
  await screen.getByRole('button', { name: 'Done' }).click()
  await screen.getByRole('button', { name: 'Filter (1 test)' }).click()

  await expect
    .element(screen.getByRole('dialog').getByLabelText('Event property name'))
    .toHaveValue('coupon')
  expect(onChange.mock.lastCall?.[0].entries).toEqual([
    {
      kind: 'event',
      selection: { kind: 'customer', action: 'purchase' },
      operator: 'atLeast',
      times: 2,
      withinDays: 7,
      filter: and(propertyIs('coupon', '')),
    },
  ])
})

const ordered: SegmentCondition = and({
  kind: 'order',
  test: { measure: 'count', operator: 'atLeast', times: 2, withinDays: 90 },
})

test('an order test edits its bound and its window', async () => {
  const { screen, onChange } = await renderBuilder(ordered)

  await expect
    .element(screen.getByRole('combobox', { name: 'Field' }))
    .toHaveValue('Number of Orders')
  await screen.getByLabelText('Orders', { exact: true }).fill('3')
  await screen.getByLabelText('In the last (days)').fill('30')

  await expect.element(screen.getByLabelText('Orders', { exact: true })).toHaveValue('3')
  await expect
    .poll(() => onChange.mock.lastCall?.[0].entries)
    .toEqual([
      { kind: 'order', test: { measure: 'count', operator: 'atLeast', times: 3, withinDays: 30 } },
    ])
})

test('an order test at most zero takes no window to mean no Order ever', async () => {
  const { screen, onChange } = await renderBuilder(
    and({ kind: 'order', test: { measure: 'count', operator: 'atLeast', times: 1 } }),
  )

  await screen.getByRole('combobox', { name: 'Operator' }).click()
  await screen.getByRole('option', { name: 'at most (times)' }).click()
  await screen.getByLabelText('Orders', { exact: true }).fill('0')

  await expect
    .poll(() => onChange.mock.lastCall?.[0].entries)
    .toEqual([{ kind: 'order', test: { measure: 'count', operator: 'atMost', times: 0 } }])
})

test('an order bound that is emptied stays empty', async () => {
  const { screen, onChange } = await renderBuilder(ordered)

  await userEvent.clear(screen.getByLabelText('Orders', { exact: true }))

  await expect
    .poll(() => onChange.mock.lastCall?.[0].entries)
    .toEqual([{ kind: 'order', test: { measure: 'count', operator: 'atLeast', withinDays: 90 } }])
})

test('the last Order is tested by a day before or after, or by a window in days', async () => {
  const { screen, onChange } = await renderBuilder(
    and({ kind: 'order', test: { measure: 'last', when: { kind: 'withinLast', days: 90 } } }),
  )
  const operator = screen.getByRole('combobox', { name: 'Operator' })

  await expect
    .element(screen.getByRole('combobox', { name: 'Field' }))
    .toHaveValue('Last Order placed')
  await expect.element(operator).toHaveValue('within the last (days)')
  await operator.click()
  await screen.getByRole('option', { name: 'is before' }).click()

  await expect
    .poll(() => onChange.mock.lastCall?.[0].entries)
    .toEqual([
      { kind: 'order', test: { measure: 'last', when: { kind: 'moment', operator: 'before' } } },
    ])
})

// The Workspace's Reporting currency, which the revenue test's currency picker offers first.
function serveReportingCurrency(reportingCurrency: 'EUR' | null) {
  worker.use(
    getSiteWorkspacesGetRevenueSettingsMockHandler({
      reportingCurrency,
      attributionWindowDays: 5,
      adWindowDays: 30,
      revision: 1,
      authoritativeOrderFeeds: [],
    }),
  )
}

const earned = (revenue: {
  amount?: string
  currency?: string
  withinDays?: number
}): ConditionDraft =>
  and({
    kind: 'order',
    test: { measure: 'revenue', operator: EventCountOperator.atLeast, ...revenue },
  })

test('a revenue test edits its amount as a decimal, its currency and its window', async () => {
  serveReportingCurrency('EUR')
  const { screen, onChange } = await renderBuilder(earned({ amount: '500.00', currency: 'EUR' }))

  await expect
    .element(screen.getByRole('combobox', { name: 'Field' }))
    .toHaveValue('Net revenue of Orders')
  await expect.element(screen.getByLabelText('Amount')).toHaveValue('500.00')
  await screen.getByLabelText('Amount').fill('12.5')
  await screen.getByLabelText('In the last (days)').fill('30')

  await expect
    .poll(() => onChange.mock.lastCall?.[0].entries)
    .toEqual([
      {
        kind: 'order',
        test: {
          measure: 'revenue',
          operator: 'atLeast',
          amount: '12.5',
          currency: 'EUR',
          withinDays: 30,
        },
      },
    ])
})

test('a revenue amount in yen has no decimals', async () => {
  serveReportingCurrency(null)
  const { screen, onChange } = await renderBuilder(earned({ amount: '500', currency: 'JPY' }))

  await expect.element(screen.getByLabelText('Amount')).toHaveValue('500')
  await screen.getByLabelText('Amount').fill('700')

  await expect
    .poll(() => onChange.mock.lastCall?.[0].entries)
    .toEqual([
      {
        kind: 'order',
        test: { measure: 'revenue', operator: 'atLeast', amount: '700', currency: 'JPY' },
      },
    ])
})

test('the currency picker offers the reporting currency first and takes it for a new test', async () => {
  serveReportingCurrency('EUR')
  const { screen, onChange } = await renderBuilder(earned({ amount: '100' }))

  await expect.element(screen.getByRole('combobox', { name: 'Currency' })).toHaveValue('EUR')
  await screen.getByRole('combobox', { name: 'Currency' }).click()

  await expect.element(screen.getByRole('option').first()).toHaveTextContent('EUR')
  await expect.element(screen.getByRole('option', { name: 'XCG' })).toBeInTheDocument()
  // Withdrawn from ISO 4217: the server refuses it, though a browser still names it.
  await expect.element(screen.getByRole('option', { name: 'ANG' })).not.toBeInTheDocument()
  await expect
    .poll(() => onChange.mock.lastCall?.[0].entries)
    .toEqual([
      {
        kind: 'order',
        test: { measure: 'revenue', operator: 'atLeast', amount: '100', currency: 'EUR' },
      },
    ])
})

test('with no reporting currency a revenue test starts with none, and takes the one chosen', async () => {
  serveReportingCurrency(null)
  const { screen, onChange } = await renderBuilder(earned({ amount: '100' }))

  await expect.element(screen.getByRole('combobox', { name: 'Currency' })).toHaveValue('')
  await screen.getByRole('combobox', { name: 'Currency' }).click()
  await screen.getByRole('option', { name: 'USD' }).click()

  await expect
    .poll(() => onChange.mock.lastCall?.[0].entries)
    .toEqual([
      {
        kind: 'order',
        test: { measure: 'revenue', operator: 'atLeast', amount: '100', currency: 'USD' },
      },
    ])
})

// An order test's line filter (ADR 0162): the keys of a line, the operators of an Event filter's
// tests, and the revenue it labels "revenue of Orders with…".
const orderedOnce: ConditionDraft = and({
  kind: 'order',
  test: { measure: 'count', operator: 'atLeast', times: 1 },
})

test("an order test's line filter offers the eight keys of a line", async () => {
  serveReportingCurrency('EUR')
  const { screen } = await renderBuilder(orderedOnce)

  await screen.getByRole('button', { name: 'Filter by lines' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByRole('button', { name: 'Add rule' }).click()
  await dialog.getByLabelText('Event property name').click()

  await Promise.all(
    Object.values(LineKey).map(async (key) => {
      await expect.element(screen.getByRole('option', { name: key, exact: true })).toBeVisible()
    }),
  )
})

test("an order test's line filter takes the operators of an Event filter and keeps its tests", async () => {
  serveReportingCurrency('EUR')
  const { screen, onChange } = await renderBuilder(orderedOnce)

  await screen.getByRole('button', { name: 'Filter by lines' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByRole('button', { name: 'Add rule' }).click()
  await dialog.getByLabelText('Event property name').click()
  await screen.getByRole('option', { name: 'sku', exact: true }).click()
  await dialog.getByRole('combobox', { name: 'Operator' }).click()
  await Promise.all(
    ['is', 'is not', 'contains', 'begins with'].map(async (operator) => {
      await expect
        .element(screen.getByRole('option', { name: operator, exact: true }))
        .toBeVisible()
    }),
  )
  await screen.getByRole('option', { name: 'contains' }).click()
  await dialog.getByRole('textbox', { name: 'Value' }).fill('mug')

  await expect
    .poll(() => onChange.mock.lastCall?.[0].entries)
    .toEqual([
      {
        kind: 'order',
        test: {
          measure: 'count',
          operator: 'atLeast',
          times: 1,
          line: and({
            kind: 'property',
            key: 'sku',
            test: { kind: 'text', operator: 'contains', value: 'mug' },
          }),
        },
      },
    ])
  await screen.getByRole('button', { name: 'Done' }).click()
  await expect.element(screen.getByRole('button', { name: 'Lines (1 test)' })).toBeVisible()
})

const withLine = (line?: ConditionDraft): ConditionDraft =>
  and({
    kind: 'order',
    test: {
      measure: 'revenue',
      operator: EventCountOperator.atLeast,
      amount: '200.00',
      currency: 'EUR',
      ...(line === undefined ? {} : { line }),
    },
  })

test('a revenue test with a line filter is labelled as the revenue of Orders with', async () => {
  serveReportingCurrency('EUR')
  const bought: ConditionDraft = and(propertyIs('category', 'C'))

  const plain = await renderBuilder(withLine())
  await expect.element(plain.screen.getByLabelText('Amount')).toHaveValue('200.00')
  await expect.element(plain.screen.getByText('revenue of Orders with…')).not.toBeInTheDocument()
  await plain.screen.unmount()
  const { screen } = await renderBuilder(withLine(bought))

  await expect.element(screen.getByText('revenue of Orders with…')).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Lines (1 test)' })).toBeVisible()
})

test('the last Order keeps the line filter of its test when it is edited', async () => {
  const line: ConditionDraft = and(propertyIs('sku', 'Y'))
  const { screen, onChange } = await renderBuilder(
    and({ kind: 'order', test: { measure: 'last', when: { kind: 'withinLast', days: 30 }, line } }),
  )

  await expect.element(screen.getByRole('button', { name: 'Lines (1 test)' })).toBeVisible()
  await screen.getByRole('combobox', { name: 'Operator' }).click()
  await screen.getByRole('option', { name: 'is before' }).click()

  await expect
    .poll(() => onChange.mock.lastCall?.[0].entries)
    .toEqual([
      {
        kind: 'order',
        test: { measure: 'last', when: { kind: 'moment', operator: 'before' }, line },
      },
    ])
})

test('an Event filter keeps two independent list tests and lets me edit a plain element', async () => {
  const { screen, onChange } = await renderBuilder(emptyGroup, { place: 'eventFilter' })
  await screen.getByRole('button', { name: 'Add rule' }).click()
  await screen.getByLabelText('Event property name').fill('products')
  await screen.getByRole('combobox', { name: 'Operator' }).click()
  await screen.getByRole('option', { name: 'has an element matching' }).click()
  await screen.getByRole('button', { name: 'Edit element filter' }).click()
  const dialog = screen.getByRole('dialog')
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Add rule' }).click()
  await dialog.getByLabelText('Element property name').fill('sku')
  await dialog.getByRole('textbox', { name: 'Value' }).fill('Y')
  await dialog.getByRole('button', { name: 'Done' }).click()
  const objectTest = {
    kind: 'property',
    key: 'products',
    test: { kind: 'list', filter: and(propertyIs('sku', 'Y')) },
  }
  await expect.poll(() => onChange.mock.lastCall?.[0].entries).toEqual([objectTest])

  const saved = toCondition(onChange.mock.lastCall?.[0] ?? emptyGroup, 'eventFilter')
  expect(saved?.entries).toEqual([objectTest])
  await screen.unmount()
  const reopened = await renderBuilder(saved ?? emptyGroup, { place: 'eventFilter' })
  await reopened.screen.getByRole('button', { name: 'Add rule' }).click()
  await reopened.screen.getByLabelText('Event property name').last().fill('products')
  await reopened.screen.getByRole('combobox', { name: 'Operator' }).last().click()
  await reopened.screen.getByRole('option', { name: 'has an element matching' }).click()
  await reopened.screen.getByRole('button', { name: 'Edit element filter' }).click()
  const second = reopened.screen.getByRole('dialog')
  await second.getByRole('button', { name: 'Add rule' }).click()
  await second.getByRole('combobox', { name: 'Field' }).click()
  await reopened.screen.getByRole('option', { name: 'Element value' }).click()
  await second.getByRole('textbox', { name: 'Value' }).fill('outdoors')
  await second.getByRole('button', { name: 'Done' }).click()

  const savedEntries = () =>
    toCondition(reopened.onChange.mock.lastCall?.[0] ?? emptyGroup, 'eventFilter')?.entries
  await expect.poll(savedEntries).toEqual([
    objectTest,
    {
      kind: 'property',
      key: 'products',
      test: {
        kind: 'list',
        filter: and({
          kind: 'property',
          test: { kind: 'text', operator: 'eq', value: 'outdoors' },
        }),
      },
    },
  ])
})
