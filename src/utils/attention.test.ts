import { QueryClientProvider } from '@tanstack/react-query'
import { createElement } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { expect, test } from 'vitest'
import { renderHook } from 'vitest-browser-react'

import type { SiteAttentionItem } from '../generated/site-orval/models.ts'
import { useFormat } from '../hooks/useFormat.ts'
import { attentionItem, testId } from '../test/payloads.ts'
import { makeQueryClient } from '../test/renderWithProviders.tsx'
import { attentionRows, KINDS, nameOf } from './attention.ts'

// What a row of the read says, in the page's own words: the hook gives the `t` and the formats
// the page hands to a kind's `say`.
async function say(items: SiteAttentionItem[]) {
  const queryClient = makeQueryClient()
  const { result } = await renderHook(() => ({ t: useTranslation().t, format: useFormat() }), {
    wrapper: ({ children }: { children: ReactNode }) =>
      createElement(QueryClientProvider, { client: queryClient }, children),
  })
  const rows = attentionRows(items)
  const [row] = rows
  if (row === undefined) {
    return { rows, said: undefined }
  }
  return {
    rows,
    said: KINDS[row.items[0].kind].say(result.current.t, row.items, {
      format: result.current.format,
    }),
  }
}

// The items of a row: one per name, of the kind and severity, held for the reason, with `over` on
// each.
const itemsOf = ({
  kind,
  severity,
  names,
  holdReason = null,
  over = {},
}: Pick<Row, 'kind' | 'severity' | 'names' | 'holdReason' | 'over'>): SiteAttentionItem[] =>
  names.map((name, index) => ({
    ...attentionItem({ kind, severity }, testId(index + 1), name),
    holdReason,
    ...over,
  }))

interface Row {
  kind: SiteAttentionItem['kind']
  severity: SiteAttentionItem['severity']
  // One name per object the row stands for; a kind about the whole Workspace has one empty name.
  names: string[]
  holdReason?: SiteAttentionItem['holdReason']
  // What differs from the item with no figures, on every item.
  over?: Partial<SiteAttentionItem>
  title: string
  // A string says the detail exactly; a matcher, one that carries a time.
  detail: unknown
}

