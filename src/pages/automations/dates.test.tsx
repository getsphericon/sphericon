import { http } from 'msw'
import { expect, test } from 'vitest'

import { Weekday as zWeekday } from '../../generated/site-orval/forms.ts'
import type {
  AutomationStep,
  AutomationTrigger,
  SiteCustomFieldResource,
  SiteUpdateAutomationInput,
} from '../../generated/site-orval/models.ts'
import { getSiteAutomationsUpdateUrl } from '../../generated/site-orval/site-automations/site-automations.ts'
import { getSiteCustomFieldsListMockHandler } from '../../generated/site-orval/site-custom-fields/site-custom-fields.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import {
  draftAutomation,
  nodeButton,
  panelOf,
  renderEditor,
  save,
} from '../../test/automationEditor.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { page as pageOf, stepId, testId, TIMESTAMPS, workspace } from '../../test/payloads.ts'
import type { Screen } from '../../test/renderWithProviders.tsx'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'

// The canvas edits the date Trigger and the Wait until (ADR 0126, #1613's editor).

const UUID = /^[\da-f]{8}-[\da-f]{4}-4[\da-f]{3}-[89ab][\da-f]{3}-[\da-f]{12}$/
const anyId = expect.stringMatching(UUID)

const TAG: AutomationStep = { id: stepId(12), type: 'apply_tag', tag: 'vip' }
const EVENT: AutomationTrigger = {
  kind: 'event',
  selection: { kind: 'customer', action: 'order.paid' },
  entryPolicy: 'once',
  cooldownHours: 1,
  enrollmentKey: '',
}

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
    conditionTests: { text: [], number: [], moment: [], withinLast: false, presence: [] },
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
  await expect.element(select(screen, 'Trigger', 'Enroll a contact')).toBeVisible()
  await expect.element(trigger.getByLabelText('Cooldown, hours')).toBeVisible()
  await expectAccessible()
  await trigger.getByText('A date').click()

  await expect.element(select(screen, 'Trigger', 'Enroll a contact')).not.toBeInTheDocument()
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

// Switching what the node is (a Trigger's kind, a Wait until's form) changes no field of its form:
// the date's fields show no error until one is edited or a Save is tried (ADR 0205).
test('switching the Trigger and a Wait until to a date shows no error before an edit', async () => {
  const { screen } = await editing(EVENT, [])

  await nodeButton(screen, 'Trigger').click()
  await panelOf(screen, 'Trigger').getByText('A date').click()
  await expect.element(select(screen, 'Trigger', 'Date')).toBeVisible()
  await expect.element(screen.getByText(/is required/)).not.toBeInTheDocument()

  await screen.getByRole('button', { name: 'Add a step at the end' }).click()
  await screen.getByRole('menuitem', { name: 'Wait until' }).click()
  await panelOf(screen, 'Wait until').getByText('A date').click()
  await expect.element(select(screen, 'Wait until', 'Date')).toBeVisible()
  await expect.element(screen.getByText(/is required/)).not.toBeInTheDocument()
})

test("the date's field picker lists the birthday and only the catalogue's datetime fields", async () => {
  const { screen } = await editing(EVENT, [])

  await nodeButton(screen, 'Trigger').click()
  await panelOf(screen, 'Trigger').getByText('A date').click()
  await select(screen, 'Trigger', 'Date').click()

  await expect.element(screen.getByRole('option', { name: 'Birthday' })).toBeVisible()
  await expect.element(screen.getByRole('option', { name: 'Trial ends' })).toBeVisible()
  await expect.element(screen.getByRole('option', { name: 'Signed up' })).toBeVisible()
  await expect.element(screen.getByRole('option', { name: 'Plan' })).not.toBeInTheDocument()
})

test('the local time names the Workspace time zone a contact without one is read in', async () => {
  const { screen } = await editing(EVENT, [])

  await nodeButton(screen, 'Trigger').click()
  await panelOf(screen, 'Trigger').getByText('A date').click()

  await expect
    .element(
      screen.getByText(
        "Each contact's own time, or Europe/Berlin for a contact without a time zone",
      ),
    )
    .toBeVisible()
})

