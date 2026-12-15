import { expect, test } from 'vitest'

import { handleSiteAnalyticsDeliverability } from '../../../../generated/site/msw.gen.ts'
import { Route as deliverabilityRoute } from '../../../../routes/workspaces/$workspaceId/analytics/email/deliverability.tsx'
import { expectAccessible } from '../../../../test/expectAccessible.ts'
import { MAILBOX_PROVIDER_ROWS, testId } from '../../../../test/payloads.ts'
import { renderWithRouter } from '../../../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../../../test/routeMount.ts'
import { worker } from '../../../../test/worker.ts'
import { DeliverabilityPage } from './deliverability.tsx'

// The test router does not run the section's search validation, so the window is spelled out.
const base = routeMount(deliverabilityRoute, { workspaceId: '101' })
const mount = withSearch(base, { range: '7d' })

test('lists each domain with its counts, its rates and the share the Complaint rate covers', async () => {
  worker.use(
    handleSiteAnalyticsDeliverability({
      body: {
        windowHours: 168,
        domains: [
          {
            sendingDomainId: testId(1),
            domain: 'mail.acme.com',
            complaintRate: { numerator: 3, denominator: 1000, rate: 0.003 },
            complaintCoverage: { numerator: 1000, denominator: 1400, rate: 1000 / 1400 },
            bounceRate: { numerator: 20, denominator: 1500, rate: 20 / 1500 },
            senderRejectionRate: { numerator: 45, denominator: 1500, rate: 0.03 },
          },
          {
            sendingDomainId: testId(2),
            domain: 'news.acme.com',
            complaintRate: { numerator: 0, denominator: 0, rate: null },
            complaintCoverage: { numerator: 0, denominator: 0, rate: null },
            bounceRate: { numerator: 1, denominator: 1, rate: 1 },
            senderRejectionRate: { numerator: 0, denominator: 1, rate: 0 },
          },
        ],
        mailboxProviders: [],
      },
    }),
  )

  const { screen } = await renderWithRouter(<DeliverabilityPage />, mount)

  const mail = screen.getByRole('row', { name: /mail\.acme\.com/ })
  // domain, sent, delivered, hard bounces, sender rejections, complaints, Complaint rate, covered,
  // Bounce rate, sender rejection rate
  await expect.element(mail).toHaveTextContent('mail.acme.com15001400204530.3%71.43%1.33%3%')
  await expectAccessible()
  const news = screen.getByRole('row', { name: /news\.acme\.com/ })
  await expect.element(news).toHaveTextContent('news.acme.com10100––100%0%')
})

test('a Complaint rate under its floor says there is too little data, its share still shown', async () => {
  worker.use(
    handleSiteAnalyticsDeliverability({
      body: {
        windowHours: 168,
        domains: [
          {
            sendingDomainId: testId(3),
            domain: 'promo.acme.com',
            complaintRate: { numerator: 1, denominator: 40, rate: null },
            complaintCoverage: { numerator: 40, denominator: 400, rate: 0.1 },
            bounceRate: { numerator: 2, denominator: 410, rate: 2 / 410 },
            senderRejectionRate: { numerator: 0, denominator: 0, rate: null },
          },
          {
            sendingDomainId: testId(4),
            domain: 'gmail-only.acme.com',
            complaintRate: { numerator: 0, denominator: 0, rate: null },
            complaintCoverage: { numerator: 0, denominator: 300, rate: 0 },
            bounceRate: { numerator: 0, denominator: 300, rate: 0 },
            senderRejectionRate: { numerator: 0, denominator: 300, rate: 0 },
          },
        ],
        mailboxProviders: [],
      },
    }),
  )

  const { screen } = await renderWithRouter(<DeliverabilityPage />, mount)

  const promo = screen.getByRole('row', { name: /promo\.acme\.com/ })
  await expect.element(promo).toHaveTextContent('promo.acme.com410400201Too little data10%0.49%–')
  // None of its deliveries counted: still too little data, not a dash.
  const gmailOnly = screen.getByRole('row', { name: /gmail-only\.acme\.com/ })
  await expect
    .element(gmailOnly)
    .toHaveTextContent('gmail-only.acme.com300300000Too little data0%0%0%')
})

test('says so when no domain had traffic in the window', async () => {
  worker.use(
    handleSiteAnalyticsDeliverability({
      body: { windowHours: 168, domains: [], mailboxProviders: [] },
    }),
  )

  const { screen } = await renderWithRouter(<DeliverabilityPage />, mount)

  await expect
    .element(screen.getByText('No Sending domain sent or delivered mail in this window'))
    .toBeInTheDocument()
})

test('splits the mail of the window by mailbox provider, a dash where the provider reports no complaints', async () => {
  worker.use(
    handleSiteAnalyticsDeliverability({
      body: { windowHours: 168, domains: [], mailboxProviders: MAILBOX_PROVIDER_ROWS },
    }),
  )

  const { screen } = await renderWithRouter(<DeliverabilityPage />, mount)

  // provider, sent, delivered, bounced, clicked (each a rate over its counts), complaints, Complaint rate
  await expect
    .element(screen.getByRole('row', { name: /Gmail and Google Workspace/ }))
    .toHaveTextContent('Gmail and Google Workspace2450%1 / 250%1 / 2100%1 / 10–')
  await expect
    .element(screen.getByRole('row', { name: /Yahoo and AOL/ }))
    .toHaveTextContent('Yahoo and AOL10100%1 / 10%0 / 10%0 / 11100%1 / 1')
  await expect
    .element(screen.getByRole('row', { name: /Not looked up yet/ }))
    .toHaveTextContent('Not looked up yet100%0 / 1100%1 / 1–0 / 00–')
})