test.each<Row>([
  {
    kind: 'sendingDomainEnvelopeBroken',
    severity: 'blocked',
    names: ['bounce.acme.com (Production)'],
    title: 'The custom MAIL FROM for bounce.acme.com (Production) failed its check',
    detail:
      'The provider can reject sends while the custom MAIL FROM MX record fails. Check the MX and SPF records for that domain.',
  },
  {
    kind: 'sendingDomainEnvelopeBroken',
    severity: 'degraded',
    names: ['bounce.acme.com (Backup)'],
    title: 'The custom MAIL FROM for bounce.acme.com (Backup) failed its check',
    detail:
      'The provider can fall back to its own MAIL FROM domain. SPF then fails to align with yours. Check the MX and SPF records for that MAIL FROM domain.',
  },
  {
    kind: 'sendingDomainVerificationLost',
    severity: 'blocked',
    names: ['lost.acme.com'],
    title: 'The DKIM record of lost.acme.com is gone',
    detail:
      'Mail from it is held until the domain verifies again. Publish its DKIM record, then verify the domain.',
  },
  {
    kind: 'connectionProviderStopped',
    severity: 'blocked',
    names: ['Main SES'],
    title: 'Your provider has stopped the account of Main SES',
    detail:
      'Nothing sends through its senders until the provider reinstates the account. Resolve it with the provider.',
  },
  {
    kind: 'connectionProviderRefused',
    severity: 'blocked',
    names: ['Twilio'],
    title: 'The credentials or account of Twilio were refused by its provider',
    detail:
      'Nothing sends through its senders until the connection is saved again with working credentials',
  },
  {
    kind: 'broadcastHeld',
    severity: 'blocked',
    names: ['Spring launch'],
    holdReason: 'unverified_domain',
    title: 'Spring launch is on hold',
    detail:
      'The sending domain is not verified. Publish its DKIM record and verify the domain to resume.',
  },
  {
    kind: 'broadcastHeld',
    severity: 'blocked',
    names: ['Spring launch'],
    title: 'Spring launch is on hold',
    detail: 'Nothing is lost: its remaining recipients are sent once the hold lifts',
  },
  {
    kind: 'broadcastHeld',
    severity: 'blocked',
    names: ['Spring launch'],
    holdReason: 'high_bounces',
    over: { bounces: { hardBounces: 12, sent: 200, left: 42 } },
    title: 'Spring launch is on hold',
    detail:
      '12 of 200 messages sent bounced hard, and 42 recipients are left. Open the broadcast to continue it or cancel it.',
  },
  {
    kind: 'automationCannotSend',
    severity: 'blocked',
    names: ['Welcome'],
    holdReason: 'provider_stopped',
    title: 'Welcome cannot send its emails',
    detail:
      "Your email provider has stopped sending from the connection's account. Resolve it with the provider: sending resumes on its own once the provider reinstates the account. Each email waits until this is fixed.",
  },
  {
    kind: 'automationCannotSend',
    severity: 'blocked',
    names: ['Welcome'],
    title: 'Welcome cannot send its emails',
    detail: 'Each email waits until it can be sent',
  },
  {
    kind: 'deliverabilityWarning',
    severity: 'degraded',
    names: [''],
    over: { abuse: { domain: 'a.test', metric: 'complaint', rate: 0.002, count: 2, total: 1000 } },
    title: 'The complaint rate on a.test is 0.2% over the last 7 days (2 of 1,000)',
    detail:
      'That is over the warning limit. Clean your list and check the sending domain before your email provider acts on it.',
  },
  {
    kind: 'deliverabilityWarning',
    severity: 'degraded',
    names: [''],
    over: { abuse: { domain: 'a.test', metric: 'bounce', rate: 0.05, count: 10, total: 200 } },
    title: 'The bounce rate on a.test is 5% over the last 7 days (10 of 200)',
    detail:
      'That is over the warning limit. Clean your list and check the sending domain before your email provider acts on it.',
  },
  {
    kind: 'sendCapSpent',
    severity: 'degraded',
    names: [''],
    title: 'This workspace has sent its daily sending limit',
    detail: 'The rest goes out as it refills over the next 24 hours',
  },
  {
    kind: 'scheduledBroadcastOverSendCap',
    severity: 'degraded',
    names: ['Summer sale'],
    over: { count: 1200, estimatedCompletionAt: '2026-06-02T10:00:00Z' },
    title: "This workspace's daily sending limit will slow Summer sale",
    detail: expect.stringMatching(
      /^It goes to about 1,200 contacts and, with what is scheduled before it, is expected to finish by .*2026/,
    ),
  },
  {
    kind: 'scheduledBroadcastOverProviderLimit',
    severity: 'degraded',
    names: ['Summer sale'],
    over: {
      count: 1200,
      estimatedCompletionAt: '2026-06-02T10:00:00Z',
      providerLimit: { connectionId: '1', connectionName: 'Main SES', perDay: 900 },
    },
    title: 'The daily limit of Main SES will slow Summer sale',
    detail: expect.stringMatching(
      /^It goes to about 1,200 contacts\. The connection lets broadcasts send 900 messages per 24 hours, so, with what goes out through it before, it is expected to finish by .*2026.*\.$/,
    ),
  },
  {
    kind: 'eventSourceQuiet',
    severity: 'degraded',
    names: [''],
    over: { since: '2026-06-02T10:00:00Z' },
    title: 'No deliveries from segment (Default) for a day',
    detail: expect.stringMatching(/^Last delivery was .*2026.*\. If this input sends in batches/),
  },
  {
    kind: 'providerLimitSpent',
    severity: 'degraded',
    names: ['Backup SES'],
    title: 'Backup SES has sent its daily limit',
    detail: 'The rest goes out as the limit refills',
  },
  {
    kind: 'connectionProviderProbation',
    severity: 'degraded',
    names: ['Review SES'],
    title: 'Your provider has put the account of Review SES under review',
    detail:
      'Its senders still send, but if the bounce or complaint rate stays high, the provider may stop the account. Keep bounces and complaints low.',
  },
  {
    kind: 'connectionProviderSandbox',
    severity: 'degraded',
    names: ['Staging SES'],
    title: "Staging SES is in its provider's sandbox",
    detail:
      'Its senders send only to addresses verified with the provider. Request production access from the provider to send to your contacts.',
  },
  {
    kind: 'integrationNoInboundAdapter',
    severity: 'degraded',
    names: ['Custom SES'],
    title: 'Custom SES has no inbound adapter',
    detail:
      'No bounces or complaints come back from this sender, so they are not suppressed. Set its inbound adapter to receive them.',
  },
  {
    kind: 'sendingDomainNotBulkReady',
    severity: 'degraded',
    names: ['mail.acme.com'],
    title: 'mail.acme.com has no DMARC record',
    detail:
      'Gmail and Yahoo reject or spam-folder bulk mail from it. Publish the suggested DMARC record, then verify the domain again.',
  },
  {
    kind: 'enrollmentsFailed',
    severity: 'notice',
    names: ['Onboarding'],
    title: '1 run of Onboarding failed this week',
    detail: 'The automation lists each failed enrollment with its reason',
  },
  {
    kind: 'broadcastFailed',
    severity: 'notice',
    names: ['Autumn launch'],
    title: 'Autumn launch failed to send',
    detail: 'Open its report to see what went out before it failed',
  },
  {
    kind: 'broadcastSeriesFeedUnreadable',
    severity: 'notice',
    names: ['Blog digest'],
    title: 'The feed of Blog digest cannot be read',
    detail:
      'No issue is sent until it reads again. Check the feed address and the site that serves it.',
  },
  {
    kind: 'webhookDisabled',
    severity: 'notice',
    names: ['https://a.test/x'],
    title: 'The webhook endpoint https://a.test/x is disabled',
    detail:
      'It receives no events until it is enabled again. Its status in the list of webhook endpoints says why.',
  },
  {
    kind: 'webhookDeliveriesLate',
    severity: 'notice',
    names: ['https://a.test/x'],
    title: 'The deliveries to https://a.test/x have waited for more than a day',
    detail:
      'A delivery that is still waiting 72 hours after its event is given up. Check how fast your receiver accepts requests. The endpoint’s page shows how many wait.',
  },
  {
    kind: 'warehouseFeedFailing',
    severity: 'notice',
    names: ['Reports'],
    title: 'The Warehouse feed of Reports is failing',
    detail:
      'Its tables in your database lack what was written since. The connection’s page says why and what to do.',
  },
  {
    kind: 'adSpendReadingFailing',
    severity: 'notice',
    names: ['Search ads'],
    title: 'The ad spend of Search ads is not being read',
    detail:
      'What was read before stays, and newer days are missing. The connection’s page says why and what to do.',
  },
  {
    kind: 'adSpendOverlap',
    severity: 'notice',
    names: ['Search ads'],
    title: 'Choose what to do with the ad spend of Search ads',
    detail:
      'You already have spend for the same campaigns and days. Nothing more is read until you choose on the connection’s page.',
  },
  {
    kind: 'consentStatementMissing',
    severity: 'blocked',
    names: [''],
    title: 'This workspace has not stated that its list agreed to its marketing',
    detail:
      'Its marketing email cannot be scheduled, sent or published until an owner or admin states that the people on its list agreed to receive it',
  },
  {
    kind: 'verifiedAddressRuleHeldBack',
    severity: 'notice',
    names: [''],
    title: 'Marketing email here still goes to unverified addresses',
    detail:
      'A live form asked for an email address, and no confirmation email was set up on a verified sending domain, so the upgrade did not turn on “Send marketing email only to verified addresses”. An owner or admin sets up the confirmation email if it is not set up yet and then turns the setting on, or keeps it off in Privacy and consent.',
  },
  {
    kind: 'postalAddressMissing',
    severity: 'blocked',
    names: [''],
    title: 'This workspace has no postal address',
    detail: 'Its marketing email cannot be scheduled, sent or published until you add one',
  },
])('one $kind item says "$title" and how to fix it in its detail', async (row) => {
  const { rows, said } = await say(itemsOf(row))

  expect(rows.map((one) => one.items.map((item) => item.kind))).toEqual([[row.kind]])
  expect(said).toEqual({ title: row.title, detail: row.detail })
})