test('a birthday only repeats every year', async () => {
  const { screen } = await editing(EVENT, [])

  await nodeButton(screen, 'Trigger').click()
  const trigger = panelOf(screen, 'Trigger')
  await trigger.getByText('A date').click()
  await trigger.getByText('Once').click()
  await pick(screen, select(screen, 'Trigger', 'Date'), 'Birthday')

  await expect.element(trigger.getByRole('radio', { name: 'Once' })).toBeDisabled()
  await expect.element(trigger.getByRole('radio', { name: 'Every year' })).toBeChecked()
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

test("a Wait until on a date is edited in the date Trigger's form", async () => {
  const { screen, saved } = await editing(EVENT, [])

  await screen.getByRole('button', { name: 'Add a step at the end' }).click()
  await screen.getByRole('menuitem', { name: 'Wait until' }).click()
  const waitUntil = panelOf(screen, 'Wait until')
  await waitUntil.getByText('A date').click()

  // The fields and the note of the Trigger's date form.
  await pick(screen, select(screen, 'Wait until', 'Date'), 'Signed up')
  await expect.element(waitUntil.getByText('Repeats')).toBeVisible()
  await waitUntil.getByText('Once').click()
  await waitUntil.getByRole('textbox', { name: 'Days' }).fill('7')
  await waitUntil.getByLabelText('Local time').fill('18:30')
  await expect
    .element(waitUntil.getByText(/or Europe\/Berlin for a contact without a time zone/))
    .toBeVisible()
  await save(screen)

  await expect
    .poll(() => saved().map((body) => body.steps?.steps))
    .toEqual([
      [
        {
          id: anyId,
          type: 'wait_until',
          until: {
            form: 'date',
            field: { kind: 'customField', key: 'signed_up_at' },
            recurrence: 'once',
            offsetDays: 7,
            localTime: '18:30',
          },
        },
      ],
    ])
})

const DATE_TRIGGER: AutomationTrigger = {
  kind: 'date',
  field: { kind: 'birthday' },
  recurrence: 'yearly',
  offsetDays: -3,
  localTime: '10:00',
}
const WAITS: AutomationStep[] = [
  {
    id: stepId(21),
    type: 'wait_until',
    until: { form: 'time_of_day', localTime: '09:00', weekdays: ['monday', 'friday'] },
  },
  {
    id: stepId(22),
    type: 'wait_until',
    until: {
      form: 'date',
      field: { kind: 'customField', key: 'trial_ends_at' },
      recurrence: 'once',
      offsetDays: 0,
      localTime: '08:00',
    },
  },
]

test('a version holding a date Trigger and Wait until Steps opens editable and saves them as stored', async () => {
  const { screen, saved } = await editing(DATE_TRIGGER, WAITS)

  await nodeButton(screen, 'Trigger').click()
  await expect.element(panelOf(screen, 'Trigger').getByLabelText('Local time')).toHaveValue('10:00')
  await nodeButton(screen, 'Wait until', '09:00').click()
  await expect
    .element(panelOf(screen, 'Wait until').getByLabelText('Local time'))
    .toHaveValue('09:00')
  await nodeButton(screen, 'Wait until', '08:00').click()
  await expect
    .element(panelOf(screen, 'Wait until').getByLabelText('Local time'))
    .toHaveValue('08:00')
  await expect.element(screen.getByRole('button', { name: 'Save' })).toBeEnabled()
  await save(screen)

  await expect
    .poll(saved)
    .toMatchObject([{ trigger: DATE_TRIGGER, steps: { id: stepId(1), steps: WAITS } }])
})

// A refusal of the request's shape lists each field it refused under one general detail: each node
// shows its own.
test('a refusal of two nodes shows each its own error, on its node and in its properties', async () => {
  const triggerError = 'localTime: must match "^([01][0-9]|2[0-3]):[0-5][0-9]$"'
  const waitError = 'offsetDays: must be at most 365'
  const { screen } = await editing(DATE_TRIGGER, [TAG, ...WAITS.slice(1)])
  worker.use(
    http.put<{ workspaceId: string; automationId: string }, SiteUpdateAutomationInput>(
      getSiteAutomationsUpdateUrl(':workspaceId', ':automationId'),
      () =>
        siteRefusal(400, {
          fields: {
            'trigger.localTime': triggerError,
            'steps.steps[1].until.offsetDays': waitError,
          },
          form: 'The request is not valid.',
        }),
    ),
  )

  await save(screen)

  // The first refused node is opened.
  await expect.element(panelOf(screen, 'Trigger').getByText(triggerError)).toBeVisible()
  await expect.element(nodeButton(screen, 'Trigger').getByText(triggerError)).toBeVisible()
  const waitErrorMessage = screen.getByText(waitError)
  await expect.element(waitErrorMessage).toBeInTheDocument()
  await expect.element(screen.getByText('The request is not valid.')).not.toBeInTheDocument()

  await nodeButton(screen, 'Wait until').click()
  await expect.element(panelOf(screen, 'Wait until').getByText(waitError)).toBeVisible()
  await expect.element(nodeButton(screen, 'Wait until').getByText(waitError)).toBeVisible()
})
