import { expect, test } from 'vitest'

import type {
  SiteTurnOnWarehouseFeedInput,
  SiteUpdateWarehouseFeedInput,
  SiteWarehouseFeed,
  SiteWarehouseFeedSettings,
  SiteWarehouseFeedTable,
} from '../../../../generated/site-orval/models.ts'
import {
  getSiteWarehouseFeedsGetMockHandler,
  getSiteWarehouseFeedsLoadMockHandler,
  getSiteWarehouseFeedsPauseMockHandler,
  getSiteWarehouseFeedsResumeMockHandler,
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
          lastLoadedAt: '2026-01-01T10:00:00Z',
          nextLoadAt: '2026-01-01T16:00:00Z',
          error: null,
          ...table,
        },
      ],
      ...feed,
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

test('a Member who may not manage integrations sees a feed that is on and changes nothing', async () => {
  worker.use(getSiteWarehouseFeedsGetMockHandler(turnedOn({}, { state: 'paused' })))
  const screen = await open(false)
  await expect.element(settingOf(screen, 'State')).toHaveTextContent('Paused')
  await expect.element(settingOf(screen, 'Load interval')).toHaveTextContent('Every 6 hours')
  await expect.element(screen.getByRole('button')).not.toBeInTheDocument()
  await expectAccessible()
})

test('a Member who may not manage integrations sees the state and no button', async () => {
  worker.use(getSiteWarehouseFeedsGetMockHandler(off))
  const screen = await open(false)
  await expect.element(screen.getByText(/The Warehouse feed is off/)).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Turn on' })).not.toBeInTheDocument()
  await expectAccessible()
})