test.each<Row>([
  {
    kind: 'sendingDomainVerificationLost',
    severity: 'blocked',
    names: ['a.acme.com', 'b.acme.com'],
    title: 'The DKIM records of 2 sending domains are gone',
    detail:
      'Mail from them is held until they verify again. Publish their DKIM records, then verify the domains.',
  },
  {
    kind: 'connectionProviderStopped',
    severity: 'blocked',
    names: ['Main SES', 'Backup SES'],
    title: 'Your providers have stopped the accounts of 2 connections',
    detail:
      'Nothing sends through their senders until the providers reinstate the accounts. Resolve it with each provider.',
  },
  {
    kind: 'connectionProviderRefused',
    severity: 'blocked',
    names: ['Twilio', 'News bot'],
    title: 'The credentials of 2 connections were refused by their providers',
    detail:
      'Nothing sends through their senders until each connection is saved again with working credentials',
  },
  {
    kind: 'broadcastHeld',
    severity: 'blocked',
    names: ['Spring launch', 'Summer launch'],
    holdReason: 'no_integration',
    title: '2 broadcasts are on hold',
    detail:
      'No email sender can send it: the one it uses is disabled or archived, or the workspace has no default. Choose a sender that is enabled, or set a default, to resume.',
  },
  {
    kind: 'broadcastHeld',
    severity: 'blocked',
    names: ['Spring launch', 'Summer launch'],
    title: '2 broadcasts are on hold',
    detail: 'Nothing is lost: the remaining recipients of each are sent once its hold lifts',
  },
  {
    kind: 'automationCannotSend',
    severity: 'blocked',
    names: ['Welcome', 'Onboarding'],
    holdReason: 'unverified_domain',
    title: '2 automations cannot send their emails',
    detail:
      'The sending domain is not verified. Publish its DKIM record and verify the domain to resume. Each email waits until this is fixed.',
  },
  {
    kind: 'providerLimitSpent',
    severity: 'degraded',
    names: ['Main SES', 'Backup SES'],
    title: '2 connections have sent their daily limits',
    detail: 'The rest goes out as the limits refill',
  },
  {
    kind: 'connectionProviderProbation',
    severity: 'degraded',
    names: ['Main SES', 'Backup SES'],
    title: 'Your providers have put the accounts of 2 connections under review',
    detail:
      'Their senders still send, but if the bounce or complaint rate of one account stays high, the provider may stop it. Keep bounces and complaints low.',
  },
  {
    kind: 'connectionProviderSandbox',
    severity: 'degraded',
    names: ['Main SES', 'Backup SES'],
    title: "2 connections are in their provider's sandbox",
    detail:
      'Their senders send only to addresses verified with the provider. Request production access from the provider to send to your contacts.',
  },
  {
    kind: 'integrationNoInboundAdapter',
    severity: 'degraded',
    names: ['Custom SES', 'Main SES'],
    title: '2 senders have no inbound adapter',
    detail:
      'No bounces or complaints come back from these senders, so they are not suppressed. Set their inbound adapters to receive them.',
  },
  {
    kind: 'broadcastFailed',
    severity: 'notice',
    names: ['Autumn launch', 'Winter launch'],
    title: '2 broadcasts failed to send',
    detail: 'Open the report of each to see what went out before it failed',
  },
  {
    kind: 'broadcastSeriesFeedUnreadable',
    severity: 'notice',
    names: ['Blog digest', 'News digest'],
    title: 'The feeds of 2 broadcast series cannot be read',
    detail:
      'None of them sends an issue until its feed reads again. Check the feed addresses and the sites that serve them.',
  },
  {
    kind: 'webhookDisabled',
    severity: 'notice',
    names: ['https://a.test/x', 'https://b.test/y'],
    title: '2 webhook endpoints are disabled',
    detail:
      'They receive no events until they are enabled again. The status of each in the list of webhook endpoints says why.',
  },
  {
    kind: 'sendingDomainNotBulkReady',
    severity: 'degraded',
    names: ['c.acme.com', 'd.acme.com'],
    title: '2 sending domains have no DMARC record',
    detail:
      'Gmail and Yahoo reject or spam-folder bulk mail from them. Publish the suggested DMARC records, then verify the domains again.',
  },
])('$names.length $kind items are one row that counts them: "$title"', async (row) => {
  const { rows, said } = await say(itemsOf(row))

  expect(rows.map((one) => one.items.map(nameOf))).toEqual([row.names])
  expect(said).toEqual({ title: row.title, detail: row.detail })
})

