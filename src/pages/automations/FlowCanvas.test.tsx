import { http } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import type {
  AutomationReport,
  AutomationStep,
  SiteUpdateAutomationInput,
} from '../../generated/site-orval/models.ts'
import { getSiteAutomationReportsGetMockHandler } from '../../generated/site-orval/site-automations/site-automations.msw.ts'
import { getSiteAutomationsUpdateUrl } from '../../generated/site-orval/site-automations/site-automations.ts'
import { getSiteBrandKitGetMockHandler } from '../../generated/site-orval/site-brand-kit/site-brand-kit.msw.ts'
import {
  addAtEnd,
  draftAutomation,
  eventTrigger,
  nodeButton,
  panelOf,
  renderEditor,
  save,
} from '../../test/automationEditor.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  NO_AUTOMATION_REPORT,
  NO_REVENUE_PER_RECIPIENT,
  stepId,
  testId,
  DEFAULT_FOOTER,
  DEFAULT_STYLE,
  hex,
  UNSAVED_BRAND_KIT,
  UUID,
} from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'

const WAIT: AutomationStep = { id: stepId(11), type: 'wait', seconds: 60 }
const TAG: AutomationStep = { id: stepId(12), type: 'apply_tag', tag: 'vip' }

// Renders the editor over the stored steps and the Automation's report, recording the body of
// every save.
async function editing(steps: AutomationStep[], report: AutomationReport = NO_AUTOMATION_REPORT) {
  return renderEditor(
    draftAutomation(steps, { trigger: eventTrigger('message.clicked') }),
    getSiteAutomationReportsGetMockHandler(report),
  )
}

test('inserting a Step on an edge puts it there, with an id of its own, edited in its panel', async () => {
  const { screen, saved } = await editing([WAIT, TAG])

  await screen.getByRole('button', { name: 'Add a step before Apply tag' }).click()
  await screen.getByRole('menuitem', { name: 'Remove tag' }).click()
  await screen.getByRole('textbox', { name: 'Tag' }).fill('lead')
  await expectAccessible()
  await save(screen)

  await expect
    .poll(saved)
    .toEqual([[WAIT, { id: expect.stringMatching(UUID), type: 'remove_tag', tag: 'lead' }, TAG]])
})

test('removing a single Step needs no confirmation, and leaves the open panel open', async () => {
  const { screen, saved } = await editing([WAIT, TAG])
  await nodeButton(screen, 'Apply tag').click()

  await screen
    .getByRole('group', { name: 'Wait', exact: true })
    .getByRole('button', { name: 'Remove step' })
    .click()

  await expect.element(nodeButton(screen, 'Wait')).not.toBeInTheDocument()
  await expect.element(screen.getByRole('textbox', { name: 'Tag' })).toHaveValue('vip')
  await save(screen)
  await expect.poll(saved).toEqual([[TAG]])
})

test('a wait and a tag step are edited in the side panel and saved', async () => {
  const { screen, saved } = await editing([WAIT, TAG])

  await nodeButton(screen, 'Wait').click()
  await screen.getByRole('textbox', { name: 'Wait (seconds)' }).fill('7200')
  await nodeButton(screen, 'Apply tag').click()
  await screen.getByRole('textbox', { name: 'Tag' }).fill('customer')
  await save(screen)

  await expect.poll(saved).toEqual([
    [
      { ...WAIT, seconds: 7200 },
      { ...TAG, tag: 'customer' },
    ],
  ])
})

test("a Step's field shows its error at the Save, which stops on it", async () => {
  const { screen, saved } = await editing([TAG])

  await nodeButton(screen, 'Apply tag').click()
  await screen.getByRole('textbox', { name: 'Tag' }).fill('')
  await userEvent.tab()
  await expect.element(screen.getByText('This field is required')).not.toBeInTheDocument()
  await save(screen)

  // The Save sends nothing, and the Step's node says what is wrong beside its field.
  await expect.element(screen.getByText('This field is required')).toBeVisible()
  await expect.element(screen.getByText('Tag is required')).toBeVisible()
  expect(saved()).toEqual([])
})

// The contract bounds a wait below at zero seconds: no wait at all is a wait the server takes.
test('a wait of zero seconds is saved', async () => {
  const { screen, saved } = await editing([WAIT])

  await nodeButton(screen, 'Wait').click()
  await screen.getByRole('textbox', { name: 'Wait (seconds)' }).fill('0')
  await save(screen)

  await expect.poll(saved).toEqual([[{ ...WAIT, seconds: 0 }]])
})

