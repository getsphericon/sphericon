import { focusManager } from '@tanstack/react-query'
import { omit } from 'es-toolkit'
import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type {
  AutomationStep,
  ConnectionResource,
  EmailStep,
  SiteIntegrationResource,
  SiteSetupSender,
} from '../../generated/site-orval/models.ts'
import { getSiteConnectionsListMockHandler } from '../../generated/site-orval/site-connections/site-connections.msw.ts'
import { getSiteIntegrationsListMockHandler } from '../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteIntegrationsListUrl } from '../../generated/site-orval/site-integrations/site-integrations.ts'
import { getSiteSendingDomainsListMockHandler } from '../../generated/site-orval/site-sending-domains/site-sending-domains.msw.ts'
import { getSiteSetupChecklistGetUrl } from '../../generated/site-orval/site-setup-checklist/site-setup-checklist.ts'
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
  DEFAULT_STYLE,
  emailIntegration,
  genericEmailConfig,
  page,
  noProviderLimit,
  standing,
  stepId,
  testId,
  workspace,
} from '../../test/payloads.ts'
import type { Screen } from '../../test/renderWithProviders.tsx'
import { linkTarget } from '../../test/routeMount.ts'

function emailStep(n: number, subject: string): EmailStep {
  return {
    id: stepId(n),
    type: 'email',
    subject,
    previewText: '',
    style: DEFAULT_STYLE,
    body: `<p>${subject}</p>`,
    integrationId: null,
    doc: null,
  }
}
const FIRST = emailStep(11, 'Hi')
const SECOND = emailStep(12, 'Bye')

// The steps as a Save sends them: the document, never the body read beside it (ADR 0040).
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
    draftAutomation(steps, { trigger: eventTrigger('message.clicked') }),
    getSiteIntegrationsListMockHandler(INTEGRATIONS),
  )
}

// Opens the email step of the subject and returns its Integration picker.
async function integrationPickerOf(screen: Screen, subject: string) {
  await nodeButton(screen, 'Send email', subject).click()
  return screen.getByRole('combobox', { name: 'Sender' })
}

test('each email step picks its own Integration among the email ones, and saves it with the step', async () => {
  const { screen, saved } = await editing([FIRST, SECOND])

  const picker = await integrationPickerOf(screen, 'Hi')
  await expect.element(picker).toHaveValue('Workspace default')
  await expect
    .element(screen.getByRole('button', { name: 'Set up sender' }))
    .not.toBeInTheDocument()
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

test('sets a sender up in another tab, keeps the unsaved step, and lists the new sender on return', async () => {
  const account: ConnectionResource = {
    id: testId(18),
    name: 'Marketing relay',
    providerId: 'smtp',
    settingsVersion: 1,
    paused: false,
    managed: false,
    canChangeAuthorization: true,
    canSetPause: true,
    canDelete: true,
    canCheck: true,
    senderChannels: [],
    senderBlockedBy: null,
    troubles: [],
    revision: 1,

    ...noProviderLimit(),
    wonDealsCountedSince: null,
    subscribersVouchedSince: null,
    standing: standing(),
    status: 'working',
  }
  const sender = emailIntegration(testId(30), 'Newsletter', {
    isDefault: true,
    config: genericEmailConfig(account.id, 'news@example.com', 'Newsletter'),
    warnings: [],
    inboundAdapters: [],
  })
  const senderPending: SiteSetupSender = {
    id: sender.id,
    name: sender.name,
    channel: 'email',
    status: 'pendingDns',
    routeReady: false,
    routeHold: 'unverified_domain',
    needsPostalAddress: true,
    needsConsent: false,
    transactionalReady: false,
  }
  let senders: SiteIntegrationResource[] = []
  let setupSenders: SiteSetupSender[] = []
  const { screen, saved } = await renderEditor(
    draftAutomation([FIRST, SECOND]),
    getSiteWorkspacesListMockHandler([
      workspace({ permissions: ['integrations:manage', 'sending_domains:manage'] }),
    ]),
    http.get<{ workspaceId: string }>(getSiteIntegrationsListUrl(':workspaceId'), () =>
      HttpResponse.json(senders),
    ),
    getSiteConnectionsListMockHandler([]),
    http.get<{ workspaceId: string }>(getSiteSetupChecklistGetUrl(':workspaceId'), () =>
      HttpResponse.json({ dismissed: false, completedAt: null, senders: setupSenders }),
    ),
    getSiteSendingDomainsListMockHandler(page([])),
  )
  const picker = await integrationPickerOf(screen, 'Bye')
  const subject = screen.getByRole('textbox', { name: 'Subject', exact: true })
  await subject.fill('Unsaved second step')

  const setUp = screen.getByRole('link', { name: /^Set up sender/ })
  await expect
    .poll(() => linkTarget(setUp.element()))
    .toMatchObject({
      path: '/workspaces/101/settings/sending-providers/new/email',
      search: {},
    })
  await expect.element(setUp).toHaveAttribute('target', '_blank')
  await expect.element(setUp).toHaveAccessibleName('Set up sender (opens in a new tab)')
  await expectAccessible()

  // In the other tab the account's first sender is saved and becomes the Channel's default; back
  // here, the moment the window is focused again, the list reads it: however recently it was read.
  senders = [sender]
  setupSenders = [senderPending]
  focusManager.setFocused(false)
  focusManager.setFocused(true)
  const resume = screen.getByRole('link', { name: /^Continue setup/ })
  await expect
    .poll(() => linkTarget(resume.element()))
    .toMatchObject({
      path: `/workspaces/101/settings/sending-providers/smtp/accounts/${account.id}`,
    })
  await expect.element(resume).toHaveAttribute('target', '_blank')
  await expect.element(resume).toHaveAccessibleName('Continue setup (opens in a new tab)')
  await expect
    .element(screen.getByText(/Sender setup is waiting for verification of example.com/))
    .toBeVisible()
  await expect.element(subject).toHaveValue('Unsaved second step')
  await picker.click()
  await expect.element(screen.getByRole('option', { name: 'Newsletter' })).toBeVisible()
  await screen.getByRole('option', { name: 'Workspace default' }).click()
  await save(screen)
  await expect
    .poll(saved)
    .toEqual([[FIRST_SENT, { ...SECOND_SENT, subject: 'Unsaved second step' }]])
})
