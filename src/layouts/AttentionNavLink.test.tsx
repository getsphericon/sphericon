import { http } from 'msw'
import { expect, test } from 'vitest'

import { getSiteAttentionGetMockHandler } from '../generated/site-orval/site-attention/site-attention.msw.ts'
import { getSiteAttentionGetUrl } from '../generated/site-orval/site-attention/site-attention.ts'
import { attentionItem, testId } from '../test/payloads.ts'
import { readAgain } from '../test/queryClients.ts'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { siteRefusal } from '../test/siteRefusal.ts'
import { worker } from '../test/worker.ts'
import { AttentionNavLink } from './AttentionNavLink.tsx'

const failedRuns = {
  ...attentionItem({ kind: 'enrollmentsFailed', severity: 'notice' }, testId(9), 'Welcome series'),
  count: 2,
}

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
