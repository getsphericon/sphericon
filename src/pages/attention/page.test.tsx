import { beforeEach, expect, test } from 'vitest'

import { handleSiteAttentionGet } from '../../generated/site/msw.gen.ts'
import { BroadcastChannel } from '../../generated/site/types.gen.ts'
import type {
  AttentionKind,
  SiteAttentionItem,
  SiteAttentionSubject,
} from '../../generated/site/types.gen.ts'
import { Route as attentionRoute } from '../../routes/workspaces/$workspaceId/attention.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { testId } from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { linkTarget, routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { broadcastRoutes } from '../../utils/broadcastRoutes.ts'
import { AttentionPage } from './page.tsx'

const mount = routeMount(attentionRoute, { workspaceId: '101' })

type SubjectType = SiteAttentionSubject['type']

// subjectOf is an item's object of the type; a Broadcast and an Integration are email ones.
const subjectOf = (type: SubjectType, id: string, name: string): SiteAttentionSubject =>
  type === 'broadcast' || type === 'integration'
    ? { type, id, name, channel: 'email' }
    : { type, id, name }

// about is an item's object, for an item that stands for one failure.
const about = (type: SubjectType, id: string, name: string) => ({
  subject: subjectOf(type, id, name),
  count: 1,
})

// SUBJECT_TYPE is the type of the object an item of each kind is about, null for one about the
// Workspace as a whole.
const SUBJECT_TYPE = {
  sendingDomainVerificationLost: 'sendingDomain',
  sendingDomainEnvelopeBroken: 'sendingDomainEnvelope',
  integrationProviderStopped: 'integration',
  integrationProviderRefused: 'integration',
  broadcastHeld: 'broadcast',
  automationCannotSend: 'automation',
  deliverabilityWarning: null,
  sendCapSpent: null,
  providerLimitSpent: 'integration',
  scheduledBroadcastOverSendCap: 'broadcast',
  integrationProviderProbation: 'integration',
  integrationProviderSandbox: 'integration',
  integrationNoPreset: 'integration',
  enrollmentsFailed: 'automation',
  broadcastFailed: 'broadcast',
  webhookDisabled: 'webhookEndpoint',
  sendingDomainNotBulkReady: 'sendingDomain',
  postalAddressMissing: null,
} as const satisfies Record<AttentionKind, SubjectType | null>

// item is an item of the read with no figures, about the given object.
const item = (
  { kind, severity }: Pick<SiteAttentionItem, 'kind' | 'severity'>,
  id: string,
  name: string,
) => {
  const type = SUBJECT_TYPE[kind]
  return {
    kind,
    severity,
    since: null,
    holdReason: null,
    abuse: null,
    estimatedCompletionAt: null,
    subject: type === null ? null : subjectOf(type, id, name),
    count: 1,
  }
}

beforeEach(() => {
  worker.use(handleSiteAttentionGet({ body: { items: [] } }))
})

test('nothing open says that nothing needs attention', async () => {
  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  await expect
    .element(screen.getByRole('heading', { level: 1, name: 'Needs attention' }))
    .toBeVisible()
  await expect.element(screen.getByText('Nothing needs attention')).toBeVisible()
  await expectAccessible()
})

test('a failed read says so, not that nothing needs attention', async () => {
  worker.use(handleSiteAttentionGet(() => problem(500)))

  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  await expect.element(screen.getByText('Failed to load what needs attention')).toBeVisible()
  await expect.element(screen.getByText('Nothing needs attention')).not.toBeInTheDocument()
})

test("the rows keep the read's order, a grouped row where its first item stood", async () => {
  worker.use(
    handleSiteAttentionGet({
      body: {
        items: [
          item(
            { kind: 'sendingDomainNotBulkReady', severity: 'degraded' },
            testId(1),
            'mail.acme.com',
          ),
          item({ kind: 'broadcastFailed', severity: 'notice' }, testId(2), 'Spring launch'),
          item(
            { kind: 'sendingDomainNotBulkReady', severity: 'degraded' },
            testId(3),
            'news.acme.com',
          ),
          item({ kind: 'webhookDisabled', severity: 'notice' }, testId(4), 'https://a.test/x'),
        ],
      },
    }),
  )

  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  const rows = screen.getByRole('list', { name: 'Needs attention' }).getByRole('listitem')
  await expect
    .element(rows.nth(0).getByText('2 sending domains have no DMARC record', { exact: true }))
    .toBeVisible()
  await expect.element(rows.nth(1).getByText('Spring launch failed to send')).toBeVisible()
  await expect
    .element(
      rows.nth(2).getByText('The webhook endpoint https://a.test/x is disabled', { exact: true }),
    )
    .toBeVisible()
  await expect.element(rows.nth(3)).not.toBeInTheDocument()
  const first = rows.nth(0).getByRole('button')
  const second = rows.nth(1).getByRole('button')
  const third = rows.nth(2).getByRole('button')
  await expect.element(first).toHaveAttribute('aria-expanded', 'true')
  await expect.element(second).toHaveAttribute('aria-expanded', 'false')
  await expect.element(third).toHaveAttribute('aria-expanded', 'false')
  await second.click()
  await expect.element(first).toHaveAttribute('aria-expanded', 'false')
  await expect.element(second).toHaveAttribute('aria-expanded', 'true')
  await expect.element(third).toHaveAttribute('aria-expanded', 'false')
  await expectAccessible()
})

