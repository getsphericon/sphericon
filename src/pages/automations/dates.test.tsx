import { expect, test } from 'vitest'

import { Weekday as zWeekday } from '../../generated/site-orval/forms.ts'
import type {
  AutomationStep,
  AutomationTrigger,
  SiteCustomFieldResource,
} from '../../generated/site-orval/models.ts'
import { getSiteCustomFieldsListMockHandler } from '../../generated/site-orval/site-custom-fields/site-custom-fields.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import {
  draftAutomation,
  eventTrigger,
  nodeButton,
  panelOf,
  renderEditor,
  save,
} from '../../test/automationEditor.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  NO_CONDITION_TESTS,
  page as pageOf,
  stepId,
  testId,
  TIMESTAMPS,
  workspace,
} from '../../test/payloads.ts'
import type { Screen } from '../../test/renderWithProviders.tsx'

// The canvas edits the date Trigger and the Wait until (ADR 0126, #1613's editor).

const UUID = /^[\da-f]{8}-[\da-f]{4}-4[\da-f]{3}-[89ab][\da-f]{3}-[\da-f]{12}$/
const anyId = expect.stringMatching(UUID)

const TAG: AutomationStep = { id: stepId(12), type: 'apply_tag', tag: 'vip' }
const EVENT = eventTrigger('order.paid')

// A Custom field of the catalogue, of the type given.
function customField({
  id,
  ...field
}: { id: number } & Pick<
  SiteCustomFieldResource,
  'key' | 'name' | 'type'
>): SiteCustomFieldResource {
  return {
    id: testId(id),
    ...field,
    conditionTests: NO_CONDITION_TESTS,
    revision: 1,
    ...TIMESTAMPS,
  }
}

const CATALOGUE = [
  customField({ id: 1, key: 'trial_ends_at', name: 'Trial ends', type: 'datetime' }),
  customField({ id: 2, key: 'plan', name: 'Plan', type: 'string' }),
  customField({ id: 3, key: 'signed_up_at', name: 'Signed up', type: 'datetime' }),
]

// Renders the editor over the stored Trigger and steps, in a Workspace whose time zone is
// Europe/Berlin, recording the body of every save.
async function editing(trigger: AutomationTrigger, steps: AutomationStep[]) {
  const { screen, bodies } = await renderEditor(
    draftAutomation(steps, { trigger, name: 'Birthday flow' }),
    getSiteCustomFieldsListMockHandler(pageOf(CATALOGUE)),
    getSiteWorkspacesListMockHandler([workspace({ timezone: 'Europe/Berlin' })]),
  )
  return { screen, saved: () => bodies }
}

// The input of the Select labelled `label` in the panel, by its role: its listbox has the label too.
function select(screen: Screen, region: string, label: string) {
  return panelOf(screen, region).getByRole('combobox', { name: label, exact: true })
}

// Picks the option of the Select, once it is listed: a Custom field's, once the catalogue is read.
async function pick(screen: Screen, input: ReturnType<typeof select>, option: string) {
  await input.click()
  const listed = screen.getByRole('option', { name: option })
  await expect.element(listed).toBeVisible()
  await listed.click()
}

test('switching the Trigger to a date hides the Entry policy, cooldown and key, and saves the date alone', async () => {
  const { screen, saved } = await editing(
    { ...EVENT, entryPolicy: 'again', cooldownHours: 2, enrollmentKey: '' },
    [TAG],
  )

  await nodeButton(screen, 'Trigger').click()
  const trigger = panelOf(screen, 'Trigger')
  const policy = trigger.getByRole('radiogroup', { name: 'Enroll a contact' })
  await expect
    .element(policy.getByRole('radio', { name: 'Again after each enrollment ends' }))
    .toBeChecked()
  await expect.element(trigger.getByLabelText('Cooldown, hours')).toBeVisible()
  await expectAccessible()
  await trigger.getByText('A date').click()

  await expect.element(policy).not.toBeInTheDocument()
  await expect.element(trigger.getByLabelText('Cooldown, hours')).not.toBeInTheDocument()
  await expect.element(trigger.getByLabelText('Enrollment key')).not.toBeInTheDocument()
  await expect.element(trigger.getByLabelText('Trigger event')).not.toBeInTheDocument()
  // The exit and goal events are either kind's.
  await expect.element(trigger.getByRole('button', { name: 'Add exit event' })).toBeVisible()

  await pick(screen, select(screen, 'Trigger', 'Date'), 'Trial ends')
  await trigger.getByRole('textbox', { name: 'Days' }).fill('3')
  await pick(screen, select(screen, 'Trigger', 'Before or after'), 'Before the date')
  await trigger.getByLabelText('Local time').fill('10:00')
  await save(screen)

  await expect.poll(saved).toMatchObject([
    {
      trigger: {
        kind: 'date',
        field: { kind: 'customField', key: 'trial_ends_at' },
        recurrence: 'yearly',
        offsetDays: -3,
        localTime: '10:00',
      },
      steps: { id: stepId(1), steps: [TAG] },
    },
  ])
  expect(saved()[0]?.trigger).not.toHaveProperty('entryPolicy')
})

test('a Wait until inserted on an edge stops the Save until its time is set, then is saved', async () => {
  const { screen, saved } = await editing(EVENT, [TAG])

  await screen.getByRole('button', { name: 'Add a step before Apply tag' }).click()
  await screen.getByRole('menuitem', { name: 'Wait until' }).click()
  await save(screen)
  // The node names the field left blank.
  await expect.element(screen.getByText('Local time is required')).toBeVisible()
  expect(saved()).toEqual([])

  const waitUntil = panelOf(screen, 'Wait until')
  await waitUntil.getByLabelText('Local time').fill('09:00')
  await waitUntil.getByText('Monday', { exact: true }).click()
  await waitUntil.getByText('Tuesday', { exact: true }).click()
  await waitUntil.getByText('Wednesday', { exact: true }).click()
  await waitUntil.getByText('Thursday', { exact: true }).click()
  await waitUntil.getByText('Friday', { exact: true }).click()
  await save(screen)

  await expect
    .poll(() => saved().map((body) => body.steps?.steps))
    .toEqual([
      [
        {
          id: anyId,
          type: 'wait_until',
          until: {
            form: 'time_of_day',
            localTime: '09:00',
            // Monday to Friday, in the contract's order.
            weekdays: zWeekday.options.slice(0, 5),
          },
        },
        TAG,
      ],
    ])
})
