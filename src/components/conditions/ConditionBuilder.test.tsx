import { HttpResponse } from 'msw'
import { useState } from 'react'
import type { ComponentProps } from 'react'
import { expect, test, vi } from 'vitest'
import { userEvent } from 'vitest/browser'

import {
  handleSiteAutomationsList,
  handleSiteBroadcastsList,
  handleSiteCustomFieldsList,
  handleSiteEventsActions,
  handleSiteEventsPropertyKeys,
  handleSiteWorkspacesGetRevenueSettings,
} from '../../generated/site/msw.gen.ts'
import {
  EventCountOperator,
  LineKey,
  MomentOperator,
  NumberOperator,
  PresenceOperator,
  TextOperator,
} from '../../generated/site/types.gen.ts'
import type { RuleCondition, SegmentCondition } from '../../generated/site/types.gen.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { eventActions, page, testId, TIMESTAMPS } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { worker } from '../../test/worker.ts'
import { emptyGroup } from './condition.ts'
import type { ConditionDraft } from './condition.ts'
import { ConditionBuilder } from './ConditionBuilder.tsx'

// The Custom fields of each type, with what the server lists for the type.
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

// The builder of a Segment's Condition (or of the place given) in the Workspace 101.
async function renderBuilder(
  value: Props['value'],
  {
    place = 'segment',
    onChange = vi.fn<() => void>(),
  }: Partial<Pick<Props, 'place' | 'onChange'>> = {},
) {
  return renderWithRouter(<Held start={value} place={place} onChange={onChange} />)
}

function serve() {
  worker.use(
    handleSiteEventsActions({
      body: eventActions(['purchase']),
    }),
    handleSiteCustomFieldsList({
      body: page([
        {
          id: testId(1),
          key: 'plan',
          name: 'Plan',
          type: 'string',
          conditionTests: {
            text: [TextOperator.EQ, TextOperator.NEQ, TextOperator.CONTAINS],
            number: [],
            moment: [],
            withinLast: false,
            presence: [PresenceOperator.SET],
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
            text: [TextOperator.EQ, TextOperator.NEQ],
            number: [NumberOperator.GT, NumberOperator.GTE, NumberOperator.LT, NumberOperator.LTE],
            moment: [],
            withinLast: false,
            presence: [PresenceOperator.SET],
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
            moment: [MomentOperator.BEFORE, MomentOperator.AFTER],
            withinLast: true,
            presence: [PresenceOperator.SET],
          },
          revision: 1,
          ...TIMESTAMPS,
        },
      ]),
    }),
  )
}

