import { beforeEach, expect, test } from 'vitest'

import { handleSiteAttentionGet } from '../../generated/site/msw.gen.ts'
import { Route as attentionRoute } from '../../routes/workspaces/$workspaceId/attention.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { testId } from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { AttentionPage } from './page.tsx'

const mount = routeMount(attentionRoute, { workspaceId: '101' })

// about is an item's object, for an item that stands for one failure.
const about = (id: string, name: string) => ({ subject: { id, name }, count: 1 })

type Kind = 'sendingDomainNotBulkReady' | 'webhookDisabled' | 'broadcastFailed'
type Severity = 'blocked' | 'degraded' | 'notice'

// item is an item of the read with no figures, about the given object.
const item = (
  { kind, severity }: { kind: Kind; severity: Severity },
  id: string,
  name: string,
) => ({
  kind,
  severity,
  since: null,
  holdReason: null,
  abuse: null,
  estimatedCompletionAt: null,
  ...about(id, name),
})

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
    .element(rows.nth(0).getByText(/2 sending domains have no published DMARC/))
    .toBeVisible()
  await expect.element(rows.nth(1).getByText('Spring launch failed to send')).toBeVisible()
  await expect.element(rows.nth(2).getByText(/https:\/\/a.test\/x disabled itself/)).toBeVisible()
  await expect.element(rows.nth(3)).not.toBeInTheDocument()
  await expectAccessible()
})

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
            ...about(testId(1), 'bounce.news.test (Production)'),
          },
          { ...baseItem, severity: 'degraded', ...about(testId(2), 'bounce.news.test (Backup)') },
        ],
      },
    }),
  )
  const { screen } = await renderWithRouter(<AttentionPage />, mount)
  await expect.element(screen.getByText(/bounce.news.test \(Production\).*reject/i)).toBeVisible()
  await expect.element(screen.getByText(/bounce.news.test \(Backup\).*fall back/i)).toBeVisible()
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
            subject: { id: testId(6), name: 'lost.acme.com' },
            count: 1,
          },
          {
            since: null,
            holdReason: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'enrollmentsFailed',
            severity: 'notice',
            subject: { id: testId(100), name: 'Welcome series' },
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
    .element(screen.getByRole('link', { name: 'Open email settings' }))
    .toHaveAttribute('href', '/workspaces/101/settings/channels/email')
  await expect
    .element(screen.getByText('2 runs of Welcome series failed this week'))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Open the automation' }))
    .toHaveAttribute('href', `/workspaces/101/automations/${testId(100)}`)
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
            ...about(testId(8), 'Twilio (+15017250604)'),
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
            ...about(testId(8), 'Twilio'),
          },
          {
            since: null,
            holdReason: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'integrationProviderRefused',
            severity: 'blocked',
            ...about(testId(9), 'News bot'),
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

test('items of one kind are one sentence that names them all, with one link', async () => {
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
            ...about(testId(1), 'https://a.test/x'),
          },
          {
            since: null,
            holdReason: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'sendingDomainNotBulkReady',
            severity: 'notice',
            ...about(testId(2), 'mail.acme.com'),
          },
          {
            since: null,
            holdReason: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'webhookDisabled',
            severity: 'notice',
            ...about(testId(3), 'https://b.test/y'),
          },
          {
            since: null,
            holdReason: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'sendingDomainNotBulkReady',
            severity: 'notice',
            ...about(testId(4), 'news.acme.com'),
          },
          {
            since: null,
            holdReason: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'sendingDomainNotBulkReady',
            severity: 'notice',
            ...about(testId(5), 'shop.acme.com'),
          },
          {
            since: null,
            holdReason: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'sendingDomainNotBulkReady',
            severity: 'notice',
            ...about(testId(6), 'help.acme.com'),
          },
        ],
      },
    }),
  )

  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  await expect
    .element(screen.getByText('2 webhooks disabled themselves after failing deliveries'))
    .toBeInTheDocument()
  await expect.element(screen.getByText('https://a.test/x, https://b.test/y')).toBeInTheDocument()
  await expect
    .element(screen.getByText(/4 sending domains have no published DMARC record/))
    .toBeInTheDocument()
  await expect
    .element(screen.getByText('mail.acme.com, news.acme.com, shop.acme.com and 1 more'))
    .toBeInTheDocument()
  await expect.element(screen.getByRole('link', { name: 'Open webhooks' })).toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Open email settings' }))
    .toBeInTheDocument()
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
            ...about(testId(12), 'Spring launch'),
            holdReason: 'unverified_domain',
          },
          {
            since: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'broadcastHeld',
            severity: 'blocked',
            ...about(testId(13), 'Summer launch'),
            holdReason: 'unverified_domain',
          },
          {
            since: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'broadcastHeld',
            severity: 'blocked',
            ...about(testId(14), 'Autumn launch'),
            holdReason: 'no_integration',
          },
        ],
      },
    }),
  )

  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  await expect
    .element(screen.getByText(/2 broadcasts are on hold. The sender domain is not verified/))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Spring launch' }))
    .toHaveAttribute('href', `/workspaces/101/broadcasts/${testId(12)}/report`)
  await expect
    .element(screen.getByRole('link', { name: 'Summer launch' }))
    .toHaveAttribute('href', `/workspaces/101/broadcasts/${testId(13)}/report`)
  await expect.element(screen.getByText(/Autumn launch is on hold/)).toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Open the broadcast' }))
    .toHaveAttribute('href', `/workspaces/101/broadcasts/${testId(14)}/report`)
})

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
            subject: { id: testId(31), name: 'Welcome series' },
            count: 1,
            holdReason: 'provider_stopped',
          },
        ],
      },
    }),
  )

  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  await expect
    .element(
      screen.getByText(
        /Welcome series cannot send its emails.*Your email provider has stopped sending/,
      ),
    )
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Open the automation' }))
    .toHaveAttribute('href', `/workspaces/101/automations/${testId(31)}`)
})