test('a wait left blank stops the Save, its node saying so', async () => {
  const { screen, saved } = await editing([WAIT])

  await nodeButton(screen, 'Wait').click()
  await screen.getByRole('textbox', { name: 'Wait (seconds)' }).clear()
  await save(screen)

  await expect.element(nodeButton(screen, 'Wait', 'is required')).toBeVisible()
  expect(saved()).toEqual([])
})

// The server trims a tag (ADR 0206): a tag of spaces is sent as typed, and its refusal shows on the
// Step's node and in its panel.
test("a tag of spaces is sent as typed, and the server's refusal shows on its node", async () => {
  const refusal = 'a tag step needs a tag name'
  const sent: unknown[] = []
  const { screen } = await editing([TAG])
  worker.use(
    http.put<{ workspaceId: string; automationId: string }, SiteUpdateAutomationInput>(
      getSiteAutomationsUpdateUrl(':workspaceId', ':automationId'),
      recording(sent, () =>
        siteRefusal(400, {
          fields: { 'steps.steps[0].tag': refusal },
          form: 'The request is not valid.',
        }),
      ),
    ),
  )

  await nodeButton(screen, 'Apply tag').click()
  await screen.getByRole('textbox', { name: 'Tag' }).fill('   ')
  await save(screen)

  await expect.element(nodeButton(screen, 'Apply tag', refusal)).toBeVisible()
  await expect
    .element(panelOf(screen, 'Apply tag').getByRole('textbox', { name: 'Tag' }))
    .toHaveAccessibleDescription(refusal)
  expect(sent).toMatchObject([{ steps: { steps: [{ ...TAG, tag: '   ' }] } }])
})

test('an HTTP step and an email step inserted on the canvas are edited in their panels and saved', async () => {
  const { screen, saved } = await editing([])

  await addAtEnd(screen, 'Call a URL')
  await panelOf(screen, 'Call a URL').getByRole('textbox', { name: 'Name' }).fill('coupon')
  await screen.getByRole('textbox', { name: 'URL' }).fill('https://hooks.example.com/x')
  await addAtEnd(screen, 'Send email')
  await screen.getByRole('textbox', { name: 'Subject' }).fill('Welcome')
  await save(screen)

  await expect.poll(saved).toEqual([
    [
      {
        id: expect.stringMatching(UUID),
        type: 'http',
        name: 'coupon',
        body: '{}',
        headers: [],
        url: 'https://hooks.example.com/x',
        secret: '',
      },
      {
        id: expect.stringMatching(UUID),
        type: 'email',
        subject: 'Welcome',
        previewText: '',
        // A new step is written in the Brand kit's style (ADR 0218).
        style: DEFAULT_STYLE,
        integrationId: null,
        // and starts with the Brand kit's footer (ADR 0255).
        doc: DEFAULT_FOOTER,
      },
    ],
  ])
})

// A new email step is created in the Brand kit's style (ADR 0218), as a new Template is: saved
// before anything is written in its panel, it carries that style.
test("a new email step saved untouched carries the Brand kit's style", async () => {
  const kit = { ...UNSAVED_BRAND_KIT, saved: true, accentColor: hex('ff5500'), buttonRadius: 12 }
  worker.use(getSiteBrandKitGetMockHandler(kit))
  const { screen, saved } = await editing([])

  await addAtEnd(screen, 'Send email')
  await save(screen)

  await expect.poll(saved).toEqual([
    [
      {
        id: expect.stringMatching(UUID),
        type: 'email',
        subject: '',
        previewText: '',
        style: { ...DEFAULT_STYLE, accentColor: hex('ff5500'), buttonRadius: 12 },
        integrationId: null,
        doc: DEFAULT_FOOTER,
      },
    ],
  ])
})

test("a send Step's node shows what it sent and skipped by its id, none of them zero", async () => {
  const email: AutomationStep = {
    id: stepId(14),
    type: 'email',
    subject: 'Welcome',
    previewText: '',
    style: DEFAULT_STYLE,
    body: '',
    integrationId: null,
    doc: null,
  }
  const sms: AutomationStep = {
    id: stepId(15),
    type: 'sms',
    text: 'Hi',
    linkTracking: true,
    integrationId: null,
  }
  // The figures follow a Step by its id, whatever its place: the SMS sent from an earlier version
  // where it stood first, and a Step since removed sent too.
  const { screen } = await editing([email, WAIT, sms], {
    ...NO_AUTOMATION_REPORT,
    steps: [
      {
        clicked: 0,
        workspaceResults: [],
        stepId: sms.id,
        figures: { channel: 'sms', delivered: 0, undelivered: 0, clicks: 0, unsubscribed: 0 },
        sent: 1204,
        unconfirmed: 0,
        skipped: 12,
        skippedByReason: [],
        waitingByCause: [],
        singleZone: 0,
        revenuePerRecipient: NO_REVENUE_PER_RECIPIENT,
      },
      {
        clicked: 0,
        workspaceResults: [],
        stepId: stepId(99),
        figures: { channel: 'telegram', clicks: 0, unsubscribed: 0 },
        sent: 7,
        unconfirmed: 0,
        skipped: 3,
        skippedByReason: [],
        waitingByCause: [],
        singleZone: 0,
        revenuePerRecipient: NO_REVENUE_PER_RECIPIENT,
      },
    ],
  })

  await expect.element(nodeButton(screen, 'Send SMS')).toMatchTextContent('1,204 sent · 12 skipped')
  await expect.element(nodeButton(screen, 'Send email')).toMatchTextContent('0 sent · 0 skipped')
  await expect.element(nodeButton(screen, 'Wait')).not.toMatchTextContent('sent')
})