// noSubject is an item about the Workspace as a whole, with no figures.
const noSubject = ({ kind, severity }: Pick<SiteAttentionItem, 'kind' | 'severity'>) => ({
  ...item({ kind, severity }, '', ''),
  subject: null,
})

test.each([
  {
    kind: 'sendingDomainEnvelopeBroken',
    items: [
      item(
        { kind: 'sendingDomainEnvelopeBroken', severity: 'blocked' },
        testId(1),
        'bounce.acme.com (Production)',
      ),
    ],
    title: 'The custom MAIL FROM for bounce.acme.com (Production) failed its check',
    detail:
      'SES can reject sends while its MX record fails. Fix the MX record of that MAIL FROM domain.',
  },
  {
    kind: 'sendingDomainVerificationLost',
    items: [
      item(
        { kind: 'sendingDomainVerificationLost', severity: 'blocked' },
        testId(1),
        'lost.acme.com',
      ),
    ],
    title: 'The DKIM record of lost.acme.com is gone',
    detail:
      'Mail from it is held until the domain verifies again. Publish its DKIM record, then verify the domain.',
  },
  {
    kind: 'integrationProviderStopped',
    items: [
      item({ kind: 'integrationProviderStopped', severity: 'blocked' }, testId(1), 'Main SES'),
    ],
    title: 'Your provider has stopped the account behind Main SES',
    detail:
      'Nothing sends through it until the provider reinstates the account. Resolve it with the provider.',
  },
  {
    kind: 'integrationProviderRefused',
    items: [item({ kind: 'integrationProviderRefused', severity: 'blocked' }, testId(1), 'Twilio')],
    title: "Twilio's credentials or account were refused by its provider",
    detail: 'Nothing sends through it until it is saved again with working credentials',
  },
  {
    kind: 'broadcastHeld',
    items: [
      {
        ...item({ kind: 'broadcastHeld', severity: 'blocked' }, testId(1), 'Spring launch'),
        holdReason: 'unverified_domain',
      },
    ],
    title: 'Spring launch is on hold',
    detail:
      'The sending domain is not verified. Publish its DKIM record and verify the domain to resume.',
  },
  {
    kind: 'broadcastHeld without a reason',
    items: [item({ kind: 'broadcastHeld', severity: 'blocked' }, testId(1), 'Spring launch')],
    title: 'Spring launch is on hold',
    detail: 'Nothing is lost: its remaining recipients are sent once the hold lifts',
  },
  {
    kind: 'automationCannotSend',
    items: [
      {
        ...item({ kind: 'automationCannotSend', severity: 'blocked' }, testId(1), 'Welcome'),
        holdReason: 'provider_stopped',
      },
    ],
    title: 'Welcome cannot send its emails',
    detail:
      'Your email provider has stopped sending from your account. Resolve it with the provider: sending resumes on its own once the provider reinstates the account. Each email waits until this is fixed.',
  },
  {
    kind: 'automationCannotSend without a reason',
    items: [item({ kind: 'automationCannotSend', severity: 'blocked' }, testId(1), 'Welcome')],
    title: 'Welcome cannot send its emails',
    detail: 'Each email waits until it can be sent',
  },
  {
    kind: 'deliverabilityWarning',
    items: [
      {
        ...noSubject({ kind: 'deliverabilityWarning', severity: 'degraded' }),
        abuse: { domain: 'a.test', metric: 'complaint', rate: 0.002 },
      },
    ],
    title: 'The complaint rate on a.test is 0.2% over the last 24 hours',
    detail:
      'That is over the warning limit. Clean your list: if the rate keeps rising, sending for this workspace is suspended automatically.',
  },
  {
    kind: 'sendCapSpent',
    items: [noSubject({ kind: 'sendCapSpent', severity: 'degraded' })],
    title: 'This workspace has sent its daily sending limit',
    detail: 'The rest goes out as it refills over the next 24 hours',
  },
  {
    kind: 'scheduledBroadcastOverSendCap',
    items: [
      {
        ...item(
          { kind: 'scheduledBroadcastOverSendCap', severity: 'degraded' },
          testId(1),
          'Summer sale',
        ),
        count: 1200,
        estimatedCompletionAt: '2026-06-02T10:00:00Z',
      },
    ],
    title: "This workspace's daily sending limit will slow Summer sale",
    detail:
      /^It goes to about 1,200 contacts and, with what is scheduled before it, is expected to finish by .*2026/,
  },
  {
    kind: 'providerLimitSpent',
    items: [item({ kind: 'providerLimitSpent', severity: 'degraded' }, testId(1), 'Backup SES')],
    title: 'Backup SES has sent its daily limit',
    detail: 'The rest goes out as the limit refills',
  },
  {
    kind: 'integrationProviderProbation',
    items: [
      item({ kind: 'integrationProviderProbation', severity: 'degraded' }, testId(1), 'Review SES'),
    ],
    title: 'Your provider has put the account behind Review SES under review',
    detail:
      'It still sends, but if its bounce or complaint rate stays high, the provider may stop it. Keep bounces and complaints low.',
  },
  {
    kind: 'integrationProviderSandbox',
    items: [
      item({ kind: 'integrationProviderSandbox', severity: 'degraded' }, testId(1), 'Staging SES'),
    ],
    title: "Staging SES is in its provider's sandbox",
    detail:
      'It sends only to addresses verified with the provider. Request production access from the provider to send to your contacts.',
  },
  {
    kind: 'integrationNoPreset',
    items: [item({ kind: 'integrationNoPreset', severity: 'degraded' }, testId(1), 'Custom SES')],
    title: 'Custom SES has no preset',
    detail:
      'No bounces or complaints come back from this integration, so they are not suppressed. Set its preset to receive them.',
  },
  {
    kind: 'sendingDomainNotBulkReady',
    items: [
      item({ kind: 'sendingDomainNotBulkReady', severity: 'degraded' }, testId(1), 'mail.acme.com'),
    ],
    title: 'mail.acme.com has no DMARC record',
    detail:
      'Gmail and Yahoo reject or spam-folder bulk mail from it. Publish the suggested DMARC record, then verify the domain again.',
  },
  {
    kind: 'enrollmentsFailed',
    items: [item({ kind: 'enrollmentsFailed', severity: 'notice' }, testId(1), 'Onboarding')],
    title: '1 run of Onboarding failed this week',
    detail: 'The automation lists each failed enrollment with its reason',
  },
  {
    kind: 'broadcastFailed',
    items: [item({ kind: 'broadcastFailed', severity: 'notice' }, testId(1), 'Autumn launch')],
    title: 'Autumn launch failed to send',
    detail: 'Open its report to see what went out before it failed',
  },
  {
    kind: 'webhookDisabled',
    items: [item({ kind: 'webhookDisabled', severity: 'notice' }, testId(1), 'https://a.test/x')],
    title: 'The webhook endpoint https://a.test/x is disabled',
    detail:
      'It receives no events until it is enabled again. Its status in the list of webhook endpoints says why.',
  },
  {
    kind: 'postalAddressMissing',
    items: [noSubject({ kind: 'postalAddressMissing', severity: 'blocked' })],
    title: 'This workspace has no postal address',
    detail: 'Its marketing email cannot be scheduled, sent or published until you add one',
  },
] satisfies { kind: string; items: SiteAttentionItem[]; title: string; detail: string | RegExp }[])(
  '$kind says what is wrong in its title and how to fix it in its detail',
  async ({ items, title, detail }) => {
    worker.use(handleSiteAttentionGet({ body: { items } }))

    const { screen } = await renderWithRouter(<AttentionPage />, mount)

    const row = screen.getByRole('list', { name: 'Needs attention' }).getByRole('listitem')
    await expect.element(row.getByText(title, { exact: true })).toBeVisible()
    await expect.element(row.getByText(detail, { exact: true })).toBeVisible()
  },
)

