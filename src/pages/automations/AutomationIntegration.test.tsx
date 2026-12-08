import { omit } from 'es-toolkit'
import { expect, test } from 'vitest'

import { handleSiteIntegrationsList } from '../../generated/site/msw.gen.ts'
import type { AutomationStep, EmailStep } from '../../generated/site/types.gen.ts'
import {
  draftAutomation,
  eventTrigger,
  nodeButton,
  renderEditor,
  save,
} from '../../test/automationEditor.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { emailIntegration, stepId, testId, DEFAULT_STYLE } from '../../test/payloads.ts'
import type { Screen } from '../../test/renderWithProviders.tsx'

const FIRST: EmailStep = {
  id: stepId(11),
  type: 'email',
  subject: 'Hi',
  previewText: '',
  style: DEFAULT_STYLE,
  body: '<p>Hi</p>',
  integrationId: null,
  doc: null,
}
const SECOND: EmailStep = {
  id: stepId(12),
  type: 'email',
  subject: 'Bye',
  previewText: '',
  style: DEFAULT_STYLE,
  body: '<p>Bye</p>',
  integrationId: null,
  doc: null,
}

// The steps as a Save sends them: the document, never the body read beside it (ADR 0216).
const FIRST_SENT = omit(FIRST, ['body'])
const SECOND_SENT = omit(SECOND, ['body'])

const INTEGRATIONS = [
  emailIntegration(testId(1), 'Primary SMTP', { isDefault: true }),
  emailIntegration(testId(21), 'Mailgun relay'),
  emailIntegration(testId(22), 'Text relay', { channel: 'sms' }),
]

// Renders the editor over the stored steps, recording the body of every save; the canvas keeps
// what it saved, so the server answers with the Automation as loaded.
async function editing(steps: AutomationStep[]) {
  return renderEditor(
    draftAutomation(steps, { trigger: eventTrigger('email.clicked') }),
    handleSiteIntegrationsList({ body: INTEGRATIONS }),
  )
}

// Opens the email step of the subject and returns its Integration picker.
async function integrationPickerOf(screen: Screen, subject: string) {
  await nodeButton(screen, 'Send email', subject).click()
  return screen.getByRole('combobox', { name: 'Integration' })
}

test('each email step picks its own Integration among the email ones, and saves it with the step', async () => {
  const { screen, saved } = await editing([FIRST, SECOND])

  const picker = await integrationPickerOf(screen, 'Hi')
  await expect.element(picker).toHaveValue('Workspace default')
  await expectAccessible()
  await picker.click()
  await expect.element(screen.getByRole('option', { name: 'Text relay' })).not.toBeInTheDocument()
  await screen.getByRole('option', { name: 'Mailgun relay' }).click()
  await save(screen)

  await expect.poll(saved).toEqual([[{ ...FIRST_SENT, integrationId: testId(21) }, SECOND_SENT]])
})

test('a step loaded with its Integration shows it, and saving sends it back on that step only', async () => {
  const { screen, saved } = await editing([{ ...FIRST, integrationId: testId(21) }, SECOND])

  await expect.element(await integrationPickerOf(screen, 'Hi')).toHaveValue('Mailgun relay')
  await expect.element(await integrationPickerOf(screen, 'Bye')).toHaveValue('Workspace default')
  await save(screen)

  await expect.poll(saved).toEqual([[{ ...FIRST_SENT, integrationId: testId(21) }, SECOND_SENT]])
})

test('choosing the default again saves the step without an Integration', async () => {
  const { screen, saved } = await editing([{ ...FIRST, integrationId: testId(21) }])

  const picker = await integrationPickerOf(screen, 'Hi')
  await picker.click()
  await screen.getByRole('option', { name: 'Workspace default' }).click()
  await save(screen)

  await expect.poll(saved).toEqual([[FIRST_SENT]])
})
