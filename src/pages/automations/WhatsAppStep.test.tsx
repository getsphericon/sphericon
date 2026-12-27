import { expect, test } from 'vitest'

import type { AutomationStep, WhatsAppTemplate } from '../../generated/site-orval/models.ts'
import { getSiteConnectionsListMockHandler } from '../../generated/site-orval/site-connections/site-connections.msw.ts'
import {
  getSiteIntegrationsListMockHandler,
  getSiteIntegrationsListWhatsAppTemplatesMockHandler,
} from '../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { draftAutomation, nodeButton, renderEditor, save } from '../../test/automationEditor.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { emailIntegration, stepId, testId, workspace } from '../../test/payloads.ts'

const STEP: AutomationStep = {
  id: stepId(11),
  type: 'whatsapp',
  content: null,
  integrationId: null,
}

const SPRING_SALE: WhatsAppTemplate = {
  name: 'spring_sale',
  language: 'en_US',
  header: null,
  body: { text: 'Hi {{1}}, the sale is on.', variables: [{ placeholder: '1', parameterName: '' }] },
  footer: '',
  buttons: [],
}

const NUMBER = {
  ...emailIntegration(testId(3), 'Acme shop'),
  channel: 'whatsapp' as const,
  provider: 'meta' as const,
  isDefault: true,
  config: {
    kind: 'generic' as const,
    providerId: 'meta',
    connectionId: testId(5),
    channel: 'whatsapp' as const,
    values: { phoneNumberId: '1000000001', messagingAccountId: '2000000001' },
    address: '+15550100000',
    callbackSetup: 'registered' as const,
  },
}

async function editing() {
  return renderEditor(
    draftAutomation([STEP]),
    getSiteIntegrationsListMockHandler([NUMBER]),
    getSiteConnectionsListMockHandler([]),
    getSiteIntegrationsListWhatsAppTemplatesMockHandler({ items: [SPRING_SALE] }),
    getSiteWorkspacesListMockHandler([workspace({ postalAddress: null })]),
  )
}

test("a WhatsApp step takes a template of the default number's and saves its values", async () => {
  const { screen, bodies } = await editing()

  await nodeButton(screen, 'Send WhatsApp message').click()
  await expect
    .element(screen.getByRole('combobox', { name: 'Integration' }))
    .toHaveValue('Workspace default')
  await screen.getByRole('combobox', { name: 'Template' }).click()
  await screen.getByRole('option', { name: 'spring_sale (en_US)' }).click()
  await expect.element(screen.getByText('Hi {{1}}, the sale is on.')).toBeVisible()
  await screen
    .getByRole('group', { name: 'Value of 1' })
    .getByRole('button', { name: 'Insert a merge tag' })
    .click()
  await screen.getByRole('menuitem', { name: 'first_name', exact: true }).click()
  await expectAccessible()
  await save(screen)

  await expect
    .poll(() => bodies.map((body) => body.steps))
    .toEqual([
      {
        id: stepId(1),
        steps: [
          {
            id: stepId(11),
            type: 'whatsapp',
            integrationId: null,
            content: {
              templateName: 'spring_sale',
              templateLanguage: 'en_US',
              body: [{ placeholder: '1', parameterName: '', value: '{{ first_name }}' }],
              buttons: [],
            },
          },
        ],
      },
    ])
})

test('a WhatsApp step with no template chosen is saved with none', async () => {
  const { screen, bodies } = await editing()

  await nodeButton(screen, 'Send WhatsApp message').click()
  await screen.getByRole('combobox', { name: 'Integration' }).click()
  await screen.getByRole('option', { name: 'Acme shop' }).click()
  await save(screen)

  await expect
    .poll(() => bodies.map((body) => body.steps?.steps))
    .toEqual([[{ id: stepId(11), type: 'whatsapp', integrationId: testId(3), content: null }]])
})
