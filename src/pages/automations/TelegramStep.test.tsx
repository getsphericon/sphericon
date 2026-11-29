import { expect, test } from 'vitest'

import { handleSiteIntegrationsList } from '../../generated/site/msw.gen.ts'
import type { AutomationStep, AutomationStepInput } from '../../generated/site/types.gen.ts'
import {
  draftAutomation,
  eventTrigger,
  openNode,
  renderEditor,
  save,
} from '../../test/automationEditor.tsx'
import { emailIntegration, stepId, testId } from '../../test/payloads.ts'

const STEP: AutomationStep = {
  id: stepId(11),
  type: 'telegram',
  text: 'Hi <b>there</b>',
  buttons: [],
  linkPreview: true,
  integrationId: testId(31),
}

// STEP as a save sends it: its defaults left out.
const SENT: AutomationStepInput = {
  id: stepId(11),
  type: 'telegram',
  text: 'Hi <b>there</b>',
  integrationId: testId(31),
}

const INTEGRATIONS = [
  emailIntegration(testId(1), 'Primary SMTP', { isDefault: true }),
  emailIntegration(testId(31), 'Acme bot', {
    channel: 'telegram',
    provider: 'telegram',
    config: { kind: 'telegram', botId: 7001, username: 'acme_bot' },
  }),
]

// Renders the editor over the stored steps with the Workspace's bot among its Integrations.
async function editing(steps: AutomationStep[]) {
  return renderEditor(
    draftAutomation(steps, { trigger: eventTrigger('telegram.bound') }),
    handleSiteIntegrationsList({ body: INTEGRATIONS }),
  )
}

test('a Telegram step round-trips: its bot and text load, an edit saves them back', async () => {
  const { screen, saved } = await editing([STEP])

  await openNode(screen, 'Send Telegram message')
  const picker = screen.getByRole('combobox', { name: 'Integration' })
  await expect.element(picker).toHaveValue('Acme bot')
  await picker.click()
  await expect.element(screen.getByRole('option', { name: 'Primary SMTP' })).not.toBeInTheDocument()
  await screen.getByRole('option', { name: 'Acme bot' }).click()
  const text = screen.getByRole('textbox', { name: 'Message' })
  await expect.element(text).toHaveValue('Hi <b>there</b>')
  await expect.element(screen.getByText('15 / 4,096')).toBeVisible()
  await text.fill('Welcome')
  await expect.element(screen.getByText('7 / 4,096')).toBeVisible()
  await save(screen)

  await expect.poll(saved).toEqual([[{ ...SENT, text: 'Welcome' }]])
})

test('a Telegram text over the limit is flagged by the counter', async () => {
  const { screen } = await editing([
    {
      id: stepId(11),
      type: 'telegram',
      text: 'x'.repeat(4100),
      buttons: [],
      linkPreview: true,
    },
  ])

  await openNode(screen, 'Send Telegram message')
  await expect.element(screen.getByText('4,100 / 4,096')).toBeVisible()
  await expect.element(screen.getByText(/it cannot go out until it is shorter/)).toBeVisible()
})

test('adding an image switches the counter to the caption limit, and buttons and the preview switch round-trip', async () => {
  const { screen, saved } = await editing([{ ...STEP, text: 'Hello {{ first_name }}' }])

  await openNode(screen, 'Send Telegram message')
  await expect.element(screen.getByText('22 / 4,096')).toBeVisible()

  await screen.getByRole('textbox', { name: 'Image URL' }).fill('https://cdn.example.com/a.png')
  await expect.element(screen.getByText('22 / 1,024')).toBeVisible()
  const previewSwitch = screen.getByRole('switch', { name: 'Show a preview of links in the text' })
  await previewSwitch.click()
  await expect.element(previewSwitch).not.toBeChecked()
  await screen.getByRole('button', { name: 'Add a button' }).click()
  await screen.getByRole('textbox', { name: 'Button 1 label' }).fill('Open')
  await screen.getByRole('textbox', { name: 'Button 1 URL' }).fill('https://example.com/a')
  await expect.element(screen.getByTestId('telegram-preview')).toHaveTextContent('Hello AlexOpen')
  await save(screen)

  await expect.poll(saved).toEqual([
    [
      {
        ...SENT,
        text: 'Hello {{ first_name }}',
        imageUrl: 'https://cdn.example.com/a.png',
        buttons: [{ label: 'Open', url: 'https://example.com/a' }],
        linkPreview: false,
      },
    ],
  ])

  // Back from the server, the saved content loads into the editor again.
  await screen.getByRole('button', { name: 'Close panel' }).click()
  await openNode(screen, 'Send Telegram message')
  await expect.element(screen.getByRole('textbox', { name: 'Button 1 label' })).toHaveValue('Open')
})

test('the unsubscribe button of a Telegram step is switched on with a label and saved', async () => {
  const { screen, saved } = await editing([STEP])

  await openNode(screen, 'Send Telegram message')
  await screen.getByText('Unsubscribe button', { exact: true }).click({ force: true })
  const label = screen.getByRole('textbox', { name: 'Button label' })
  await expect.element(label).toHaveValue('Unsubscribe')
  await label.fill('Stop messages')
  await save(screen)

  await expect.poll(saved).toEqual([[{ ...SENT, unsubscribeButton: 'Stop messages' }]])
})

test('a Telegram step with an unsubscribe button loads its label, and switching it off drops it', async () => {
  const { screen, saved } = await editing([{ ...STEP, unsubscribeButton: 'Stop' }])

  await openNode(screen, 'Send Telegram message')
  await expect.element(screen.getByRole('textbox', { name: 'Button label' })).toHaveValue('Stop')
  await screen.getByText('Unsubscribe button', { exact: true }).click({ force: true })
  await save(screen)

  await expect.poll(saved).toEqual([[SENT]])
})
