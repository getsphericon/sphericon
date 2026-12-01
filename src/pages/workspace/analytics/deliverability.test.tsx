import { expect, test } from 'vitest'

import { handleSiteAnalyticsDeliverability } from '../../../generated/site/msw.gen.ts'
import { Route as deliverabilityRoute } from '../../../routes/workspaces/$workspaceId/analytics/deliverability.tsx'
import { MAILBOX_PROVIDER_ROWS, testId } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { DeliverabilityPage } from './deliverability.tsx'

// The test router does not run the section's search validation, so the window is spelled out.
const base = routeMount(deliverabilityRoute, { workspaceId: 'TestWs01' })
const mount = withSearch(base, { range: '7d' })

test('lists each domain with its counts and its rates, an undefined one as a dash', async () => {
  worker.use(
    handleSiteAnalyticsDeliverability({
      body: {
        windowHours: 168,
        domains: [
          {
            sendingDomainId: testId(1),
            domain: 'mail.acme.com',
            complaintRate: { numerator: 3, denominator: 1000, rate: 0.003 },
            bounceRate: { numerator: 20, denominator: 1050, rate: 20 / 1050 },
          },
          {
            sendingDomainId: testId(2),
            domain: 'news.acme.com',
            complaintRate: { numerator: 0, denominator: 0, rate: null },
            bounceRate: { numerator: 1, denominator: 1, rate: 1 },
          },
        ],
        mailboxProviders: [],
      },
    }),
  )

  const { screen } = await renderWithRouter(<DeliverabilityPage />, mount)

  const mail = screen.getByRole('row', { name: /mail\.acme\.com/ })
  // domain, sent, delivered, hard bounces, complaints, Complaint rate, Bounce rate
  await expect.element(mail).toHaveTextContent('mail.acme.com105010002030.3%1.9%')
  const news = screen.getByRole('row', { name: /news\.acme\.com/ })
  await expect.element(news).toHaveTextContent('news.acme.com1010–100%')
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
    .toHaveTextContent('Gmail and Google Workspace250%1 / 250%1 / 2100%1 / 10–')
  await expect
    .element(screen.getByRole('row', { name: /Yahoo and AOL/ }))
    .toHaveTextContent('Yahoo and AOL1100%1 / 10%0 / 10%0 / 11100%1 / 1')
  await expect
    .element(screen.getByRole('row', { name: /Not looked up yet/ }))
    .toHaveTextContent('Not looked up yet10%0 / 1100%1 / 1–0 / 00–')
})