// pair is two items of one kind and severity about the given objects, held for the given reason.
const pair = (
  { kind, severity }: Pick<SiteAttentionItem, 'kind' | 'severity'>,
  names: [string, string],
  holdReason: SiteAttentionItem['holdReason'] = null,
) =>
  names.map((name, index) => ({
    ...item({ kind, severity }, testId(index + 1), name),
    holdReason,
  }))

test.each([
  {
    kind: 'sendingDomainVerificationLost',
    items: pair({ kind: 'sendingDomainVerificationLost', severity: 'blocked' }, [
      'a.acme.com',
      'b.acme.com',
    ]),
    title: 'The DKIM records of 2 sending domains are gone',
    detail:
      'Mail from them is held until they verify again. Publish their DKIM records, then verify the domains.',
    names: ['a.acme.com', 'b.acme.com'] as const,
  },
  {
    kind: 'integrationProviderStopped',
    items: pair({ kind: 'integrationProviderStopped', severity: 'blocked' }, [
      'Main SES',
      'Backup SES',
    ]),
    title: 'Your providers have stopped the accounts behind 2 integrations',
    detail:
      'Nothing sends through them until the providers reinstate the accounts. Resolve it with each provider.',
    names: ['Main SES', 'Backup SES'] as const,
  },
  {
    kind: 'integrationProviderRefused',
    items: pair({ kind: 'integrationProviderRefused', severity: 'blocked' }, [
      'Twilio',
      'News bot',
    ]),
    title: 'The credentials of 2 integrations were refused by their providers',
    detail: 'Nothing sends through them until each is saved again with working credentials',
    names: ['Twilio', 'News bot'] as const,
  },
  {
    kind: 'broadcastHeld',
    items: pair(
      { kind: 'broadcastHeld', severity: 'blocked' },
      ['Spring launch', 'Summer launch'],
      'no_integration',
    ),
    title: '2 broadcasts are on hold',
    detail:
      'No email integration can send it: the one it uses is disabled or archived, or the workspace has no default. Choose an integration that sends, or set a default, to resume.',
    names: ['Spring launch', 'Summer launch'] as const,
  },
  {
    kind: 'broadcastHeld without a reason',
    items: pair({ kind: 'broadcastHeld', severity: 'blocked' }, ['Spring launch', 'Summer launch']),
    title: '2 broadcasts are on hold',
    detail: 'Nothing is lost: the remaining recipients of each are sent once its hold lifts',
    names: ['Spring launch', 'Summer launch'] as const,
  },
  {
    kind: 'automationCannotSend',
    items: pair(
      { kind: 'automationCannotSend', severity: 'blocked' },
      ['Welcome', 'Onboarding'],
      'unverified_domain',
    ),
    title: '2 automations cannot send their emails',
    detail:
      'The sending domain is not verified. Publish its DKIM record and verify the domain to resume. Each email waits until this is fixed.',
    names: ['Welcome', 'Onboarding'] as const,
  },
  {
    kind: 'providerLimitSpent',
    items: pair({ kind: 'providerLimitSpent', severity: 'degraded' }, ['Main SES', 'Backup SES']),
    title: '2 integrations have sent their daily limits',
    detail: 'The rest goes out as the limits refill',
    names: ['Main SES', 'Backup SES'] as const,
  },
  {
    kind: 'integrationProviderProbation',
    items: pair({ kind: 'integrationProviderProbation', severity: 'degraded' }, [
      'Main SES',
      'Backup SES',
    ]),
    title: 'Your providers have put the accounts behind 2 integrations under review',
    detail:
      'They still send, but if the bounce or complaint rate of one stays high, the provider may stop it. Keep bounces and complaints low.',
    names: ['Main SES', 'Backup SES'] as const,
  },
  {
    kind: 'integrationProviderSandbox',
    items: pair({ kind: 'integrationProviderSandbox', severity: 'degraded' }, [
      'Main SES',
      'Backup SES',
    ]),
    title: "2 integrations are in their provider's sandbox",
    detail:
      'They send only to addresses verified with the provider. Request production access from the provider to send to your contacts.',
    names: ['Main SES', 'Backup SES'] as const,
  },
  {
    kind: 'integrationNoPreset',
    items: pair({ kind: 'integrationNoPreset', severity: 'degraded' }, ['Custom SES', 'Main SES']),
    title: '2 integrations have no preset',
    detail:
      'No bounces or complaints come back from these integrations, so they are not suppressed. Set their presets to receive them.',
    names: ['Custom SES', 'Main SES'] as const,
  },
  {
    kind: 'broadcastFailed',
    items: pair({ kind: 'broadcastFailed', severity: 'notice' }, [
      'Autumn launch',
      'Winter launch',
    ]),
    title: '2 broadcasts failed to send',
    detail: 'Open the report of each to see what went out before it failed',
    names: ['Autumn launch', 'Winter launch'] as const,
  },
  {
    kind: 'webhookDisabled',
    items: pair({ kind: 'webhookDisabled', severity: 'notice' }, [
      'https://a.test/x',
      'https://b.test/y',
    ]),
    title: '2 webhook endpoints are disabled',
    detail:
      'They receive no events until they are enabled again. The status of each in the list of webhook endpoints says why.',
    names: ['https://a.test/x', 'https://b.test/y'] as const,
  },
  {
    kind: 'sendingDomainNotBulkReady',
    items: pair({ kind: 'sendingDomainNotBulkReady', severity: 'degraded' }, [
      'c.acme.com',
      'd.acme.com',
    ]),
    title: '2 sending domains have no DMARC record',
    detail:
      'Gmail and Yahoo reject or spam-folder bulk mail from them. Publish the suggested DMARC records, then verify the domains again.',
    names: ['c.acme.com', 'd.acme.com'] as const,
  },
])(
  '$kind counts its objects in its title and lists every one of them',
  async ({ items, title, detail, names: [firstName, secondName] }) => {
    worker.use(handleSiteAttentionGet({ body: { items } }))

    const { screen } = await renderWithRouter(<AttentionPage />, mount)

    const row = screen.getByRole('list', { name: 'Needs attention' }).getByRole('listitem')
    await expect.element(row.getByText(title, { exact: true })).toBeVisible()
    await expect.element(row.getByText(detail, { exact: true })).toBeVisible()
    await expect.element(row.getByText(firstName, { exact: true })).toBeVisible()
    await expect.element(row.getByText(secondName, { exact: true })).toBeVisible()
  },
)

