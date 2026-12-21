import { http } from 'msw'
import { expect, test } from 'vitest'

import { getSiteAttentionGetMockHandler } from '../generated/site-orval/site-attention/site-attention.msw.ts'
import { getSiteAttentionGetUrl } from '../generated/site-orval/site-attention/site-attention.ts'
import { Route as attentionRoute } from '../routes/workspaces/$workspaceId/attention.tsx'
import { expectAccessible } from '../test/expectAccessible.ts'
import { attentionItem, testId } from '../test/payloads.ts'
import { idle, readAgain } from '../test/queryClients.ts'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { routeMount } from '../test/routeMount.ts'
import { siteRefusal } from '../test/siteRefusal.ts'
import { worker } from '../test/worker.ts'
import { AttentionNavLink } from './AttentionNavLink.tsx'

// dmarc is an item about a Sending domain without DMARC, a kind the page says once for all of them.
const dmarc = (id: string, name: string) =>
  attentionItem({ kind: 'sendingDomainNotBulkReady', severity: 'degraded' }, id, name)

const failedRuns = {
  ...attentionItem({ kind: 'enrollmentsFailed', severity: 'notice' }, testId(9), 'Welcome series'),
  count: 2,
}

test('Needs attention leads to its page and counts the rows of it', async () => {
  worker.use(
    getSiteAttentionGetMockHandler({
      items: [
        dmarc(testId(1), 'mail.acme.com'),
        dmarc(testId(2), 'news.acme.com'),
        failedRuns,
        dmarc(testId(3), 'shop.acme.com'),
      ],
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
    getSiteAttentionGetMockHandler({
      items: [
        dmarc(testId(1), 'mail.acme.com'),
        dmarc(testId(2), 'news.acme.com'),
        dmarc(testId(3), 'shop.acme.com'),
      ],
    }),
  )
  const { screen } = await renderWithRouter(<AttentionNavLink workspaceId="1" />)

  const entry = screen.getByRole('link', { name: /^Needs attention/ })
  await expect.element(entry.getByText('1', { exact: true })).toBeVisible()
})

test.each([
  { when: 'nothing is open', handler: getSiteAttentionGetMockHandler({ items: [] }) },
  {
    when: 'the read fails',
    handler: http.get<{ workspaceId: string }>(getSiteAttentionGetUrl(':workspaceId'), () =>
      siteRefusal(500),
    ),
  },
])('Needs attention stays without a badge when $when', async ({ handler }) => {
  worker.use(handler)
  const { screen } = await renderWithRouter(<AttentionNavLink workspaceId="1" />)
  await idle()

  await expect
    .element(screen.getByRole('link', { name: 'Needs attention', exact: true }))
    .toBeVisible()
})

test('Needs attention drops its count when a later read fails', async () => {
  worker.use(getSiteAttentionGetMockHandler({ items: [failedRuns] }))
  const { screen } = await renderWithRouter(<AttentionNavLink workspaceId="1" />)
  const entry = screen.getByRole('link', { name: /^Needs attention/ })
  await expect.element(entry.getByText('1', { exact: true })).toBeVisible()

  worker.use(
    http.get<{ workspaceId: string }>(getSiteAttentionGetUrl(':workspaceId'), () =>
      siteRefusal(500),
    ),
  )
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

// rejection is an item about a Sending domain that a Mailbox provider rejects the mail of.
const rejection = (provider: 'gmail' | 'yahoo') => ({
  ...attentionItem(
    { kind: 'mailboxProviderRejectsSendingDomain', severity: 'degraded' },
    testId(1),
    'mail.acme.com',
  ),
  mailboxProvider: provider,
})

test('two providers rejecting one domain are two rows in the count', async () => {
  worker.use(getSiteAttentionGetMockHandler({ items: [rejection('gmail'), rejection('yahoo')] }))
  const { screen } = await renderWithRouter(<AttentionNavLink workspaceId="1" />)

  const entry = screen.getByRole('link', { name: /^Needs attention/ })

  await expect.element(entry.getByText('2', { exact: true })).toBeVisible()
})