test('items of a kind that carries its own figures, or whose objects are told apart, are never grouped', () => {
  const rows = attentionRows([
    {
      ...attentionItem({ kind: 'deliverabilityWarning', severity: 'degraded' }),
      abuse: { domain: 'a.test', metric: 'bounce', rate: 0.05, count: 10, total: 200 },
    },
    {
      ...attentionItem({ kind: 'deliverabilityWarning', severity: 'degraded' }),
      abuse: { domain: 'b.test', metric: 'complaint', rate: 0.002, count: 2, total: 1000 },
    },
    attentionItem({ kind: 'sendingDomainEnvelopeBroken', severity: 'blocked' }, testId(1), 'a'),
    attentionItem({ kind: 'sendingDomainEnvelopeBroken', severity: 'degraded' }, testId(2), 'b'),
  ])

  expect(rows.map((row) => row.items.length)).toEqual([1, 1, 1, 1])
})

test("the rows keep the read's order, a grouped row where its first item stood", () => {
  const rows = attentionRows([
    attentionItem({ kind: 'sendingDomainNotBulkReady', severity: 'degraded' }, testId(1), 'mail'),
    attentionItem({ kind: 'broadcastFailed', severity: 'notice' }, testId(2), 'Spring launch'),
    attentionItem({ kind: 'sendingDomainNotBulkReady', severity: 'degraded' }, testId(3), 'news'),
    attentionItem({ kind: 'webhookDisabled', severity: 'notice' }, testId(4), 'webhook'),
  ])

  expect(rows.map((row) => row.items.map(nameOf))).toEqual([
    ['mail', 'news'],
    ['Spring launch'],
    ['webhook'],
  ])
})