test('broken envelopes explain whether SES rejects mail or falls back', async () => {
  const baseItem = {
    kind: 'sendingDomainEnvelopeBroken',
    since: null,
    holdReason: null,
    abuse: null,
    estimatedCompletionAt: null,
  } as const
  worker.use(
    handleSiteAttentionGet({
      body: {
        items: [
          {
            ...baseItem,
            severity: 'blocked',
            ...about('sendingDomainEnvelope', testId(1), 'bounce.news.test (Production)'),
          },
          {
            ...baseItem,
            severity: 'degraded',
            ...about('sendingDomainEnvelope', testId(2), 'bounce.news.test (Backup)'),
          },
        ],
      },
    }),
  )
  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  const rows = screen.getByRole('list', { name: 'Needs attention' }).getByRole('listitem')
  await expect
    .element(
      rows
        .nth(0)
        .getByText('The custom MAIL FROM for bounce.news.test (Production) failed its check'),
    )
    .toBeVisible()
  await expect
    .element(rows.nth(0).getByText(/^SES can reject sends while its MX record fails/))
    .toBeVisible()
  await expect
    .element(
      rows.nth(1).getByText('The custom MAIL FROM for bounce.news.test (Backup) failed its check'),
    )
    .toBeVisible()
  await rows.nth(1).getByRole('button').click()
  await expect
    .element(rows.nth(1).getByText(/^SES can fall back to its own MAIL FROM domain/))
    .toBeVisible()
})

