import { beforeEach, expect, test } from 'vitest'

import type {
  SiteTurnOnWarehouseFeedInput,
  SiteUpdateWarehouseFeedInput,
  SiteWarehouseFeed,
  SiteWarehouseFeedSettings,
  SiteWarehouseFeedTable,
  SyncRun,
} from '../../../../generated/site-orval/models.ts'
import {
  getSiteWarehouseFeedsGetMockHandler,
  getSiteWarehouseFeedsListSyncRunsMockHandler,
  getSiteWarehouseFeedsLoadMockHandler,
  getSiteWarehouseFeedsPauseMockHandler,
  getSiteWarehouseFeedsResumeMockHandler,
  getSiteWarehouseFeedsStartOverMockHandler,
  getSiteWarehouseFeedsTurnOffMockHandler,
  getSiteWarehouseFeedsTurnOnMockHandler,
  getSiteWarehouseFeedsUpdateMockHandler,
} from '../../../../generated/site-orval/site-warehouse-feeds/site-warehouse-feeds.msw.ts'
import { expectAccessible } from '../../../../test/expectAccessible.ts'
import { testId } from '../../../../test/payloads.ts'
import { renderWithRouter } from '../../../../test/renderWithRouter.tsx'
import { settingOf } from '../../../../test/settings.ts'
import { worker } from '../../../../test/worker.ts'
import { WarehouseFeed } from './WarehouseFeed.tsx'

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
          lastLoadedAt: '2026-01-01T10:00:00Z',
          nextLoadAt: '2026-01-01T16:00:00Z',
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
  worker.use(getSiteWarehouseFeedsListSyncRunsMockHandler(runsPage([])))
})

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
      current = turnedOn({ state: 'first', lastLoadedAt: null }, { loading: true })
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

test('shows how far behind a failing table is and when it is tried again', async () => {
  const nextLoadAt = new Date(Date.now() + 20 * 60_000).toISOString()
  worker.use(
    getSiteWarehouseFeedsGetMockHandler(turnedOn({ error: 'service_unavailable', nextLoadAt })),
  )
  const screen = await open()
  const table = settingOf(screen, 'Table events')
  await expect.element(table).toMatchTextContent('Has everything up to')
  await expect.element(table).toMatchTextContent('The last load failed')
  await expect.element(table).toMatchTextContent('The database did not answer.')
  await expect.element(table).toMatchTextContent('Next try in 20 minutes')
  await expectAccessible()
})

test('says what to do about a table that stopped', async () => {
  worker.use(
    getSiteWarehouseFeedsGetMockHandler(
      turnedOn({
        error: 'permission_denied',
        nextLoadAt: null,
        stoppedAt: '2026-01-01T13:00:00Z',
      }),
    ),
  )
  const screen = await open()
  const table = settingOf(screen, 'Table events')
  await expect.element(table).toMatchTextContent('Loading stopped')
  await expect.element(table).toMatchTextContent('The database user lacks a permission.')
  await expect.element(table).toMatchTextContent('save this connection’s credentials again')
  await expect.element(table).not.toMatchTextContent('Next try')
  await expectAccessible()
})

test('lists the recent loads with their rows and errors', async () => {
  const loaded: SyncRun = {
    id: testId(1),
    kind: 'warehouse_feed',
    runState: 'succeeded',
    startedAt: '2026-01-01T10:00:00Z',
    finishedAt: '2026-01-01T10:01:00Z',
    counts: { created: 0, updated: 0, skipped: 0, processed: 1234 },
  }
  const failed: SyncRun = {
    ...loaded,
    id: testId(2),
    runState: 'failed',
    counts: { ...loaded.counts, processed: 0 },
    error: { code: 'authorization_rejected', action: 'authorize' },
  }
  worker.use(
    getSiteWarehouseFeedsGetMockHandler(turnedOn({})),
    getSiteWarehouseFeedsListSyncRunsMockHandler(runsPage([failed, loaded])),
  )
  const screen = await open()
  const runs = screen.getByRole('table', { name: 'Recent loads' })
  await expect.element(runs.getByText('Succeeded')).toBeVisible()
  await expect.element(runs.getByText('1,234')).toBeVisible()
  await expect.element(runs.getByText(/The database rejected the credentials/)).toBeVisible()
  await expectAccessible()
})

