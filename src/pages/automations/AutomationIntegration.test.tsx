import { omit } from 'es-toolkit'
import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  handleSiteConnectionsCatalog,
  handleSiteConnectionsList,
  handleSiteIntegrationsCreate,
  handleSiteIntegrationsList,
  handleSiteSendingDomainsCreate,
  handleSiteSendingDomainsList,
  handleSiteSendingDomainsVerify,
  handleSiteSetupChecklistGet,
  handleSiteWorkspacesList,
} from '../../generated/site/msw.gen.ts'
import type {
  AutomationStep,
  ConnectionResource,
  EmailStep,
  SendingDomainResource,
  SiteSetupSender,
} from '../../generated/site/types.gen.ts'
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
  page,
  SMTP_SETUP_PROVIDER,
  stepId,
  testId,
  TIMESTAMPS,
  workspace,
} from '../../test/payloads.ts'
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

test('returns to the same unsaved Automation send step through DNS and business setup', async () => {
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
    orderSubscriptionState: 'inactive',
  }
  const sender = emailIntegration(testId(30), 'Newsletter', {
    config: {
      kind: 'connectedSmtp',
      connectionId: account.id,
      from: 'news@example.com',
      fromName: 'Newsletter',
    },
    inboundAdapters: [],
  })
  const pending: SendingDomainResource = {
    ...TIMESTAMPS,
    id: testId(40),
    domain: 'example.com',
    dkimSelector: 'dk1',
    dkimRecord: { type: 'TXT', host: 'dk1._domainkey.example.com', value: 'v=DKIM1; p=KEY' },
    dmarcRecord: { type: 'TXT', host: '_dmarc.example.com', value: 'v=DMARC1; p=none' },
    defaultReplyTo: null,
    verified: false,
    verifiedAt: null,
    verificationLostAt: null,
    lastCheckedAt: null,
    dmarcCheckedAt: null,
    dmarcFoundAt: null,
    discardedAt: null,
    envelopes: [],
  }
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
  let setupSenders: SiteSetupSender[] = []
  const senders = [...INTEGRATIONS]
  const domains: SendingDomainResource[] = []
  const { screen, saved } = await renderEditor(
    draftAutomation([FIRST, SECOND]),
    handleSiteWorkspacesList({
      body: [
        workspace({
          permissions: ['integrations:manage', 'sending_domains:manage'],
          postalAddress: null,
        }),
      ],
    }),
    handleSiteConnectionsCatalog({ body: [SMTP_SETUP_PROVIDER] }),
    handleSiteConnectionsList({ body: [account] }),
    handleSiteIntegrationsList(() => HttpResponse.json(senders)),
    handleSiteIntegrationsCreate(async ({ params, request }) => {
      expect(params.workspaceId).toBe('101')
      expect(await request.json()).toMatchObject({
        config: { kind: 'connectedSmtp', from: 'news@example.com', connectionId: account.id },
      })
      senders.push(sender)
      setupSenders = [senderPending]
      return HttpResponse.json(sender, { status: 201 })
    }),
    handleSiteSetupChecklistGet(() =>
      HttpResponse.json({
        dismissed: false,
        completedAt: null,
        senders: setupSenders,
      }),
    ),
    handleSiteSendingDomainsList(({ request }) => {
      expect(new URL(request.url).searchParams.get('domain')).toBe('example.com')
      return HttpResponse.json(page(domains))
    }),
    handleSiteSendingDomainsCreate(async ({ request }) => {
      expect(await request.json()).toMatchObject({ domain: 'example.com' })
      domains.push(pending)
      return HttpResponse.json(pending, { status: 201 })
    }),
    handleSiteSendingDomainsVerify(({ params }) => {
      expect(params).toMatchObject({ workspaceId: '101', id: pending.id })
      const verified = { ...pending, verified: true, verifiedAt: TIMESTAMPS.updatedAt }
      domains[0] = verified
      setupSenders = [
        {
          ...senderPending,
          status: 'missingBusinessDetails',
          routeReady: true,
          routeHold: null,
        },
      ]
      return HttpResponse.json(verified)
    }),
  )
  const picker = await integrationPickerOf(screen, 'Bye')
  const subject = screen.getByRole('textbox', { name: 'Subject', exact: true })
  await subject.fill('Unsaved second step')
  await screen.getByRole('button', { name: 'Set up sender' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Connect provider' })
  await dialog.getByRole('button', { name: 'SMTP' }).click()
  await dialog.getByRole('button', { name: account.name }).click()
  await dialog.getByRole('textbox', { name: 'From address' }).fill('news@example.com')
  await dialog.getByRole('button', { name: 'Advanced settings' }).click()
  await dialog.getByRole('textbox', { name: 'From name' }).fill('Newsletter')
  await dialog.getByRole('button', { name: 'Add sender' }).click()
  await dialog.getByRole('button', { name: 'Add sending domain' }).click()
  await expect.element(dialog.getByText('dk1._domainkey.example.com')).toBeVisible()
  await dialog.getByRole('button', { name: 'Finish' }).click()

  expect(saved()).toEqual([])
  await expect.element(subject).toHaveValue('Unsaved second step')
  await expect.element(picker).toHaveValue('Newsletter')
  await expect
    .element(screen.getByText(/Sender setup is waiting for verification of example.com/))
    .toBeVisible()
  await subject.fill('Edited while DNS is pending')
  await screen.getByRole('button', { name: 'Continue setup' }).click()
  const resumed = screen.getByRole('dialog', { name: 'Continue setup' })
  await expect.element(resumed.getByText('dk1._domainkey.example.com')).toBeVisible()
  await resumed.getByRole('button', { name: 'Verify now' }).click()
  await expect.element(resumed.getByText('Bounces and complaints are not configured')).toBeVisible()
  await expect.element(resumed.getByRole('heading', { name: 'Postal address' })).toBeVisible()
  await resumed.getByRole('button', { name: 'Finish' }).click()

  await screen.getByRole('button', { name: 'Continue setup' }).click()
  await expect.element(resumed.getByRole('heading', { name: 'Postal address' })).toBeVisible()
  await resumed.getByRole('button', { name: 'Finish' }).click()

  expect(saved()).toEqual([])
  await expect.element(subject).toHaveValue('Edited while DNS is pending')
  await expect.element(picker).toHaveValue('Newsletter')
  await save(screen)
  await expect
    .poll(saved)
    .toEqual([
      [
        FIRST_SENT,
        { ...SECOND_SENT, subject: 'Edited while DNS is pending', integrationId: sender.id },
      ],
    ])
})