test('each item says what is wrong and links to where it is fixed', async () => {
  worker.use(
    handleSiteAttentionGet({
      body: {
        items: [
          {
            since: null,
            holdReason: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'sendingDomainVerificationLost',
            severity: 'blocked',
            subject: { type: 'sendingDomain', id: testId(6), name: 'lost.acme.com' },
            count: 1,
          },
          {
            since: null,
            holdReason: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'enrollmentsFailed',
            severity: 'notice',
            subject: { type: 'automation', id: testId(100), name: 'Welcome series' },
            count: 2,
          },
          {
            subject: null,
            since: null,
            holdReason: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'sendCapSpent',
            severity: 'degraded',
            count: 1,
          },
        ],
      },
    }),
  )

  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  await expect
    .element(screen.getByText(/The DKIM record of lost.acme.com is gone/))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Open domains' }))
    .toHaveAttribute('href', '/workspaces/101/settings/domains')
  await expect
    .element(screen.getByRole('button', { name: '2 runs of Welcome series failed this week' }))
    .toBeVisible()
  await screen.getByRole('button', { name: '2 runs of Welcome series failed this week' }).click()
  await expect
    .element(screen.getByRole('link', { name: 'Open the automation' }))
    .toHaveAttribute('href', `/workspaces/101/automations/${testId(100)}/report`)
  await expect.element(screen.getByText(/sent its daily sending limit/)).toBeInTheDocument()
})

