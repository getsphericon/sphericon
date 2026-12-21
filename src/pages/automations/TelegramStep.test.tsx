import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import type { AutomationStep, AutomationStepInput } from '../../generated/site-orval/models.ts'
import { getSiteIntegrationsListMockHandler } from '../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteTelegramPreviewRenderMockHandler } from '../../generated/site-orval/site-telegram-preview/site-telegram-preview.msw.ts'
import {
  draftAutomation,
  eventTrigger,
  nodeButton,
  renderEditor,
  save,
} from '../../test/automationEditor.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { emailIntegration, stepId, testId } from '../../test/payloads.ts'
import { pickPicture, servePictureUploads, UPLOADED_PICTURE } from '../../test/pictureUpload.ts'
import { worker } from '../../test/worker.ts'

const STEP: AutomationStep = {
  id: stepId(11),
  type: 'telegram',
  text: 'Hi <b>there</b>',
  buttons: [],
  linkPreview: true,
  integrationId: testId(31),
  unsubscribeButton: '',
  imageUrl: '',
}

// STEP as a save sends it: as it was read.
const SENT: AutomationStepInput = {
  id: stepId(11),
  type: 'telegram',
  text: 'Hi <b>there</b>',
  buttons: [],
  linkPreview: true,
  integrationId: testId(31),
  unsubscribeButton: '',
  imageUrl: '',
}

const INTEGRATIONS = [
  emailIntegration(testId(1), 'Primary SMTP', { isDefault: true }),
  emailIntegration(testId(31), 'Acme bot', {
    channel: 'telegram',
    provider: 'telegram',
    config: {
      kind: 'generic',
      providerId: 'telegram',
      channel: 'telegram',
      values: { username: 'acme_bot' },
      address: 'acme_bot',
    },
  }),
]

// Renders the editor over the stored steps with the Workspace's bot among its Integrations.
async function editing(steps: AutomationStep[]) {
  return renderEditor(
    draftAutomation(steps, { trigger: eventTrigger('telegram.bound') }),
    getSiteIntegrationsListMockHandler(INTEGRATIONS),
  )
}

test('a Telegram step round-trips: its bot and text load, an edit saves them back', async () => {
  const { screen, saved } = await editing([STEP])

  await nodeButton(screen, 'Send Telegram message').click()
  const picker = screen.getByRole('combobox', { name: 'Integration' })
  await expect.element(picker).toHaveValue('Acme bot')
  await picker.click()
  await expect.element(screen.getByRole('option', { name: 'Primary SMTP' })).not.toBeInTheDocument()
  await screen.getByRole('option', { name: 'Acme bot' }).click()
  const text = screen.getByRole('textbox', { name: 'Message' })
  await expect.element(text).toHaveTextContent('Hi there')
  await expect.element(screen.getByText('15 / 4,096')).toBeVisible()
  await expectAccessible()
  await text.fill('Welcome')
  await expect.element(screen.getByText('7 / 4,096')).toBeVisible()
  await save(screen)

  await expect.poll(saved).toEqual([[{ ...SENT, text: 'Welcome' }]])
})

test('a Telegram text over the limit is counted against it', async () => {
  const { screen } = await editing([
    {
      id: stepId(11),
      type: 'telegram',
      text: 'x'.repeat(4100),
      buttons: [],
      linkPreview: true,
      integrationId: null,
      unsubscribeButton: '',
      imageUrl: '',
    },
  ])

  await nodeButton(screen, 'Send Telegram message').click()
  await expect.element(screen.getByText('4,100 / 4,096')).toBeVisible()
})

test('an image, buttons and the preview switch round-trip', async () => {
  servePictureUploads()
  worker.use(getSiteTelegramPreviewRenderMockHandler({ text: 'Hello Alex' }))
  const { screen, saved } = await editing([{ ...STEP, text: 'Hello {{ first_name }}' }])

  await nodeButton(screen, 'Send Telegram message').click()
  const previewSwitch = screen.getByRole('switch', { name: 'Show a preview of links in the text' })
  await previewSwitch.click()
  await expect.element(previewSwitch).not.toBeChecked()
  await pickPicture(screen, 'Add an image')
  await expect.element(screen.getByRole('button', { name: 'Replace image' })).toBeVisible()
  await screen.getByRole('button', { name: 'Add a button' }).click()
  await screen.getByRole('textbox', { name: 'Button 1 label' }).fill('Open')
  await screen.getByRole('textbox', { name: 'Button 1 URL' }).fill('https://example.com/a')
  await screen.getByRole('button', { name: 'Preview' }).click()
  await expect
    .element(screen.getByRole('figure', { name: 'Preview for a sample contact' }))
    .toHaveTextContent('Hello AlexOpen')
  await userEvent.keyboard('{Escape}')
  await save(screen)

  await expect.poll(saved).toEqual([
    [
      {
        ...SENT,
        text: 'Hello {{ first_name }}',
        imageUrl: UPLOADED_PICTURE,
        buttons: [{ label: 'Open', url: 'https://example.com/a' }],
        linkPreview: false,
      },
    ],
  ])

  // Back from the server, the saved content loads into the editor again.
  await screen.getByRole('button', { name: 'Close panel' }).click()
  await nodeButton(screen, 'Send Telegram message').click()
  await expect.element(screen.getByRole('textbox', { name: 'Button 1 label' })).toHaveValue('Open')
})

test('the unsubscribe button of a Telegram step is switched on with a label and saved', async () => {
  const { screen, saved } = await editing([STEP])

  await nodeButton(screen, 'Send Telegram message').click()
  await screen.getByRole('switch', { name: /^Unsubscribe button/ }).click()
  const label = screen.getByRole('textbox', { name: 'Unsubscribe button label' })
  await expect.element(label).toHaveValue('Unsubscribe')
  await label.fill('Stop messages')
  await save(screen)

  await expect.poll(saved).toEqual([[{ ...SENT, unsubscribeButton: 'Stop messages' }]])
})

test('a Telegram step with an unsubscribe button loads its label, and switching it off drops it', async () => {
  const { screen, saved } = await editing([{ ...STEP, unsubscribeButton: 'Stop' }])

  await nodeButton(screen, 'Send Telegram message').click()
  await expect
    .element(screen.getByRole('textbox', { name: 'Unsubscribe button label' }))
    .toHaveValue('Stop')
  await screen.getByRole('switch', { name: /^Unsubscribe button/ }).click()
  await save(screen)

  await expect.poll(saved).toEqual([[SENT]])
})

// The text editor reads its text once: opening another Telegram step straight from this one shows
// that step's text, and an edit there is that step's alone.
test('switching from one Telegram step to another shows and edits the other text', async () => {
  const second: AutomationStep = { ...STEP, id: stepId(12), text: 'Second' }
  const { screen, saved } = await editing([{ ...STEP, text: 'First' }, second])

  await nodeButton(screen, 'Send Telegram message', 'First').click()
  await expect.element(screen.getByRole('textbox', { name: 'Message' })).toHaveTextContent('First')
  await nodeButton(screen, 'Send Telegram message', 'Second').click()
  const text = screen.getByRole('textbox', { name: 'Message' })
  await expect.element(text).toHaveTextContent('Second')
  await text.fill('Edited')
  await save(screen)

  await expect.poll(saved).toEqual([
    [
      { ...SENT, text: 'First' },
      { ...SENT, id: stepId(12), text: 'Edited' },
    ],
  ])
})
