import { beforeEach, expect, test, vi } from 'vitest'

import type {
  SiteWarehouseFeed,
  SiteWarehouseFeedSettings,
  SiteWarehouseFeedTable,
  SyncRun,
} from '../../../../generated/site-orval/models.ts'
import { getSiteConnectionsGetMockHandler } from '../../../../generated/site-orval/site-connections/site-connections.msw.ts'
import {
  getSiteWarehouseFeedsGetMockHandler,
  getSiteWarehouseFeedsListSyncRunsMockHandler,
  getSiteWarehouseFeedsStartOverMockHandler,
  getSiteWarehouseFeedsTurnOffMockHandler,
} from '../../../../generated/site-orval/site-warehouse-feeds/site-warehouse-feeds.msw.ts'
import { expectAccessible } from '../../../../test/expectAccessible.ts'
import { siteProvider, testId } from '../../../../test/payloads.ts'
import { renderWithRouter } from '../../../../test/renderWithRouter.tsx'
import { connection } from '../../../../test/sendingProviders.ts'
import { settingOf } from '../../../../test/settings.ts'
import { worker } from '../../../../test/worker.ts'
import { WarehouseFeed } from './WarehouseFeed.tsx'

const loadedRun: SyncRun = {
  id: testId(1),
  kind: 'warehouse_feed',
  runState: 'succeeded',
  startedAt: '2026-01-01T10:00:00Z',
  finishedAt: '2026-01-01T10:01:00Z',
  counts: { created: 0, updated: 0, skipped: 0, processed: 1234 },
}

const GUIDE = 'https://example.com/guide'

const database = siteProvider({
  providerId: 'example-database',
  displayName: 'Example Database',
  capabilities: ['warehouseFeed'],
  documentationUrl: GUIDE,
})

const off: SiteWarehouseFeed = { feed: null }

function turnedOn(
  table: Partial<SiteWarehouseFeedTable>,
  feed: Partial<SiteWarehouseFeedSettings> = {},
): SiteWarehouseFeed {
  return {
    feed: {
      state: 'running',
      loading: false,
      interval: '6h',
      tables: [
        {
          name: 'events',
          state: 'following',
          startOverReason: null,
          rowsSent: null,
          lastLoadedAt: '2026-01-01T10:00:00Z',
          nextLoadAt: '2026-01-01T16:00:00Z',
          awaitsAnswerUntil: null,
          error: null,
          stoppedAt: null,
          ...table,
        },
      ],
      ...feed,
    },
  }
}

function runsPage(items: SyncRun[]) {
  return {
    items,
    page: 1,
    pageSize: 10,
    totalItems: items.length,
    totalPages: items.length > 0 ? 1 : 0,
  }
}

beforeEach(() => {
  worker.use(
    getSiteWarehouseFeedsListSyncRunsMockHandler(runsPage([])),
    getSiteConnectionsGetMockHandler(connection(45, 'example-database')),
  )
})

async function open() {
  const { screen } = await renderWithRouter(
    <WarehouseFeed workspaceId="101" connectionId={testId(45)} provider={database} canManage />,
  )
  return screen
}

test('an open page follows a feed that is on: its state, its loads and how old they are', async () => {
  let current = turnedOn({ lastLoadedAt: new Date().toISOString() })
  let runs: SyncRun[] = []
  worker.use(
    getSiteWarehouseFeedsGetMockHandler(() => current),
    getSiteWarehouseFeedsListSyncRunsMockHandler(() => runsPage(runs)),
  )
  vi.useFakeTimers({
    toFake: ['setInterval', 'clearInterval', 'setTimeout', 'clearTimeout', 'Date'],
  })
  try {
    const screen = await open()
    await expect.element(settingOf(screen, 'State')).toHaveTextContent('On')
    await expect.element(screen.getByText('No loads yet')).toBeVisible()

    runs = [loadedRun]
    await vi.advanceTimersByTimeAsync(120_000)
    await expect.element(settingOf(screen, 'Table events')).toMatchTextContent('2 minutes ago')
    await expect.element(screen.getByText('1,234')).toBeVisible()

    current = turnedOn({ state: 'again', startOverReason: 'table_missing' }, { loading: true })
    await vi.advanceTimersByTimeAsync(10_000)
    await expect.element(settingOf(screen, 'State')).toHaveTextContent('Loading')
  } finally {
    vi.useRealTimers()
  }
})

test('asks before it turns the feed off', async () => {
  let current = turnedOn({})
  const turnedOff: string[] = []
  worker.use(
    getSiteWarehouseFeedsGetMockHandler(() => current),
    getSiteWarehouseFeedsTurnOffMockHandler(({ request }) => {
      turnedOff.push(new URL(request.url).pathname)
      current = off
      return current
    }),
  )
  const screen = await open()
  const dialog = screen.getByRole('dialog', { name: 'Turn off Warehouse feed' })
  const ask = async () => {
    await screen.getByRole('button', { name: 'Warehouse feed actions' }).click()
    await screen.getByRole('menuitem', { name: 'Turn off' }).click()
  }

  await ask()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Cancel' }).click()
  await expect.element(dialog).not.toBeInTheDocument()
  expect(turnedOff).toEqual([])

  await ask()
  await dialog.getByRole('button', { name: 'Turn off' }).click()
  await expect.element(screen.getByRole('button', { name: 'Turn on' })).toBeVisible()
  expect(turnedOff).toEqual([expect.stringContaining(testId(45))])
})

test('starts the feed over once that is confirmed', async () => {
  let current = turnedOn({})
  const asked: string[] = []
  worker.use(
    getSiteWarehouseFeedsGetMockHandler(() => current),
    getSiteWarehouseFeedsStartOverMockHandler(({ request }) => {
      asked.push(new URL(request.url).pathname)
      current = turnedOn(
        { state: 'again', startOverReason: 'by_hand', rowsSent: 0 },
        { loading: true },
      )
      return current
    }),
  )
  const screen = await open()
  const dialog = screen.getByRole('dialog', { name: 'Start the Warehouse feed over' })
  const ask = async () => {
    await screen.getByRole('button', { name: 'Warehouse feed actions' }).click()
    await screen.getByRole('menuitem', { name: 'Start over' }).click()
  }

  await ask()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Cancel' }).click()
  await expect.element(dialog).not.toBeInTheDocument()
  expect(asked).toEqual([])

  await ask()
  await dialog.getByRole('button', { name: 'Start over' }).click()
  await expect.element(settingOf(screen, 'State')).toHaveTextContent('Loading')
  expect(asked).toEqual([expect.stringContaining(testId(45))])
  await expectAccessible()
})