test('a refused integration links to the form that saves its credentials', async () => {
  worker.use(
    handleSiteAttentionGet({
      body: {
        items: [
          {
            since: null,
            holdReason: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'integrationProviderRefused',
            severity: 'blocked',
            ...about('integration', testId(8), 'Twilio (+15017250604)'),
          },
        ],
      },
    }),
  )

  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  await expect
    .element(screen.getByText(/Twilio \(\+15017250604\)'s credentials or account were refused/))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Save its credentials' }))
    .toHaveAttribute('href', `/workspaces/101/settings/integrations/${testId(8)}/credentials`)
})

test('refused integrations in one row each link to their own credentials', async () => {
  worker.use(
    handleSiteAttentionGet({
      body: {
        items: [
          {
            since: null,
            holdReason: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'integrationProviderRefused',
            severity: 'blocked',
            ...about('integration', testId(8), 'Twilio'),
          },
          {
            since: null,
            holdReason: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'integrationProviderRefused',
            severity: 'blocked',
            ...about('integration', testId(9), 'News bot'),
          },
        ],
      },
    }),
  )

  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  await expect
    .element(screen.getByText(/The credentials of 2 integrations were refused/))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'News bot' }))
    .toHaveAttribute('href', `/workspaces/101/settings/integrations/${testId(9)}/credentials`)
  await expect
    .element(screen.getByRole('link', { name: 'Twilio' }))
    .toHaveAttribute('href', `/workspaces/101/settings/integrations/${testId(8)}/credentials`)
})

const noPreset = (id: string, name: string) => ({
  since: null,
  holdReason: null,
  abuse: null,
  estimatedCompletionAt: null,
  kind: 'integrationNoPreset' as const,
  severity: 'degraded' as const,
  ...about('integration', id, name),
})

test('an integration without a preset links to its preset settings', async () => {
  worker.use(handleSiteAttentionGet({ body: { items: [noPreset(testId(1), 'Custom SES')] } }))

  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  const link = screen.getByRole('link', { name: 'Set its preset' })
  await expect.element(link).toBeInTheDocument()
  expect(linkTarget(link.element())).toEqual({
    path: '/workspaces/101/settings/email',
    search: { inbound: testId(1) },
  })
})

test('integrations without a preset in one row each link to their own preset settings', async () => {
  worker.use(
    handleSiteAttentionGet({
      body: { items: [noPreset(testId(1), 'Custom SES'), noPreset(testId(2), 'Main SES')] },
    }),
  )

  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  const customSes = screen.getByRole('link', { name: 'Custom SES' })
  const ses = screen.getByRole('link', { name: 'Main SES' })
  await expect.element(customSes).toBeInTheDocument()
  expect(linkTarget(customSes.element()).search).toEqual({ inbound: testId(1) })
  expect(linkTarget(ses.element()).search).toEqual({ inbound: testId(2) })
})

test('items of one kind are one row that names every object, with one link', async () => {
  worker.use(
    handleSiteAttentionGet({
      body: {
        items: [
          {
            since: null,
            holdReason: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'webhookDisabled',
            severity: 'notice',
            ...about('webhookEndpoint', testId(1), 'https://a.test/x'),
          },
          {
            since: null,
            holdReason: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'sendingDomainNotBulkReady',
            severity: 'degraded',
            ...about('sendingDomain', testId(2), 'mail.acme.com'),
          },
          {
            since: null,
            holdReason: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'webhookDisabled',
            severity: 'notice',
            ...about('webhookEndpoint', testId(3), 'https://b.test/y'),
          },
          {
            since: null,
            holdReason: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'sendingDomainNotBulkReady',
            severity: 'degraded',
            ...about('sendingDomain', testId(4), 'news.acme.com'),
          },
          {
            since: null,
            holdReason: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'sendingDomainNotBulkReady',
            severity: 'degraded',
            ...about('sendingDomain', testId(5), 'shop.acme.com'),
          },
          {
            since: null,
            holdReason: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'sendingDomainNotBulkReady',
            severity: 'degraded',
            ...about('sendingDomain', testId(6), 'help.acme.com'),
          },
        ],
      },
    }),
  )

  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  await expect
    .element(screen.getByText('2 webhook endpoints are disabled', { exact: true }))
    .toBeVisible()
  await expect.element(screen.getByText('https://a.test/x', { exact: true })).toBeVisible()
  await expect.element(screen.getByText('https://b.test/y', { exact: true })).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Open webhook endpoints' })).toBeVisible()
  await screen.getByRole('button', { name: '4 sending domains have no DMARC record' }).click()
  await expect
    .element(screen.getByText('4 sending domains have no DMARC record', { exact: true }))
    .toBeVisible()
  await expect
    .element(
      screen.getByText(
        'Gmail and Yahoo reject or spam-folder bulk mail from them. Publish the suggested DMARC records, then verify the domains again.',
        { exact: true },
      ),
    )
    .toBeVisible()
  await expect.element(screen.getByText('mail.acme.com', { exact: true })).toBeVisible()
  await expect.element(screen.getByText('news.acme.com', { exact: true })).toBeVisible()
  await expect.element(screen.getByText('shop.acme.com', { exact: true })).toBeVisible()
  await expect.element(screen.getByText('help.acme.com', { exact: true })).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Open domains' })).toBeInTheDocument()
})

