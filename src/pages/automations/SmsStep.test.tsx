import { expect, test } from 'vitest'

import {
  handleSiteIntegrationsList,
  handleSiteWorkspacesList,
} from '../../generated/site/msw.gen.ts'
import type { AutomationStep } from '../../generated/site/types.gen.ts'
import {
  draftAutomation,
  eventTrigger,
  nodeButton,
  renderEditor,
  save,
} from '../../test/automationEditor.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  emailIntegration,
  stepId,
  testId,
  workspace as workspacePayload,
} from '../../test/payloads.ts'

const STEP: AutomationStep = {
  id: stepId(11),
  type: 'sms',
  text: 'Hi {{ first_name }}',
  linkTracking: true,
  integrationId: testId(41),
}

// The editor's counter reads the Workspace's short-link length.
const WORKSPACE = workspacePayload({
  name: 'Test',
  postalAddress: null,
  mcpUrl: 'https://mcp.sphericon.test/',
})

const INTEGRATIONS = [
  emailIntegration(testId(1), 'Primary SMTP', { isDefault: true }),
  emailIntegration(testId(31), 'Acme bot', {
    channel: 'telegram',
    provider: 'telegram',
    config: { kind: 'telegram', token: '', botId: 7001, username: 'acme_bot' },
  }),
  emailIntegration(testId(41), 'Acme Twilio', {
    channel: 'sms',
    provider: 'twilio',
    config: {
      kind: 'twilio',
      credential: 'authToken',
      accountSid: 'AC00000000000000000000000000000001',
      apiKeySid: '',
      secret: '',
      from: '+15017250604',
      fromKind: 'number',
      callbacksSet: true,
    },
  }),
]

test('an SMS step round-trips: its Integration and text load, an edit saves them back', async () => {
  const { screen, bodies } = await renderEditor(
    draftAutomation([STEP], { trigger: eventTrigger('cart_abandoned'), name: 'Cart reminder' }),
    handleSiteIntegrationsList({ body: INTEGRATIONS }),
    handleSiteWorkspacesList({ body: [WORKSPACE] }),
  )

  await nodeButton(screen, 'Send SMS').click()
  const picker = screen.getByRole('combobox', { name: 'Integration' })
  await expect.element(picker).toHaveValue('Acme Twilio')
  await expectAccessible()
  await picker.click()
  await expect.element(screen.getByRole('option', { name: 'Acme bot' })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('option', { name: 'Primary SMTP' })).not.toBeInTheDocument()
  await screen.getByRole('option', { name: 'Workspace default' }).click()
  const text = screen.getByRole('textbox', { name: 'Message' })
  await expect.element(text).toHaveValue('Hi {{ first_name }}')
  await text.fill('Your cart is waiting: ')
  await screen.getByText('Insert a merge tag').click()
  await screen.getByRole('menuitem', { name: 'unsubscribe_url' }).click()
  await screen.getByRole('switch', { name: /^Track links/ }).click()
  await save(screen)

  await expect
    .poll(() => bodies.map((body) => body.steps))
    .toEqual([
      {
        id: stepId(1),
        steps: [
          {
            id: stepId(11),
            type: 'sms',
            text: 'Your cart is waiting: {{ unsubscribe_url }}',
            linkTracking: false,
            integrationId: null,
          },
        ],
      },
    ])
})