const emailContains: SegmentCondition = {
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

test("a Segment's builder offers no test of the triggering Event", async () => {
  serve()
  const { screen } = await renderBuilder(emailContains)

  await screen.getByRole('combobox', { name: 'Field' }).click()

  await expect.element(screen.getByRole('option', { name: 'Plan', exact: true })).toBeVisible()
  await expect
    .element(screen.getByRole('option', { name: 'Event property' }))
    .not.toBeInTheDocument()
})

// An event field reads as its action: a System event by its words, a tracked action by its name.
test('an event field names a System event by its words and a tracked action as it was tracked', async () => {
  serve()
  worker.use(
    handleSiteEventsActions({
      body: eventActions(['purchase', 'email.opened']),
    }),
  )
  const { screen } = await renderBuilder(emailContains)

  await screen.getByRole('combobox', { name: 'Field' }).click()

  await expect.element(screen.getByRole('option', { name: 'Opened an email' })).toBeVisible()
  await expect.element(screen.getByRole('option', { name: 'Did "purchase"' })).toBeVisible()
})

test("a Rule's builder offers the test of the triggering Event, with its key", async () => {
  serve()
  const onChange = vi.fn<(draft: ConditionDraft) => void>()
  const { screen } = await renderBuilder(emptyGroup, { place: 'rule', onChange })

  await screen.getByRole('button', { name: 'Add rule' }).click()
  await screen.getByRole('combobox', { name: 'Field' }).click()
  await screen.getByRole('option', { name: 'Event property' }).click()
  await screen.getByLabelText('Event property name').fill('url')
  await screen.getByRole('textbox', { name: 'Value' }).fill('/pricing')

  await expect
    .poll(() => onChange.mock.lastCall?.[0])
    .toEqual({
      kind: 'group',
      combinator: 'and',
      entries: [
        {
          kind: 'property',
          of: { kind: 'trigger' },
          key: 'url',
          test: { kind: 'text', operator: 'eq', value: '/pricing' },
        },
      ],
    })
})

test("a property's presence test keeps its key and asks for no value", async () => {
  serve()
  const onChange = vi.fn<(draft: ConditionDraft) => void>()
  const value: RuleCondition = {
    kind: 'group',
    combinator: 'and',
    entries: [
      {
        kind: 'property',
        of: { kind: 'trigger' },
        key: 'coupon',
        test: { kind: 'text', operator: 'eq', value: 'x' },
      },
    ],
  }
  const { screen } = await renderBuilder(value, { place: 'rule', onChange })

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
  serve()
  const onChange = vi.fn<(draft: ConditionDraft) => void>()
  const { screen } = await renderBuilder(emptyGroup, { onChange })

  await screen.getByRole('button', { name: 'Add rule' }).click()

  await expect.poll(() => onChange).toHaveBeenCalled()
  expect(onChange.mock.calls[0]?.[0]).toEqual({
    kind: 'group',
    combinator: 'and',
    entries: [
      {
        kind: 'attribute',
        attribute: 'email',
        test: { kind: 'text', operator: 'eq', value: '' },
      },
    ],
  })
})

const counted: SegmentCondition = {
  kind: 'group',
  combinator: 'and',
  entries: [{ kind: 'event', action: 'purchase', operator: 'atLeast', times: 2, withinDays: 7 }],
}

test('an event rule edits its count and its window', async () => {
  serve()
  const onChange = vi.fn<(draft: ConditionDraft) => void>()
  const { screen } = await renderBuilder(counted, { onChange })

  await screen.getByLabelText('Times').fill('3')
  await screen.getByLabelText('In the last (days)').fill('14')

  await expect.element(screen.getByLabelText('Times')).toHaveValue('3')
  await expect.element(screen.getByLabelText('In the last (days)')).toHaveValue('14')
  await expect
    .poll(() => onChange.mock.lastCall?.[0].entries)
    .toEqual([{ kind: 'event', action: 'purchase', operator: 'atLeast', times: 3, withinDays: 14 }])
})

// The operator the user picked stays picked while the count is typed: "at least 1" on the way to
// 15 is not turned into the "performed" preset, and an emptied count stays empty and required.
test('a count is typed digit by digit and can be emptied', async () => {
  serve()
  const onChange = vi.fn<(draft: ConditionDraft) => void>()
  const { screen } = await renderBuilder(counted, { onChange })
  const times = screen.getByLabelText('Times')

  await userEvent.clear(times)
  await userEvent.type(times, '15')

  await expect.element(times).toHaveValue('15')
  await expect
    .element(screen.getByRole('combobox', { name: 'Operator' }))
    .toHaveValue('at least (times)')

  await userEvent.clear(times)

  await expect.element(times).toHaveValue('')
  await expect.element(screen.getByText('This field is required')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('combobox', { name: 'Operator' }))
    .toHaveValue('at least (times)')
  await expect
    .poll(() => onChange.mock.lastCall?.[0].entries)
    .toEqual([{ kind: 'event', action: 'purchase', operator: 'atLeast', withinDays: 7 }])
})

test('a loaded count of at least once shows as the performed preset, with only its window', async () => {
  serve()
  const value: SegmentCondition = {
    kind: 'group',
    combinator: 'and',
    entries: [{ kind: 'event', action: 'purchase', operator: 'atLeast', times: 1 }],
  }
  const { screen } = await renderBuilder(value)

  await expect.element(screen.getByRole('combobox', { name: 'Operator' })).toHaveValue('performed')
  await expect.element(screen.getByLabelText('In the last (days)')).toHaveValue('')
  await expect.element(screen.getByLabelText('Times')).not.toBeInTheDocument()
})

const customFieldTests: SegmentCondition = {
  kind: 'group',
  combinator: 'and',
  entries: [
    { kind: 'customField', key: 'age', test: { kind: 'number', operator: 'gte', value: 30 } },
    { kind: 'customField', key: 'plan', test: { kind: 'text', operator: 'eq', value: 'pro' } },
    { kind: 'customField', key: 'renews_at', test: { kind: 'presence', operator: 'set' } },
  ],
}

test('a number Custom field shows a comparison with its number', async () => {
  serve()
  const { screen } = await renderBuilder(customFieldTests)

  // The rules keep the order of the Condition's entries: the first is the age test.
  const age = screen.getByRole('group', { name: 'Rule 1' })
  await expect
    .element(age.getByRole('combobox', { name: 'Operator' }))
    .toHaveValue('greater than or equal to')
  await expect.element(age.getByRole('textbox', { name: 'Value' })).toHaveValue('30')
})

test('a rule picks a Channel state field: is one of the states picked, and is not', async () => {
  serve()
  const onChange = vi.fn<(draft: ConditionDraft) => void>()
  const { screen } = await renderBuilder(emptyGroup, { onChange })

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
  serve()
  const onChange = vi.fn<(draft: ConditionDraft) => void>()
  const { screen } = await renderBuilder(emptyGroup, { onChange })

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

test('a loaded Tag shows its name and is edited as the Tag it tests', async () => {
  serve()
  const onChange = vi.fn<(draft: ConditionDraft) => void>()
  const value: SegmentCondition = {
    kind: 'group',
    combinator: 'and',
    entries: [{ kind: 'tag', name: 'vip', operator: 'has' }],
  }
  const { screen } = await renderBuilder(value, { onChange })

  await expect.element(screen.getByRole('combobox', { name: 'Field' })).toHaveValue('Tag')
  await expect.element(screen.getByRole('textbox', { name: 'Value' })).toHaveValue('vip')
  await screen.getByRole('textbox', { name: 'Value' }).fill('churned')

  await expect
    .poll(() => onChange.mock.lastCall?.[0].entries)
    .toEqual([{ kind: 'tag', name: 'churned', operator: 'has' }])
})

// An event test of a click with a filter that names an archived Broadcast and tests the link, over
// all time: it counts only the Events kept (ADR 0153).
const clickedLastMonth: SegmentCondition = {
  kind: 'group',
  combinator: 'and',
  entries: [
    {
      kind: 'event',
      action: 'email.clicked',
      operator: 'atLeast',
      times: 2,
      filter: {
        kind: 'group',
        combinator: 'and',
        entries: [
          { kind: 'sentBy', sender: 'broadcast', id: testId(9) },
          {
            kind: 'property',
            key: 'url',
            test: { kind: 'text', operator: 'contains', value: '/pricing' },
          },
        ],
      },
    },
  ],
}

// What the filter of a click offers: the keys of recent clicks, the kept Broadcasts and, asked
// for, the archived ones.
function serveClicks() {
  worker.use(
    handleSiteEventsActions({
      body: eventActions(['email.clicked'], { messageActions: ['email.clicked'] }),
    }),
    handleSiteCustomFieldsList({ body: page([]) }),
    handleSiteEventsPropertyKeys({ body: { keys: ['url'] } }),
    handleSiteBroadcastsList(({ request }) => {
      const archived = new URL(request.url).searchParams.get('archived') === 'true'
      const items = archived
        ? [{ id: testId(9), name: 'Last month', archivedAt: TIMESTAMPS.createdAt }]
        : [{ id: testId(8), name: 'Newsletter', archivedAt: null }]
      return HttpResponse.json({ items, page: 1, pageSize: 100, totalItems: 1, totalPages: 1 })
    }),
    handleSiteAutomationsList(() => HttpResponse.json(page([]))),
  )
}

test("an event test's filter opens in its own builder, offering the senders of the message", async () => {
  serveClicks()
  const { screen } = await renderBuilder(clickedLastMonth)

  await screen.getByRole('button', { name: 'Filter (2 tests)' }).click()
  // Every Event is kept (ADR 0215): the test, with no window, carries no hint of a capped one.
  await expect.element(screen.getByText(/are kept/)).not.toBeInTheDocument()

  const archived = screen.getByLabelText('Offer archived broadcasts and automations')
  await expect.element(archived).toBeChecked()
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
  serve()
  worker.use(handleSiteEventsPropertyKeys({ body: { keys: [] } }))
  const onChange = vi.fn<(draft: ConditionDraft) => void>()
  const { screen } = await renderBuilder(counted, { onChange })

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
      action: 'purchase',
      operator: 'atLeast',
      times: 2,
      withinDays: 7,
      filter: {
        kind: 'group',
        combinator: 'and',
        entries: [
          { kind: 'property', key: 'coupon', test: { kind: 'text', operator: 'eq', value: '' } },
        ],
      },
    },
  ])
})