test('items of a kind that carries its own figures are never grouped', async () => {
  worker.use(
    handleSiteAttentionGet({
      body: {
        items: [
          {
            subject: null,
            since: null,
            holdReason: null,
            estimatedCompletionAt: null,
            kind: 'deliverabilityWarning',
            severity: 'degraded',
            count: 1,
            abuse: { domain: 'a.test', metric: 'bounce', rate: 0.05 },
          },
          {
            subject: null,
            since: null,
            holdReason: null,
            estimatedCompletionAt: null,
            kind: 'deliverabilityWarning',
            severity: 'degraded',
            count: 1,
            abuse: { domain: 'b.test', metric: 'complaint', rate: 0.002 },
          },
        ],
      },
    }),
  )

  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  await expect.element(screen.getByText(/bounce rate on a.test is 5%/)).toBeInTheDocument()
  await expect.element(screen.getByText(/complaint rate on b.test is 0.2%/)).toBeInTheDocument()
})

test('grouped broadcasts link each by its name, and differ by what holds them', async () => {
  worker.use(
    handleSiteAttentionGet({
      body: {
        items: [
          {
            since: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'broadcastHeld',
            severity: 'blocked',
            ...about('broadcast', testId(12), 'Spring launch'),
            holdReason: 'unverified_domain',
          },
          {
            since: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'broadcastHeld',
            severity: 'blocked',
            ...about('broadcast', testId(13), 'Summer launch'),
            holdReason: 'unverified_domain',
          },
          {
            since: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'broadcastHeld',
            severity: 'blocked',
            ...about('broadcast', testId(14), 'Autumn launch'),
            holdReason: 'no_integration',
          },
        ],
      },
    }),
  )

  const { screen, router } = await renderWithRouter(<AttentionPage />, mount)
  const report = (id: string) =>
    router.buildLocation({
      to: broadcastRoutes.email.report,
      params: { workspaceId: '101', broadcastId: id },
    }).href

  await expect.element(screen.getByText('2 broadcasts are on hold', { exact: true })).toBeVisible()
  await expect
    .element(
      screen.getByText(
        'The sending domain is not verified. Publish its DKIM record and verify the domain to resume.',
        { exact: true },
      ),
    )
    .toBeVisible()
  // An unverified domain is lifted on Domains: the names stay, and the row links there.
  await expect.element(screen.getByText('Spring launch', { exact: true })).toBeVisible()
  await expect.element(screen.getByText('Summer launch', { exact: true })).toBeVisible()
  await expect
    .element(screen.getByRole('link', { name: 'Open domains' }))
    .toHaveAttribute('href', '/workspaces/101/settings/domains')
  await expect.element(screen.getByText('Autumn launch is on hold', { exact: true })).toBeVisible()
  await screen.getByRole('button', { name: 'Autumn launch is on hold' }).click()
  await expect.element(screen.getByText(/^No email integration can send it/)).toBeVisible()
  await expect
    .element(screen.getByRole('link', { name: 'Open the broadcast' }))
    .toHaveAttribute('href', report(testId(14)))
})

