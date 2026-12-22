import { expect, test } from 'vitest'

import type { ProviderLimitStatus as ProviderLimitStatusValue } from '../../generated/site-orval/models.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { ProviderLimitStatus } from './ProviderLimitStatus.tsx'

const status = (over: Partial<ProviderLimitStatusValue>): ProviderLimitStatusValue => ({
  perSecond: { limit: null, source: null },
  perDay: { limit: null, source: null },
  sentLast24h: 0,
  warnings: [],
  ...over,
})

test('an unlimited window says so', async () => {
  const { screen } = await renderWithRouter(<ProviderLimitStatus status={status({})} />)

  await expect.element(screen.getByText('Per second: Unlimited')).toBeInTheDocument()
  await expect.element(screen.getByText('Per 24 h: Unlimited')).toBeInTheDocument()
})

test('each ceiling names its source, the daily one against the sends of the last 24 hours', async () => {
  const { screen } = await renderWithRouter(
    <ProviderLimitStatus
      status={status({
        perSecond: { limit: 10, source: 'manual' },
        perDay: { limit: 1000, source: 'provider' },
        sentLast24h: 250,
      })}
    />,
  )

  await expect.element(screen.getByText('Manual')).toBeInTheDocument()
  await expect.element(screen.getByText('Provider')).toBeInTheDocument()
  await expect.element(screen.getByText('Sent in the last 24 h: 250 / 1,000')).toBeInTheDocument()
})