const ordered: SegmentCondition = {
  kind: 'group',
  combinator: 'and',
  entries: [
    { kind: 'order', test: { measure: 'count', operator: 'atLeast', times: 2, withinDays: 90 } },
  ],
}

test('an order test edits its bound and its window', async () => {
  serve()
  const onChange = vi.fn<(draft: ConditionDraft) => void>()
  const { screen } = await renderBuilder(ordered, { onChange })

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
  serve()
  const onChange = vi.fn<(draft: ConditionDraft) => void>()
  const { screen } = await renderBuilder(
    {
      kind: 'group',
      combinator: 'and',
      entries: [{ kind: 'order', test: { measure: 'count', operator: 'atLeast', times: 1 } }],
    },
    { onChange },
  )

  await screen.getByRole('combobox', { name: 'Operator' }).click()
  await screen.getByRole('option', { name: 'at most (times)' }).click()
  await screen.getByLabelText('Orders', { exact: true }).fill('0')

  await expect
    .poll(() => onChange.mock.lastCall?.[0].entries)
    .toEqual([{ kind: 'order', test: { measure: 'count', operator: 'atMost', times: 0 } }])
})

test('an order bound that is emptied stays empty and required', async () => {
  serve()
  const onChange = vi.fn<(draft: ConditionDraft) => void>()
  const { screen } = await renderBuilder(ordered, { onChange })

  await userEvent.clear(screen.getByLabelText('Orders', { exact: true }))

  await expect.element(screen.getByText('This field is required')).toBeInTheDocument()
  await expect
    .poll(() => onChange.mock.lastCall?.[0].entries)
    .toEqual([{ kind: 'order', test: { measure: 'count', operator: 'atLeast', withinDays: 90 } }])
})