test.each(Object.values(BroadcastChannel))(
  'a Broadcast links to the report of its Channel, alone or in a group, %s',
  async (channel) => {
    const held = (id: string, name: string) => ({
      ...item({ kind: 'broadcastHeld', severity: 'blocked' }, id, name),
      subject: { type: 'broadcast', id, name, channel } as const,
    })
    const failed = {
      ...item({ kind: 'broadcastFailed', severity: 'notice' }, testId(3), 'Autumn launch'),
      subject: { type: 'broadcast', id: testId(3), name: 'Autumn launch', channel } as const,
    }
    worker.use(
      handleSiteAttentionGet({
        body: {
          items: [held(testId(1), 'Spring launch'), held(testId(2), 'Summer launch'), failed],
        },
      }),
    )

    const { screen, router } = await renderWithRouter(<AttentionPage />, mount)

    const report = (id: string) =>
      router.buildLocation({
        to: broadcastRoutes[channel].report,
        params: { workspaceId: '101', broadcastId: id },
      }).href
    await expect
      .element(screen.getByRole('link', { name: 'Spring launch' }))
      .toHaveAttribute('href', report(testId(1)))
    await expect
      .element(screen.getByRole('link', { name: 'Summer launch' }))
      .toHaveAttribute('href', report(testId(2)))
    await screen.getByRole('button', { name: 'Autumn launch failed to send' }).click()
    await expect
      .element(screen.getByRole('link', { name: 'Open the broadcast' }))
      .toHaveAttribute('href', report(testId(3)))
  },
)

test('an automation that cannot send says why and links to it', async () => {
  worker.use(
    handleSiteAttentionGet({
      body: {
        items: [
          {
            since: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'automationCannotSend',
            severity: 'blocked',
            subject: { type: 'automation', id: testId(31), name: 'Welcome series' },
            count: 1,
            holdReason: 'provider_stopped',
          },
        ],
      },
    }),
  )

  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  await expect
    .element(screen.getByText('Welcome series cannot send its emails', { exact: true }))
    .toBeVisible()
  await expect
    .element(
      screen.getByText(
        /^Your email provider has stopped sending.* Each email waits until this is fixed\.$/,
      ),
    )
    .toBeVisible()
  await expect
    .element(screen.getByRole('link', { name: 'Open the automation' }))
    .toHaveAttribute('href', `/workspaces/101/automations/${testId(31)}/report`)
})

// A hold for an unverified From is lifted on Domains (ADR 0233); every other hold keeps its action.
test.each([
  {
    kind: 'broadcastHeld',
    name: 'Spring launch',
    ownAction: 'Open the broadcast',
    title: 'Spring launch is on hold',
  },
  {
    kind: 'automationCannotSend',
    name: 'Welcome',
    ownAction: 'Open the automation',
    title: 'Welcome cannot send its emails',
  },
] as const)(
  'a %s item held for an unverified domain leads to Domains, any other hold keeps its action',
  async ({ kind, name, ownAction, title }) => {
    worker.use(
      handleSiteAttentionGet({
        body: {
          items: [
            {
              ...item({ kind, severity: 'blocked' }, testId(1), name),
              holdReason: 'unverified_domain',
            },
          ],
        },
      }),
    )
    const { screen } = await renderWithRouter(<AttentionPage />, mount)
    await expect.element(screen.getByText(title, { exact: true })).toBeVisible()
    await expect
      .element(screen.getByRole('link', { name: 'Open domains' }))
      .toHaveAttribute('href', '/workspaces/101/settings/domains')
    await expect.element(screen.getByRole('link', { name: ownAction })).not.toBeInTheDocument()
  },
)

test('grouped items held for an unverified domain name each object and link once to Domains', async () => {
  worker.use(
    handleSiteAttentionGet({
      body: {
        items: [
          {
            ...item({ kind: 'broadcastHeld', severity: 'blocked' }, testId(1), 'Spring launch'),
            holdReason: 'unverified_domain',
          },
          {
            ...item({ kind: 'broadcastHeld', severity: 'blocked' }, testId(2), 'Summer launch'),
            holdReason: 'unverified_domain',
          },
        ],
      },
    }),
  )
  const { screen } = await renderWithRouter(<AttentionPage />, mount)
  await expect.element(screen.getByText('Spring launch', { exact: true })).toBeVisible()
  await expect.element(screen.getByText('Summer launch', { exact: true })).toBeVisible()
  await expect
    .element(screen.getByRole('link', { name: 'Open domains' }))
    .toHaveAttribute('href', '/workspaces/101/settings/domains')
})

// An Integration's item opens the settings of the Channel it sends on, where its provider is.
test("an Integration's item opens its Channel's settings", async () => {
  worker.use(
    handleSiteAttentionGet({
      body: {
        items: [
          {
            ...item({ kind: 'providerLimitSpent', severity: 'degraded' }, testId(1), 'Twilio'),
            subject: { type: 'integration', id: testId(1), name: 'Twilio', channel: 'sms' },
          },
        ],
      },
    }),
  )

  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  await expect
    .element(screen.getByRole('link', { name: 'Open channel settings' }))
    .toHaveAttribute('href', '/workspaces/101/settings/sms')
})
