import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import type { AutomationStep } from '../../generated/site-orval/models.ts'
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
import { stepId, DEFAULT_FOOTER, DEFAULT_STYLE, UUID } from '../../test/payloads.ts'

const WAIT: AutomationStep = { id: stepId(11), type: 'wait', seconds: 60 }
const TAG: AutomationStep = { id: stepId(12), type: 'apply_tag', tag: 'vip' }

// Renders the editor over the stored steps, recording the body of every save.
async function editing(steps: AutomationStep[]) {
  return renderEditor(draftAutomation(steps, { trigger: eventTrigger('message.clicked') }))
}

test('a wait and a tag step are edited in the side panel and saved', async () => {
  const { screen, saved } = await editing([WAIT, TAG])

  await nodeButton(screen, 'Wait').click()
  await screen.getByRole('textbox', { name: 'Wait (seconds)' }).fill('7200')
  await nodeButton(screen, 'Apply tag').click()
  await screen.getByRole('textbox', { name: 'Tag' }).fill('customer')
  await expectAccessible()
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
