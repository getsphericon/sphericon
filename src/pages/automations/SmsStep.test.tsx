import { http } from 'msw'
import { expect, test } from 'vitest'

import type {
  AutomationStep,
  SiteUpdateAutomationInput,
} from '../../generated/site-orval/models.ts'
import { getSiteAutomationsUpdateUrl } from '../../generated/site-orval/site-automations/site-automations.ts'
import { getSiteIntegrationsListMockHandler } from '../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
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
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'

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
    config: {
      kind: 'generic',
      providerId: 'telegram',
      channel: 'telegram',
      values: { username: 'acme_bot' },
      address: 'acme_bot',
    },
  }),
  emailIntegration(testId(41), 'Acme Twilio', {
    channel: 'sms',
    provider: 'twilio',
    config: {
      kind: 'generic',
      providerId: 'twilio',
      connectionId: testId(5),
      channel: 'sms',
      values: { from: '+15017250604' },
      address: '+15017250604',
      callbackSetup: 'registered' as const,
    },
  }),
]

test('an SMS step round-trips: its Integration and text load, an edit saves them back', async () => {
  const { screen, bodies } = await renderEditor(
    draftAutomation([STEP], { trigger: eventTrigger('cart_abandoned'), name: 'Cart reminder' }),
    getSiteIntegrationsListMockHandler(INTEGRATIONS),
    getSiteWorkspacesListMockHandler([WORKSPACE]),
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

// A message the server refuses at one of the step's fields shows under that field of its panel.
test("a refusal of an SMS step's text shows under its field", async () => {
  const refusal = 'the text takes more segments than the provider sends'
  const { screen } = await renderEditor(
    draftAutomation([STEP], { trigger: eventTrigger('cart_abandoned'), name: 'Cart reminder' }),
    getSiteIntegrationsListMockHandler(INTEGRATIONS),
    getSiteWorkspacesListMockHandler([WORKSPACE]),
  )
  worker.use(
    http.put<{ workspaceId: string; automationId: string }, SiteUpdateAutomationInput>(
      getSiteAutomationsUpdateUrl(':workspaceId', ':automationId'),
      () =>
        siteRefusal(400, {
          fields: { 'steps.steps[0].text': refusal },
          form: 'The request is not valid.',
        }),
    ),
  )

  await nodeButton(screen, 'Send SMS').click()
  await save(screen)

  await expect
    .element(screen.getByRole('textbox', { name: 'Message' }))
    .toHaveAccessibleDescription(refusal)
})