test('held broadcasts group by what holds them', () => {
  const held = { kind: 'broadcastHeld', severity: 'blocked' } as const
  const rows = attentionRows([
    { ...attentionItem(held, testId(1), 'Spring'), holdReason: 'unverified_domain' },
    { ...attentionItem(held, testId(2), 'Autumn'), holdReason: 'no_integration' },
    { ...attentionItem(held, testId(3), 'Summer'), holdReason: 'unverified_domain' },
  ])

  expect(rows.map((row) => row.items.map(nameOf))).toEqual([['Spring', 'Summer'], ['Autumn']])
})

// The items of one Connection or one Event source share the id of their subject.
test('the streams and topics of one Connection, and the inputs of one Event source, are rows of their own', () => {
  const stream = attentionItem(
    { kind: 'connectionImportStreamNotOffered', severity: 'notice' },
    testId(1),
    'Desk',
  )
  const topic = attentionItem(
    { kind: 'connectionTopicNotOffered', severity: 'notice' },
    testId(1),
    'Desk',
  )
  const quiet = attentionItem({ kind: 'eventSourceQuiet', severity: 'degraded' }, testId(2))
  const input = { type: 'eventSource', id: testId(2), platform: 'segment' } as const
  const items: SiteAttentionItem[] = [
    { ...stream, streamId: 'closures' },
    { ...stream, streamId: 'replies' },
    { ...topic, topicId: 'closed' },
    { ...topic, topicId: 'opened' },
    { ...quiet, subject: { ...input, inputId: testId(11), inputName: 'Website' } },
    { ...quiet, subject: { ...input, inputId: testId(12), inputName: 'Backend' } },
  ]

  expect(attentionRows(items).map((row) => row.items)).toEqual(items.map((item) => [item]))
})
