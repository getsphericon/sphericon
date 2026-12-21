import { expect, test } from 'vitest'

import { getSiteAnalyticsOpensByHourMockHandler } from '../../../../generated/site-orval/site-analytics/site-analytics.msw.ts'
import { Route as opensByHourRoute } from '../../../../routes/workspaces/$workspaceId/analytics/email/opens-by-hour.tsx'
import { expectAccessible } from '../../../../test/expectAccessible.ts'
import { openFigure } from '../../../../test/payloads.ts'
import { renderWithRouter } from '../../../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../../../test/routeMount.ts'
import { worker } from '../../../../test/worker.ts'
import { OpensByHourPage } from './opensByHour.tsx'

// The test router does not run the section's search validation, so the window is spelled out.
const base = routeMount(opensByHourRoute, { workspaceId: '101' })
const mount = withSearch(base, { range: '30d' })

const report = (opensAt: Record<string, number>) => ({
  opens: openFigure(Object.values(opensAt).reduce((a, b) => a + b, 0)),
  cells: Array.from({ length: 7 * 24 }, (_, i) => {
    const weekday = Math.floor(i / 24) + 1
    const hour = i % 24
    return { weekday, hour, opens: openFigure(opensAt[`${weekday}-${hour}`] ?? 0) }
  }),
})

test('names the opens of each hour by weekday and hour', async () => {
  worker.use(getSiteAnalyticsOpensByHourMockHandler(report({ '2-22': 7 })))
  const { screen } = await renderWithRouter(<OpensByHourPage />, mount)

  await expect.element(screen.getByText('Low confidence', { exact: true })).toBeVisible()
  await expectAccessible()
  await expect
    .element(screen.getByLabelText('Tuesday 22:00, 7 opens, Low confidence'))
    .toBeInTheDocument()
  await expect
    .element(screen.getByLabelText('Tuesday 21:00, 0 opens, Low confidence'))
    .toBeInTheDocument()
})

test('a window without opens shows the empty state instead of the grid', async () => {
  worker.use(getSiteAnalyticsOpensByHourMockHandler(report({})))
  const { screen } = await renderWithRouter(<OpensByHourPage />, mount)

  await expect.element(screen.getByText('No opens in this window')).toBeInTheDocument()
})
