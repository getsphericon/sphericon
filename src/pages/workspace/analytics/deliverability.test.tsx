import { expect, test } from 'vitest'

import { handleSiteAnalyticsDeliverability } from '../../../generated/site/msw.gen.ts'
import { Route as deliverabilityRoute } from '../../../routes/workspaces/$workspaceId/analytics/deliverability.tsx'
import { testId } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { DeliverabilityPage } from './deliverability.tsx'

// The test router does not run the section's search validation, so the window is spelled out.
const base = routeMount(deliverabilityRoute, { workspaceId: 'TestWs01' })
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
          },
          {
            sendingDomainId: testId(2),
            domain: 'news.acme.com',
            complaintRate: { numerator: 0, denominator: 0, rate: null },
            complaintCoverage: { numerator: 0, denominator: 0, rate: null },
            bounceRate: { numerator: 1, denominator: 1, rate: 1 },
          },
        ],
      },
    }),
  )

  const { screen } = await renderWithRouter(<DeliverabilityPage />, mount)

  const mail = screen.getByRole('row', { name: /mail\.acme\.com/ })
  // domain, sent, delivered, hard bounces, complaints, Complaint rate, covered, Bounce rate
  await expect.element(mail).toHaveTextContent('mail.acme.com150014002030.3%71.43%1.33%')
  const news = screen.getByRole('row', { name: /news\.acme\.com/ })
  await expect.element(news).toHaveTextContent('news.acme.com1010––100%')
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
          },
          {
            sendingDomainId: testId(4),
            domain: 'gmail-only.acme.com',
            complaintRate: { numerator: 0, denominator: 0, rate: null },
            complaintCoverage: { numerator: 0, denominator: 300, rate: 0 },
            bounceRate: { numerator: 0, denominator: 300, rate: 0 },
          },
        ],
      },
    }),
  )

  const { screen } = await renderWithRouter(<DeliverabilityPage />, mount)

  const promo = screen.getByRole('row', { name: /promo\.acme\.com/ })
  await expect.element(promo).toHaveTextContent('promo.acme.com41040021Too little data10%0.49%')
  // None of its deliveries counted: still too little data, not a dash.
  const gmailOnly = screen.getByRole('row', { name: /gmail-only\.acme\.com/ })
  await expect
    .element(gmailOnly)
    .toHaveTextContent('gmail-only.acme.com30030000Too little data0%0%')
})

test('says so when no domain had traffic in the window', async () => {
  worker.use(handleSiteAnalyticsDeliverability({ body: { windowHours: 168, domains: [] } }))

  const { screen } = await renderWithRouter(<DeliverabilityPage />, mount)

  await expect
    .element(screen.getByText('No Sending domain sent or delivered mail in this window'))
    .toBeInTheDocument()
})
