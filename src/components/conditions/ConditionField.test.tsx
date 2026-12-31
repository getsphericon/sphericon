import { Button } from '@mantine/core'
import { beforeEach, expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'
import * as z from 'zod'

import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { submitForm } from '../../forms/submitForm.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import { RuleConditionInput as zRuleConditionInput } from '../../generated/site-orval/forms.ts'
import { EventCountOperator } from '../../generated/site-orval/models.ts'
import { getSiteCustomFieldsListMockHandler } from '../../generated/site-orval/site-custom-fields/site-custom-fields.msw.ts'
import {
  getSiteEventsActionsMockHandler,
  getSiteEventsPropertyKeysMockHandler,
} from '../../generated/site-orval/site-events/site-events.msw.ts'
import { getSiteWorkspacesGetRevenueSettingsMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { and, eventActions, page, propertyIs } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { refusedWith } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import type { ConditionDraft } from './condition.ts'
import { ConditionField } from './ConditionField.tsx'

const REQUIRED = 'This field is required'
const SAVE = 'Save'

// A form whose one field is a Rule's Condition, checked by its generated schema as the Rule's own
// form is, and whose write is refused at the fields given.
function ConditionForm({
  start,
  refused,
}: {
  start: ConditionDraft
  refused: Record<string, string[]>
}) {
  // As the Rule's form types it: the generated schema's type stops at the entries.
  const defaultValues: { condition: z.input<typeof zRuleConditionInput> } = { condition: start }
  const form = useAppForm({
    defaultValues,
    validators: {
      onDynamic: z.object({ condition: zRuleConditionInput }),
      onSubmitAsync: async ({ formApi }): Promise<Refused> =>
        refusedBy(formApi, Object.keys(refused).length === 0 ? undefined : refusedWith(refused)),
    },
  })
  return (
    <form
      onSubmit={(event) => {
        event.preventDefault()
        void submitForm(form)
      }}
    >
      <form.AppField name="condition">
        {() => <ConditionField workspaceId="101" label="Condition" place="rule" />}
      </form.AppField>
      <Button type="submit">{SAVE}</Button>
    </form>
  )
}

async function renderField(start: ConditionDraft, refused: Record<string, string[]> = {}) {
  const { screen } = await renderWithRouter(<ConditionForm start={start} refused={refused} />)
  return { screen, save: async () => screen.getByRole('button', { name: SAVE }).click() }
}

beforeEach(() => {
  worker.use(
    getSiteEventsActionsMockHandler(eventActions(['purchase'])),
    getSiteCustomFieldsListMockHandler(page([])),
    getSiteEventsPropertyKeysMockHandler({ keys: [] }),
    getSiteWorkspacesGetRevenueSettingsMockHandler({
      reportingCurrency: null,
      attributionWindowDays: 5,
      adWindowDays: 30,
      revision: 1,
      authoritativeOrderFeeds: [],
    }),
  )
})

// A Condition of leaves of several kinds, some still blank.
const draft = (...entries: ConditionDraft['entries']): ConditionDraft => and(...entries)

const tag = (name: string) => ({ kind: 'tag' as const, name, operator: 'has' as const })
const counted = {
  kind: 'event' as const,
  selection: { kind: 'customer' as const, action: 'purchase' },
  operator: EventCountOperator.atLeast,
}
const orders = { measure: 'count' as const, operator: EventCountOperator.atLeast }
const revenue = { measure: 'revenue' as const, operator: EventCountOperator.atLeast }
const keyless = {
  kind: 'property' as const,
  of: { kind: 'trigger' as const },
  test: { kind: 'text' as const, operator: 'eq' as const, value: 'x' },
}

test.each<{ blank: string; start: ConditionDraft; input: string }>([
  { blank: 'property key', start: draft(keyless), input: 'Event property name' },
  { blank: 'event count', start: draft(counted), input: 'Times' },
  { blank: 'order count', start: draft({ kind: 'order', test: orders }), input: 'Orders' },
  {
    blank: 'revenue amount',
    start: draft({ kind: 'order', test: { ...revenue, currency: 'EUR' } }),
    input: 'Amount',
  },
  {
    blank: 'revenue currency',
    start: draft({ kind: 'order', test: { ...revenue, amount: '100' } }),
    input: 'Currency',
  },
])('a blank $blank is required once the form is submitted', async ({ start, input }) => {
  const { screen, save } = await renderField(start)
  // A select names its list as it names its input, so the input is found by its role.
  const editor = screen
    .getByRole('textbox', { name: input, exact: true })
    .or(screen.getByRole('combobox', { name: input, exact: true }))
  await expect.element(editor).toBeVisible()
  await expect.element(screen.getByText(REQUIRED)).not.toBeInTheDocument()

  await save()

  await expect.element(editor).toHaveAccessibleDescription(REQUIRED)
})

test('a count typed after the submit clears its error, and emptied again shows it', async () => {
  const { screen, save } = await renderField(draft(counted))
  const times = screen.getByLabelText('Times')
  await save()
  await expect.element(times).toHaveAccessibleDescription(REQUIRED)

  await times.fill('15')
  await expect.element(screen.getByText(REQUIRED)).not.toBeInTheDocument()

  await userEvent.clear(times)
  await expect.element(times).toHaveAccessibleDescription(REQUIRED)
})

test("a refusal of a test's value shows at that leaf's editor, in a group too", async () => {
  const start = draft(tag('vip'), draft(tag('new'), { ...keyless, key: 'plan' }))
  const { screen, save } = await renderField(start, {
    'condition.entries[0].name': ['No such Tag'],
    'condition.entries[1].entries[1].test.value': ['Not a plan'],
  })

  await save()

  const valueOf = (rule: string) =>
    screen.getByRole('group', { name: rule, exact: true }).getByRole('textbox', { name: 'Value' })
  await expect.element(valueOf('Rule 1')).toHaveAccessibleDescription('No such Tag')
  await expect.element(valueOf('Rule 2.2')).toHaveAccessibleDescription('Not a plan')
  await expect.element(valueOf('Rule 2.1')).not.toHaveAccessibleDescription('Not a plan')
})

test('a refusal of a test with no value to edit shows in its rule', async () => {
  const start = draft(tag('vip'), {
    kind: 'attribute',
    attribute: 'city',
    test: { kind: 'presence', operator: 'set' },
  })
  const { screen, save } = await renderField(start, {
    'condition.entries[1].test.operator': ['Not a test of a city'],
  })

  await save()

  await expect
    .element(screen.getByRole('group', { name: 'Rule 2' }).getByText('Not a test of a city'))
    .toBeVisible()
})

test('a refusal that names no leaf shows under the Condition', async () => {
  const { screen, save } = await renderField(draft(tag('vip')), {
    condition: ['Too many tests'],
  })

  await save()

  await expect.element(screen.getByText('Too many tests')).toBeVisible()
  await expect
    .element(screen.getByRole('group', { name: 'Rule 1' }).getByText('Too many tests'))
    .not.toBeInTheDocument()
})

// The rules' ids are the builder's own after an edit, not their places.
test('an error lands on its rule after rules were added and removed', async () => {
  const { screen, save } = await renderField(draft(tag('gone'), tag('kept'), counted), {
    'condition.entries[2].name': ['No such Tag'],
  })
  const rule = (place: number) => screen.getByRole('group', { name: `Rule ${place}`, exact: true })

  await rule(1).getByRole('button', { name: 'Remove rule' }).click()
  await screen.getByRole('button', { name: 'Add rule' }).click()
  await rule(3).getByRole('combobox', { name: 'Field' }).click()
  await screen.getByRole('option', { name: 'Tag', exact: true }).click()
  await rule(3).getByRole('textbox', { name: 'Value' }).fill('added')
  await save()
  await expect.element(rule(2).getByLabelText('Times')).toHaveAccessibleDescription(REQUIRED)

  await rule(2).getByLabelText('Times').fill('2')
  await save()

  await expect
    .element(rule(3).getByRole('textbox', { name: 'Value' }))
    .toHaveAccessibleDescription('No such Tag')
})

test.each<{ filter: string; start: ConditionDraft; path: string; open: string }>([
  {
    filter: "an event test's filter",
    start: draft(tag('vip'), {
      ...counted,
      times: 2,
      filter: draft(propertyIs('sku', 'A'), propertyIs('plan', 'B')),
    }),
    path: 'condition.entries[1].filter.entries[1].test.value',
    open: 'Filter (2 tests)',
  },
  {
    filter: "an order test's line filter",
    start: draft({
      kind: 'order',
      test: {
        ...orders,
        times: 2,
        line: draft(propertyIs('sku', 'A'), propertyIs('category', 'B')),
      },
    }),
    path: 'condition.entries[0].test.line.entries[1].test.value',
    open: 'Lines (2 tests)',
  },
])("a refusal of a leaf of $filter shows at its button, and at the leaf's editor", async (row) => {
  const { screen, save } = await renderField(row.start, { [row.path]: ['Not a value'] })

  await save()
  await expect.element(screen.getByText('Not a value')).toBeVisible()
  const button = screen.getByRole('button', { name: row.open })
  await expect.element(button).toHaveAccessibleDescription('Not a value')
  await button.click()

  const value = screen
    .getByRole('dialog')
    .getByRole('group', { name: 'Rule 2' })
    .getByRole('textbox', { name: 'Value' })
  // The focus has moved from the form into the filter's window, and the refusal stays.
  await value.click()
  await expect.element(value).toHaveAccessibleDescription('Not a value')
  await expectAccessible()
})