test("a Split's path is marked by its goal, whatever its Results show", async () => {
  const split: AutomationStep = {
    id: stepId(40),
    type: 'split',
    conversionWindowDays: 7,
    paths: [
      { id: stepId(41), weight: 50, steps: [] },
      { id: stepId(42), weight: 50, steps: [] },
    ],
  }
  const first = { pathId: stepId(41), count: 200, successes: 60, value: 0.3 }
  const second = { pathId: stepId(42), count: 200, successes: 20, value: 0.1 }
  // Worse on the goal, and above the first path on a Result by an interval that leaves zero out.
  const { screen } = await editing([split], {
    ...NO_AUTOMATION_REPORT,
    splits: [
      {
        stepId: split.id,
        version: 1,
        conversionWindowDays: 7,
        paths: [
          { pathId: stepId(41), enrollments: 200, counted: 200, conversions: 60 },
          { pathId: stepId(42), enrollments: 200, counted: 200, conversions: 20 },
        ],
        comparisons: [
          {
            figure: 'goal_rate',
            control: first,
            path: second,
            difference: -0.2,
            lower: -0.3,
            upper: -0.1,
            status: 'significant',
            direction: 'worse',
          },
        ],
        absent: [],
        workspaceResults: [
          {
            resultId: testId(1),
            name: 'Trial started',
            paths: [
              { pathId: stepId(41), conversions: 20 },
              { pathId: stepId(42), conversions: 100 },
            ],
            comparisons: [
              {
                control: { ...first, successes: 20, value: 0.1 },
                path: { ...second, successes: 100, value: 0.5 },
                difference: 0.4,
                lower: 0.3,
                upper: 0.5,
              },
            ],
          },
        ],
      },
    ],
  })

  await expect.element(nodeButton(screen, 'Path 2')).toMatchTextContent('Worse')
  await expect.element(nodeButton(screen, 'Path 2')).not.toMatchTextContent('Better')
})

test('a Set field, Notify, Enroll and Record opt-out node show what each did and skipped by its id', async () => {
  const steps: AutomationStep[] = [
    { id: stepId(30), type: 'set_field', field: 'plan', value: { kind: 'clear' } },
    { id: stepId(32), type: 'notify', membershipIds: [], text: 'Hi' },
    { id: stepId(31), type: 'enroll', automationId: testId(6) },
    {
      id: stepId(33),
      type: 'record_opt_out',
      channel: 'sms',
      sendingSource: { kind: 'everything' },
    },
  ]
  const { screen } = await editing(steps, {
    ...NO_AUTOMATION_REPORT,
    setFieldSteps: [
      {
        stepId: stepId(30),
        done: 1204,
        skippedTotal: 12,
        skipped: { noProperty: 12, typeMismatch: 0, noField: 0 },
      },
    ],
    notifySteps: [
      {
        stepId: stepId(32),
        done: 5,
        skippedTotal: 2,
        skipped: { noMembers: 0, notifyCap: 2, noSystemSender: 0, renderFailed: 0 },
      },
    ],
    optOutSteps: [{ stepId: stepId(33), done: 3, skippedTotal: 4, skipped: { noDestination: 4 } }],
  })

  await expect
    .element(nodeButton(screen, 'Set a field'))
    .toMatchTextContent('1,204 done · 12 skipped')
  await expect
    .element(nodeButton(screen, 'Notify the team'))
    .toMatchTextContent('5 done · 2 skipped')
  await expect
    .element(nodeButton(screen, 'Record opt-out'))
    .toMatchTextContent('3 done · 4 skipped')
  // Nothing went through the Enroll: the report leaves it out, which is zero.
  await expect
    .element(nodeButton(screen, 'Enroll in an automation'))
    .toMatchTextContent('0 done · 0 skipped')
})
