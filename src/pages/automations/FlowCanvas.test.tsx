import { expect, test } from 'vitest'

import { handleSiteAutomationReportsGet } from '../../generated/site/msw.gen.ts'
import type { AutomationReport, AutomationStep } from '../../generated/site/types.gen.ts'
import {
  draftAutomation,
  eventTrigger,
  nodeButton,
  renderEditor,
  save,
} from '../../test/automationEditor.tsx'
import type { EditorScreen } from '../../test/automationEditor.tsx'
import { NO_AUTOMATION_REPORT, stepId } from '../../test/payloads.ts'

const UUID = /^[\da-f]{8}-[\da-f]{4}-4[\da-f]{3}-[89ab][\da-f]{3}-[\da-f]{12}$/

const WAIT: AutomationStep = { id: stepId(11), type: 'wait', seconds: 60 }
const TAG: AutomationStep = { id: stepId(12), type: 'apply_tag', tag: 'vip' }

// Renders the editor over the stored steps and the Automation's report, recording the body of
// every save.
async function editing(steps: AutomationStep[], report: AutomationReport = NO_AUTOMATION_REPORT) {
  return renderEditor(
    draftAutomation(steps, { trigger: eventTrigger('email.clicked') }),
    handleSiteAutomationReportsGet({ body: report }),
  )
}

// The top edge of an element on the page.
function topOf(locator: ReturnType<EditorScreen['getByRole']>) {
  return locator.element().getBoundingClientRect().top
}

test('the canvas lays a linear flow out top to bottom, an insertion point under each node', async () => {
  const { screen } = await editing([WAIT, TAG])
  await expect.element(nodeButton(screen, 'Apply tag')).toBeVisible()

  const tops = [
    topOf(nodeButton(screen, 'Trigger')),
    topOf(screen.getByRole('button', { name: 'Add a step here' }).nth(0)),
    topOf(nodeButton(screen, 'Wait')),
    topOf(screen.getByRole('button', { name: 'Add a step here' }).nth(1)),
    topOf(nodeButton(screen, 'Apply tag')),
    topOf(screen.getByRole('button', { name: 'Add a step here' }).nth(2)),
  ]

  expect(tops.toSorted((a, b) => a - b)).toEqual(tops)
  expect(new Set(tops).size).toBe(tops.length)
})

test('inserting a Step on an edge puts it there, with an id of its own, edited in its panel', async () => {
  const { screen, saved } = await editing([WAIT, TAG])

  await screen.getByRole('button', { name: 'Add a step here' }).nth(1).click()
  await screen.getByRole('menuitem', { name: 'Remove tag' }).click()
  await screen.getByRole('textbox', { name: 'Tag' }).fill('lead')
  await save(screen)

  await expect
    .poll(saved)
    .toEqual([[WAIT, { id: expect.stringMatching(UUID), type: 'remove_tag', tag: 'lead' }, TAG]])
})

test('removing a single Step needs no confirmation, and leaves the open panel open', async () => {
  const { screen, saved } = await editing([WAIT, TAG])
  await nodeButton(screen, 'Apply tag').click()

  await screen.getByRole('button', { name: 'Remove step' }).first().click()

  await expect.element(nodeButton(screen, 'Wait')).not.toBeInTheDocument()
  await expect.element(screen.getByRole('textbox', { name: 'Tag' })).toHaveValue('vip')
  await save(screen)
  await expect.poll(saved).toEqual([[TAG]])
})

test('a copied Step follows its original with an id of its own', async () => {
  const { screen, saved } = await editing([WAIT, TAG])

  await nodeButton(screen, 'Apply tag').click()
  await screen.getByRole('button', { name: 'Duplicate step' }).click()
  await save(screen)

  await expect
    .poll(saved)
    .toEqual([[WAIT, TAG, { id: expect.stringMatching(UUID), type: 'apply_tag', tag: 'vip' }]])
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

test("a Step's field is checked when it loses focus, and the Save stops on it", async () => {
  const { screen, saved } = await editing([TAG])

  await nodeButton(screen, 'Apply tag').click()
  const tag = screen.getByRole('textbox', { name: 'Tag' })
  await tag.fill('')
  await screen.getByRole('textbox', { name: 'Name' }).click()
  await expect.element(screen.getByText('This field is required')).toBeVisible()
  await save(screen)

  await expect.element(tag).toHaveFocus()
  expect(saved()).toEqual([])
})

test('an HTTP step and an email step inserted on the canvas are edited in their panels and saved', async () => {
  const { screen, saved } = await editing([])

  await screen.getByRole('button', { name: 'Add a step here' }).click()
  await screen.getByRole('menuitem', { name: 'Call a URL' }).click()
  await screen
    .getByRole('region', { name: 'Call a URL' })
    .getByRole('textbox', { name: 'Name' })
    .fill('coupon')
  await screen.getByRole('textbox', { name: 'URL' }).fill('https://hooks.example.com/x')
  await screen.getByRole('button', { name: 'Add a step here' }).last().click()
  await screen.getByRole('menuitem', { name: 'Send email' }).click()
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
      },
      { id: expect.stringMatching(UUID), type: 'email', subject: 'Welcome', body: '' },
    ],
  ])
})

test("a send Step's node shows what it sent and skipped by its id, none of them zero", async () => {
  const email: AutomationStep = { id: stepId(14), type: 'email', subject: 'Welcome', body: '' }
  const sms: AutomationStep = { id: stepId(15), type: 'sms', text: 'Hi', linkTracking: true }
  // The figures follow a Step by its id, whatever its place: the SMS sent from an earlier version
  // where it stood first, and a Step since removed sent too.
  const { screen } = await editing([email, WAIT, sms], {
    ...NO_AUTOMATION_REPORT,
    steps: [
      {
        stepId: sms.id,
        sent: 1204,
        skipped: 12,
        skippedByReason: [],
        waitingByCause: [],
        singleZone: 0,
      },
      {
        stepId: stepId(99),
        sent: 7,
        skipped: 3,
        skippedByReason: [],
        waitingByCause: [],
        singleZone: 0,
      },
    ],
  })

  await expect.element(nodeButton(screen, 'Send SMS')).toMatchTextContent('1,204 sent · 12 skipped')
  await expect.element(nodeButton(screen, 'Send email')).toMatchTextContent('0 sent · 0 skipped')
  await expect.element(nodeButton(screen, 'Wait')).not.toMatchTextContent('sent')
})
