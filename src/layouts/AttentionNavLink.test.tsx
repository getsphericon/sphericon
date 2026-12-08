import { expect, test } from 'vitest'

import { handleSiteAttentionGet } from '../generated/site/msw.gen.ts'
import { Route as attentionRoute } from '../routes/workspaces/$workspaceId/attention.tsx'
import { expectAccessible } from '../test/expectAccessible.ts'
import { testId } from '../test/payloads.ts'
import { problem } from '../test/problem.ts'
import { idle, readAgain } from '../test/queryClients.ts'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { routeMount } from '../test/routeMount.ts'
import { worker } from '../test/worker.ts'
import { AttentionNavLink } from './AttentionNavLink.tsx'

// dmarc is an item about a Sending domain without DMARC, a kind the page says once for all of them.
const dmarc = (id: string, name: string) => ({
  kind: 'sendingDomainNotBulkReady' as const,
  severity: 'degraded' as const,
  since: null,
  holdReason: null,
  abuse: null,
  estimatedCompletionAt: null,
  subject: { type: 'sendingDomain' as const, id, name },
  count: 1,
})

const failedRuns = {
  kind: 'enrollmentsFailed' as const,
  severity: 'notice' as const,
  since: null,
  holdReason: null,
  abuse: null,
  estimatedCompletionAt: null,
  subject: { type: 'automation' as const, id: testId(9), name: 'Welcome series' },
  count: 2,
}

test('Needs attention leads to its page and counts the rows of it', async () => {
  worker.use(
    handleSiteAttentionGet({
      body: {
        items: [
          dmarc(testId(1), 'mail.acme.com'),
          dmarc(testId(2), 'news.acme.com'),
          failedRuns,
          dmarc(testId(3), 'shop.acme.com'),
        ],
      },
    }),
  )
  const { screen } = await renderWithRouter(<AttentionNavLink workspaceId="1" />)

  const entry = screen.getByRole('link', { name: /^Needs attention/ })
  await expect
    .element(entry)
    .toHaveAttribute('href', routeMount(attentionRoute, { workspaceId: '1' }).initialPath)
  await expect.element(entry.getByText('2', { exact: true })).toBeVisible()
  await expectAccessible()
})

test('items of one grouped kind count one', async () => {
  worker.use(
    handleSiteAttentionGet({
      body: {
        items: [
          dmarc(testId(1), 'mail.acme.com'),
          dmarc(testId(2), 'news.acme.com'),
          dmarc(testId(3), 'shop.acme.com'),
        ],
      },
    }),
  )
  const { screen } = await renderWithRouter(<AttentionNavLink workspaceId="1" />)

  const entry = screen.getByRole('link', { name: /^Needs attention/ })
  await expect.element(entry.getByText('1', { exact: true })).toBeVisible()
})

test('Needs attention stays without a badge while nothing is open', async () => {
  worker.use(handleSiteAttentionGet({ body: { items: [] } }))
  const { screen } = await renderWithRouter(<AttentionNavLink workspaceId="1" />)
  await idle()

  await expect
    .element(screen.getByRole('link', { name: 'Needs attention', exact: true }))
    .toBeVisible()
})

test('Needs attention stays without a badge when the read fails', async () => {
  worker.use(handleSiteAttentionGet(() => problem(500)))
  const { screen } = await renderWithRouter(<AttentionNavLink workspaceId="1" />)
  await idle()

  await expect
    .element(screen.getByRole('link', { name: 'Needs attention', exact: true }))
    .toBeVisible()
})

test('Needs attention drops its count when a later read fails', async () => {
  worker.use(handleSiteAttentionGet({ body: { items: [failedRuns] } }))
  const { screen } = await renderWithRouter(<AttentionNavLink workspaceId="1" />)
  const entry = screen.getByRole('link', { name: /^Needs attention/ })
  await expect.element(entry.getByText('1', { exact: true })).toBeVisible()

  worker.use(handleSiteAttentionGet(() => problem(500)))
  await readAgain()

  await expect
    .element(screen.getByRole('link', { name: 'Needs attention', exact: true }))
    .toBeVisible()
})

test('Needs attention is current on its page', async () => {
  const { screen } = await renderWithRouter(
    <AttentionNavLink workspaceId="1" />,
    routeMount(attentionRoute, { workspaceId: '1' }),
  )

  await expect
    .element(screen.getByRole('link', { name: 'Needs attention', exact: true }))
    .toHaveAttribute('aria-current', 'page')
})
