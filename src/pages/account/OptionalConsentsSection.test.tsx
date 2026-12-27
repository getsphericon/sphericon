import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import { SiteOptionalConsentDecision } from '../../generated/site-orval/models.ts'
import type {
  SiteOptionalConsent,
  SiteOptionalConsentWithdrawal,
} from '../../generated/site-orval/models.ts'
import {
  getSiteOptionalConsentsListUrl,
  getSiteOptionalConsentsWithdrawUrl,
} from '../../generated/site-orval/site-user/site-user.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { worker } from '../../test/worker.ts'
import { OptionalConsentsSection } from './OptionalConsentsSection.tsx'

// The optional consents in effect (ADR 0062): one the User gave, one they never answered because
// they signed up before it existed.
const NEWS: SiteOptionalConsent = {
  key: 'news',
  line: 'I want to read [News from us](https://example.com/news/2026-01-01)',
  version: 1,
  decision: SiteOptionalConsentDecision.accepted,
  decidedAt: '2026-01-05T00:00:00Z',
}
const OFFERS: SiteOptionalConsent = { key: 'offers', line: 'Partner offers', version: 3 }

test('shows each consent on only while given, and withdraws one at its version', async () => {
  let consents = [NEWS, OFFERS]
  const changes: { key: string; body: unknown }[] = []
  worker.use(
    http.get(getSiteOptionalConsentsListUrl(), () => HttpResponse.json({ items: consents })),
    http.delete<{ key: string }, SiteOptionalConsentWithdrawal>(
      getSiteOptionalConsentsWithdrawUrl(':key'),
      async ({ request, params }) => {
        changes.push({ key: params.key, body: await request.json() })
        const withdrawn = { ...NEWS, decision: SiteOptionalConsentDecision.withdrawn }
        consents = [withdrawn, OFFERS]
        return HttpResponse.json(withdrawn)
      },
    ),
  )
  const { screen } = await renderWithRouter(<OptionalConsentsSection />)

  const news = screen.getByRole('switch', { name: 'I want to read News from us' })
  await expect.element(news).toBeChecked()
  await expect.element(screen.getByRole('switch', { name: 'Partner offers' })).not.toBeChecked()
  await expect
    .element(screen.getByRole('link', { name: 'News from us' }))
    .toHaveAttribute('href', 'https://example.com/news/2026-01-01')
  await news.click()

  await expect.element(news).not.toBeChecked()
  expect(changes).toEqual([{ key: 'news', body: { version: 1 } }])
})
