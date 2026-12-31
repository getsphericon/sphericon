import { beforeEach, expect, test, vi } from 'vitest'
import { page } from 'vitest/browser'

import type {
  SiteTurnOnWarehouseFeedInput,
  SiteUpdateWarehouseFeedInput,
  SiteWarehouseFeed,
  SiteWarehouseFeedSettings,
  SiteWarehouseFeedTable,
  SyncRun,
  SyncRunErrorCode,
} from '../../../../generated/site-orval/models.ts'
import { getSiteConnectionsGetMockHandler } from '../../../../generated/site-orval/site-connections/site-connections.msw.ts'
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
import { showPage } from '../../../../i18n.ts'
import { expectAccessible } from '../../../../test/expectAccessible.ts'
import { siteProvider, testId } from '../../../../test/payloads.ts'
import { idle } from '../../../../test/queryClients.ts'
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

async function open(canManage = true) {
  const { screen } = await renderWithRouter(
    <WarehouseFeed
      workspaceId="101"
      connectionId={testId(45)}
      provider={database}
      canManage={canManage}
    />,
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
      current = turnedOn({ state: 'first', rowsSent: 1200, lastLoadedAt: null }, { loading: true })
      return current
    }),
  )
  const screen = await open()
  const interval = screen.getByRole('radiogroup', { name: 'Load interval' })
  await expect.element(interval.getByRole('radio', { name: 'Every 3 hours' })).toBeChecked()
  await expectAccessible()

  await interval.getByRole('radio', { name: 'Every 6 hours' }).click()
  await screen.getByRole('button', { name: 'Turn on' }).click()

  await expect.element(settingOf(screen, 'State')).toHaveTextContent('Loading')
  await expect.element(settingOf(screen, 'Table events')).toMatchTextContent('1,200')
  await expect.element(settingOf(screen, 'Load interval')).toHaveTextContent('Every 6 hours')
  expect(inputs).toEqual([{ interval: '6h' }])
})

test('says that a table fails and when it is tried again, and opens the reason', async () => {
  const nextLoadAt = new Date(Date.now() + 20 * 60_000).toISOString()
  worker.use(
    getSiteWarehouseFeedsGetMockHandler(turnedOn({ error: 'service_unavailable', nextLoadAt })),
  )
  const screen = await open()
  await expect.element(settingOf(screen, 'State')).toHaveTextContent('Failing')
  const table = settingOf(screen, 'Table events')
  await expect.element(table).toMatchTextContent('in 20 minutes')

  await table.getByRole('button', { name: 'The last load failed' }).click()
  await expect.element(screen.getByRole('dialog')).toBeVisible()
  await expectAccessible()
})

test.for([
  {
    error: 'settings_rejected',
    says: 'A setting of this connection does not work',
    guides: [GUIDE],
  },
  {
    error: 'setup_required',
    says: 'Something in the database has to be put right',
    guides: [GUIDE],
  },
  { error: 'foreign_tables', says: 'that this feed did not create', guides: [GUIDE] },
  { error: 'authorization_rejected', says: 'The database rejected the credentials', guides: [] },
] satisfies { error: SyncRunErrorCode; says: string; guides: string[] }[])(
  'a load that stopped says why, by its answer: $error',
  async ({ error, says, guides }) => {
    worker.use(
      getSiteWarehouseFeedsGetMockHandler(turnedOn({ error, stoppedAt: '2026-01-01T10:00:00Z' })),
    )
    const screen = await open()
    const table = settingOf(screen, 'Table events')
    await table.getByRole('button', { name: 'Loading stopped' }).click()
    await expect.element(screen.getByRole('dialog')).toMatchTextContent(says)
    const link = table.getByRole('link', { name: 'How to connect Example Database' })
    expect(link.elements().map((element) => element.getAttribute('href'))).toEqual(guides)
  },
)

test('lists the recent loads with their results and rows', async () => {
  const failed: SyncRun = {
    ...loadedRun,
    id: testId(2),
    runState: 'failed',
    counts: { ...loadedRun.counts, processed: 0 },
    error: { code: 'authorization_rejected', action: 'authorize' },
  }
  worker.use(
    getSiteWarehouseFeedsGetMockHandler(turnedOn({})),
    getSiteWarehouseFeedsListSyncRunsMockHandler(runsPage([failed, loadedRun])),
  )
  const screen = await open()
  const runs = screen.getByRole('table', { name: 'Recent loads' })
  await expect.element(runs.getByText('Failed')).toBeVisible()
  await expect.element(runs.getByText('Succeeded')).toBeVisible()
  await expect.element(runs.getByText('1,234')).toBeVisible()
  await expectAccessible()
})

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

