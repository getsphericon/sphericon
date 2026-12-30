import { expect, test } from 'vitest'

import type {
  SiteTurnOnWarehouseFeedInput,
  SiteWarehouseFeed,
  SiteWarehouseFeedTable,
} from '../../../../generated/site-orval/models.ts'
import {
  getSiteWarehouseFeedsGetMockHandler,
  getSiteWarehouseFeedsTurnOnMockHandler,
} from '../../../../generated/site-orval/site-warehouse-feeds/site-warehouse-feeds.msw.ts'
import { expectAccessible } from '../../../../test/expectAccessible.ts'
import { testId } from '../../../../test/payloads.ts'
import { renderWithRouter } from '../../../../test/renderWithRouter.tsx'
import { settingOf } from '../../../../test/settings.ts'
import { worker } from '../../../../test/worker.ts'
import { WarehouseFeed } from './WarehouseFeed.tsx'

const off: SiteWarehouseFeed = { feed: null }

function turnedOn(table: Partial<SiteWarehouseFeedTable>): SiteWarehouseFeed {
  return {
    feed: {
      interval: '6h',
      tables: [
        {
          name: 'events',
          state: 'following',
          lastLoadedAt: '2026-01-01T10:00:00Z',
          nextLoadAt: '2026-01-01T16:00:00Z',
          error: null,
          ...table,
        },
      ],
    },
  }
}

async function open(canManage = true) {
  const { screen } = await renderWithRouter(
    <WarehouseFeed workspaceId="101" connectionId={testId(45)} canManage={canManage} />,
  )
  return screen
}

test('turns the feed on at the chosen interval and shows its first load', async () => {
  let current = off
  const inputs: SiteTurnOnWarehouseFeedInput[] = []
  worker.use(
    getSiteWarehouseFeedsGetMockHandler(() => current),
    getSiteWarehouseFeedsTurnOnMockHandler(async ({ request }) => {
      inputs.push(await request.json())
      current = turnedOn({ state: 'first', lastLoadedAt: null })
      return current
    }),
  )
  const screen = await open()
  const interval = screen.getByRole('combobox', { name: 'Load interval' })
  await expect.element(interval).toHaveValue('Every 3 hours')
  await expectAccessible()

  await interval.click()
  await screen.getByRole('option', { name: 'Every 6 hours' }).click()
  await screen.getByRole('button', { name: 'Turn on' }).click()

  await expect.element(screen.getByText('The whole history is being loaded')).toBeVisible()
  await expect.element(settingOf(screen, 'Load interval')).toHaveTextContent('Every 6 hours')
  expect(inputs).toEqual([{ interval: '6h' }])
})

test('shows when a table was last loaded and why the last load failed', async () => {
  worker.use(getSiteWarehouseFeedsGetMockHandler(turnedOn({ error: 'permission_denied' })))
  const screen = await open()
  const table = settingOf(screen, 'Table events')
  await expect.element(table.getByText(/^Last loaded/)).toBeVisible()
  await expect.element(table.getByText('The last load failed')).toBeVisible()
  await expect.element(table.getByText(/The database user lacks a permission/)).toBeVisible()
  await expect.element(table.getByText(/It is tried again at the next load/)).toBeVisible()
  await expectAccessible()
})

test('a Member who may not manage integrations sees the state and no button', async () => {
  worker.use(getSiteWarehouseFeedsGetMockHandler(off))
  const screen = await open(false)
  await expect.element(screen.getByText(/The Warehouse feed is off/)).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Turn on' })).not.toBeInTheDocument()
  await expectAccessible()
})
