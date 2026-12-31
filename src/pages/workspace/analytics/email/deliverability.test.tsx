import { expect, test } from 'vitest'

import { getSiteAnalyticsDeliverabilityMockHandler } from '../../../../generated/site-orval/site-analytics/site-analytics.msw.ts'
import { Route as deliverabilityRoute } from '../../../../routes/workspaces/$workspaceId/analytics/email/deliverability.tsx'
import { expectAccessible } from '../../../../test/expectAccessible.ts'
import { testId } from '../../../../test/payloads.ts'
import { renderWithRouter } from '../../../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../../../test/routeMount.ts'
import { worker } from '../../../../test/worker.ts'
import { DeliverabilityPage } from './deliverability.tsx'

// The test router does not run the section's search validation, so the window is spelled out.
const base = routeMount(deliverabilityRoute, { workspaceId: '101' })
const mount = withSearch(base, { range: '7d' })

test('a Complaint rate under its floor says there is too little data', async () => {
  worker.use(
    getSiteAnalyticsDeliverabilityMockHandler({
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
    }),
  )

  const { screen } = await renderWithRouter(<DeliverabilityPage />, mount)

  const promo = screen.getByRole('row', { name: /promo\.acme\.com/ })
  await expect.element(promo).toMatchTextContent('Too little data')
  await expectAccessible()
  // None of its deliveries counted: still too little data, not a dash.
  const gmailOnly = screen.getByRole('row', { name: /gmail-only\.acme\.com/ })
  await expect.element(gmailOnly).toMatchTextContent('Too little data')
})