test('the recent loads fit a phone, in the longer words of Russian too', async () => {
  worker.use(
    getSiteWarehouseFeedsGetMockHandler(turnedOn({})),
    getSiteWarehouseFeedsListSyncRunsMockHandler({
      ...runsPage([loadedRun]),
      totalItems: 19,
      totalPages: 2,
    }),
  )
  const { innerWidth, innerHeight } = window
  await page.viewport(360, 800)
  vi.stubGlobal('__APP_LOCALE__', 'ru')
  await showPage({ recipient: false })
  try {
    const screen = await open()
    const footer = screen.getByText(/^Страница/)
    await expect.element(footer).toMatchTextContent('Страница 1 из 2')
    const rows = screen.getByText('Отправлено строк')
    expect(rows.element().getBoundingClientRect().right).toBeLessThanOrEqual(window.innerWidth)
  } finally {
    vi.unstubAllGlobals()
    await showPage({ recipient: false })
    await page.viewport(innerWidth, innerHeight)
  }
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
  await loadNow.hover()
  await expect.element(screen.getByRole('tooltip')).toBeVisible()
  await expectAccessible()

  await screen.getByRole('button', { name: 'Resume' }).click()
  await expect.element(state).toHaveTextContent('On')
  await loadNow.click()
  await expect.element(state).toHaveTextContent('Loading')
})

test('says that a table waits for the answer to its last call, and that no load has started', async () => {
  const awaitsAnswerUntil = new Date(Date.now() + 12 * 60_000).toISOString()
  worker.use(
    getSiteWarehouseFeedsGetMockHandler(turnedOn({ awaitsAnswerUntil }, { loading: true })),
    getSiteWarehouseFeedsLoadMockHandler(turnedOn({ awaitsAnswerUntil }, { loading: true })),
  )
  const screen = await open()
  await expect
    .element(settingOf(screen, 'Table events'))
    .toMatchTextContent('starts after the answer, at the latest in 12 minutes')

  await screen.getByRole('button', { name: 'Load now' }).click()
  await expect.element(screen.getByText(/^No table can be loaded yet/)).toBeVisible()
  await expect.element(screen.getByText('The load has started')).not.toBeInTheDocument()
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
  await dialog.getByRole('radio', { name: 'Every 30 minutes' }).click()
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect.element(dialog).not.toBeInTheDocument()
  await expect.element(settingOf(screen, 'Load interval')).toHaveTextContent('Every 30 minutes')
  expect(inputs).toEqual([{ interval: '30m' }])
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

test('a paused feed is not started over, and says when it can be', async () => {
  worker.use(getSiteWarehouseFeedsGetMockHandler(turnedOn({}, { state: 'paused' })))
  const screen = await open()
  await screen.getByRole('button', { name: 'Warehouse feed actions' }).click()
  const startOver = screen.getByRole('menuitem', { name: 'Start over' })
  await startOver.hover()
  await expect.element(screen.getByRole('tooltip')).toBeVisible()

  await startOver.click({ force: true })
  await idle()
  await expect
    .element(screen.getByRole('dialog', { name: 'Start the Warehouse feed over' }))
    .not.toBeInTheDocument()
  await expectAccessible()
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

test('says that a table was dropped from the database and that reports miss it for now', async () => {
  worker.use(
    getSiteWarehouseFeedsGetMockHandler(
      turnedOn({ state: 'again', startOverReason: 'table_missing', rowsSent: 0 }),
    ),
  )
  const screen = await open()

  const table = settingOf(screen, 'Table events')
  await expect.element(table).toMatchTextContent('reports find no such table')
  await expect.element(table).not.toMatchTextContent('data from before')
  await table.getByRole('button').click()
  await expect.element(screen.getByText('The table was no longer in your database')).toBeVisible()
})

test('says when everything is loaded again of a table that waits for it', async () => {
  const nextLoadAt = new Date(Date.now() + 20 * 60_000).toISOString()
  worker.use(
    getSiteWarehouseFeedsGetMockHandler(
      turnedOn({ state: 'again', startOverReason: 'table_missing', rowsSent: 0, nextLoadAt }),
    ),
  )
  const screen = await open()

  const table = settingOf(screen, 'Table events')
  await expect.element(table).toMatchTextContent('Everything will be loaded again')
  await expect.element(table).toMatchTextContent('starts in 20 minutes')
  await expect.element(table).not.toMatchTextContent('is being loaded')
})