test('loads now, pauses and resumes', async () => {
  let current = turnedOn({})
  worker.use(
    getSiteWarehouseFeedsGetMockHandler(() => current),
    getSiteWarehouseFeedsLoadMockHandler(() => (current = turnedOn({}, { loading: true }))),
    getSiteWarehouseFeedsPauseMockHandler(() => (current = turnedOn({}, { state: 'paused' }))),
    getSiteWarehouseFeedsResumeMockHandler(() => (current = turnedOn({}))),
  )
  const screen = await open()
  const state = settingOf(screen, 'State')
  const loadNow = screen.getByRole('button', { name: 'Load now' })
  await expect.element(state).toHaveTextContent('On')

  await loadNow.click()
  await expect.element(state).toHaveTextContent('Loading')

  await screen.getByRole('button', { name: 'Pause' }).click()
  await expect.element(state).toHaveTextContent('Paused')
  await expect.element(loadNow).toHaveAttribute('data-disabled')
  await expectAccessible()

  await screen.getByRole('button', { name: 'Resume' }).click()
  await expect.element(state).toHaveTextContent('On')
  await expect.element(loadNow).not.toHaveAttribute('data-disabled')
})

test('changes the load interval', async () => {
  let current = turnedOn({})
  const inputs: SiteUpdateWarehouseFeedInput[] = []
  worker.use(
    getSiteWarehouseFeedsGetMockHandler(() => current),
    getSiteWarehouseFeedsUpdateMockHandler(async ({ request }) => {
      inputs.push(await request.json())
      current = turnedOn({}, { interval: '30m' })
      return current
    }),
  )
  const screen = await open()

  await screen.getByRole('button', { name: 'Edit load interval' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Load interval' })
  await dialog.getByRole('combobox', { name: 'Load interval' }).click()
  await screen.getByRole('option', { name: 'Every 30 minutes' }).click()
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect.element(dialog).not.toBeInTheDocument()
  await expect.element(settingOf(screen, 'Load interval')).toHaveTextContent('Every 30 minutes')
  expect(inputs).toEqual([{ interval: '30m' }])
})

test('says what stays in the database before it turns the feed off', async () => {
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
  await expect.element(dialog).toMatchTextContent('the tables stay in your database as they are')
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Cancel' }).click()
  await expect.element(dialog).not.toBeInTheDocument()
  expect(turnedOff).toEqual([])

  await ask()
  await dialog.getByRole('button', { name: 'Turn off' }).click()
  await expect.element(screen.getByRole('button', { name: 'Turn on' })).toBeVisible()
  expect(turnedOff).toEqual([expect.stringContaining(testId(45))])
})

test('starts the feed over once that is confirmed, and says why everything is loaded again', async () => {
  let current = turnedOn({})
  const asked: string[] = []
  worker.use(
    getSiteWarehouseFeedsGetMockHandler(() => current),
    getSiteWarehouseFeedsStartOverMockHandler(({ request }) => {
      asked.push(new URL(request.url).pathname)
      current = turnedOn({ state: 'again', startOverReason: 'by_hand' }, { loading: true })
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
  await expect.element(dialog).toMatchTextContent('needs room for a second copy')
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Cancel' }).click()
  await expect.element(dialog).not.toBeInTheDocument()
  expect(asked).toEqual([])

  await ask()
  await dialog.getByRole('button', { name: 'Start over' }).click()
  const table = settingOf(screen, 'Table events')
  await expect.element(table).toMatchTextContent('Everything is being loaded again')
  await expect.element(table).toMatchTextContent('A member started the feed over')
  await expect.element(table).toMatchTextContent('reports show the data from before')
  expect(asked).toEqual([expect.stringContaining(testId(45))])
  await expectAccessible()
})

test('a paused feed is not started over', async () => {
  worker.use(
    getSiteWarehouseFeedsGetMockHandler(
      turnedOn({ state: 'again', startOverReason: 'stood_still' }, { state: 'paused' }),
    ),
  )
  const screen = await open()
  await expect
    .element(settingOf(screen, 'Table events'))
    .toMatchTextContent('waits until the feed is resumed')
  await screen.getByRole('button', { name: 'Warehouse feed actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Start over' })).toBeDisabled()
})

test('a Member who may not manage integrations sees a feed that is on and changes nothing', async () => {
  worker.use(getSiteWarehouseFeedsGetMockHandler(turnedOn({}, { state: 'paused' })))
  const screen = await open(false)
  await expect.element(settingOf(screen, 'State')).toHaveTextContent('Paused')
  await expect.element(settingOf(screen, 'Load interval')).toHaveTextContent('Every 6 hours')
  await expect.element(screen.getByRole('button', { name: 'Load now' })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Resume' })).not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Edit load interval' }))
    .not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Warehouse feed actions' }))
    .not.toBeInTheDocument()
  await expectAccessible()
})

test('a Member who may not manage integrations sees the state and no button', async () => {
  worker.use(getSiteWarehouseFeedsGetMockHandler(off))
  const screen = await open(false)
  await expect.element(screen.getByText(/The Warehouse feed is off/)).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Turn on' })).not.toBeInTheDocument()
  await expectAccessible()
})