test('the last Order is tested by a day before or after, or by a window in days', async () => {
  serve()
  const onChange = vi.fn<(draft: ConditionDraft) => void>()
  const { screen } = await renderBuilder(
    {
      kind: 'group',
      combinator: 'and',
      entries: [
        { kind: 'order', test: { measure: 'last', when: { kind: 'withinLast', days: 90 } } },
      ],
    },
    { onChange },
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
    handleSiteWorkspacesGetRevenueSettings({
      body: { reportingCurrency, attributionWindowDays: 5, revision: 1 },
    }),
  )
}

const earned = (revenue: {
  amount?: number
  currency?: string
  withinDays?: number
}): ConditionDraft => ({
  kind: 'group',
  combinator: 'and',
  entries: [
    {
      kind: 'order',
      test: { measure: 'revenue', operator: EventCountOperator.AT_LEAST, ...revenue },
    },
  ],
})

test('a revenue test edits its amount in major units, its currency and its window', async () => {
  serve()
  serveReportingCurrency('EUR')
  const onChange = vi.fn<(draft: ConditionDraft) => void>()
  const { screen } = await renderBuilder(earned({ amount: 50000, currency: 'EUR' }), { onChange })

  await expect
    .element(screen.getByRole('combobox', { name: 'Field' }))
    .toHaveValue('Net revenue of Orders')
  await expect.element(screen.getByLabelText('Amount')).toHaveValue('500')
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
          amount: 1250,
          currency: 'EUR',
          withinDays: 30,
        },
      },
    ])
})

test("a revenue amount is in the currency's minor unit: a yen has no decimals", async () => {
  serve()
  serveReportingCurrency(null)
  const onChange = vi.fn<(draft: ConditionDraft) => void>()
  const { screen } = await renderBuilder(earned({ amount: 500, currency: 'JPY' }), { onChange })

  await expect.element(screen.getByLabelText('Amount')).toHaveValue('500')
  await screen.getByLabelText('Amount').fill('700')

  await expect
    .poll(() => onChange.mock.lastCall?.[0].entries)
    .toEqual([
      {
        kind: 'order',
        test: { measure: 'revenue', operator: 'atLeast', amount: 700, currency: 'JPY' },
      },
    ])
})

test('the currency picker offers the reporting currency first and takes it for a new test', async () => {
  serve()
  serveReportingCurrency('EUR')
  const onChange = vi.fn<(draft: ConditionDraft) => void>()
  const { screen } = await renderBuilder(earned({ amount: 100 }), { onChange })

  await expect.element(screen.getByRole('combobox', { name: 'Currency' })).toHaveValue('EUR')
  await screen.getByRole('combobox', { name: 'Currency' }).click()

  await expect.element(screen.getByRole('option').first()).toHaveTextContent('EUR')
  await expect
    .poll(() => onChange.mock.lastCall?.[0].entries)
    .toEqual([
      {
        kind: 'order',
        test: { measure: 'revenue', operator: 'atLeast', amount: 100, currency: 'EUR' },
      },
    ])
})

test('with no reporting currency a revenue test requires a currency to be chosen', async () => {
  serve()
  serveReportingCurrency(null)
  const onChange = vi.fn<(draft: ConditionDraft) => void>()
  const { screen } = await renderBuilder(earned({ amount: 100 }), { onChange })

  await expect.element(screen.getByText('This field is required')).toBeInTheDocument()
  await expect.element(screen.getByRole('combobox', { name: 'Currency' })).toHaveValue('')
  await screen.getByRole('combobox', { name: 'Currency' }).click()
  await screen.getByRole('option', { name: 'USD' }).click()

  await expect
    .poll(() => onChange.mock.lastCall?.[0].entries)
    .toEqual([
      {
        kind: 'order',
        test: { measure: 'revenue', operator: 'atLeast', amount: 100, currency: 'USD' },
      },
    ])
})

// An order test's line filter (ADR 0162): the keys of a line, the operators of an Event filter's
// tests, and the revenue it labels "revenue of Orders with…".
const orderedOnce: ConditionDraft = {
  kind: 'group',
  combinator: 'and',
  entries: [{ kind: 'order', test: { measure: 'count', operator: 'atLeast', times: 1 } }],
}

test("an order test's line filter offers the eight keys of a line", async () => {
  serve()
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
  serve()
  serveReportingCurrency('EUR')
  const onChange = vi.fn<(draft: ConditionDraft) => void>()
  const { screen } = await renderBuilder(orderedOnce, { onChange })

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
          line: {
            kind: 'group',
            combinator: 'and',
            entries: [
              {
                kind: 'property',
                key: 'sku',
                test: { kind: 'text', operator: 'contains', value: 'mug' },
              },
            ],
          },
        },
      },
    ])
  await screen.getByRole('button', { name: 'Done' }).click()
  await expect.element(screen.getByRole('button', { name: 'Lines (1 test)' })).toBeVisible()
})

const withLine = (line?: ConditionDraft): ConditionDraft => ({
  kind: 'group',
  combinator: 'and',
  entries: [
    {
      kind: 'order',
      test: {
        measure: 'revenue',
        operator: EventCountOperator.AT_LEAST,
        amount: 20000,
        currency: 'EUR',
        ...(line === undefined ? {} : { line }),
      },
    },
  ],
})

test('a revenue test with a line filter is labelled as the revenue of Orders with', async () => {
  serve()
  serveReportingCurrency('EUR')
  const bought: ConditionDraft = {
    kind: 'group',
    combinator: 'and',
    entries: [
      { kind: 'property', key: 'category', test: { kind: 'text', operator: 'eq', value: 'C' } },
    ],
  }

  const plain = await renderBuilder(withLine())
  await expect.element(plain.screen.getByText('revenue of Orders with…')).not.toBeInTheDocument()
  await plain.screen.unmount()
  const { screen } = await renderBuilder(withLine(bought))

  await expect.element(screen.getByText('revenue of Orders with…')).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Lines (1 test)' })).toBeVisible()
})

test('the last Order keeps the line filter of its test when it is edited', async () => {
  serve()
  const onChange = vi.fn<(draft: ConditionDraft) => void>()
  const line: ConditionDraft = {
    kind: 'group',
    combinator: 'and',
    entries: [{ kind: 'property', key: 'sku', test: { kind: 'text', operator: 'eq', value: 'Y' } }],
  }
  const { screen } = await renderBuilder(
    {
      kind: 'group',
      combinator: 'and',
      entries: [
        { kind: 'order', test: { measure: 'last', when: { kind: 'withinLast', days: 30 }, line } },
      ],
    },
    { onChange },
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
