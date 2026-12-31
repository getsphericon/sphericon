import { beforeEach, expect, test } from 'vitest'

import type {
  SiteImportStream,
  StreamImport as StreamImportRead,
  SyncRun,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteStreamImportsGetMockHandler,
  getSiteStreamImportsListSyncRunsMockHandler,
  getSiteStreamImportsPauseMockHandler,
  getSiteStreamImportsResumeMockHandler,
  getSiteStreamImportsStartMockHandler,
} from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { testId } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { worker } from '../../../test/worker.ts'
import { StreamImport } from './StreamImport.tsx'

const orders: SiteImportStream = {
  id: 'orders',
  displayName: 'Orders',
  parametersSchema: '',
  reader: 'orders',
  syncModes: ['backfill'],
}

const saved: StreamImportRead = {
  state: 'idle',
  syncMode: 'backfill',
  parameters: {},
  mode: 'disabled',
  fields: [],
  progress: { created: 0, updated: 0, skipped: 0, processed: 0 },
}

function processed(state: StreamImportRead['state'], count: number): StreamImportRead {
  return { ...saved, state, progress: { ...saved.progress, processed: count } }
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
  worker.use(getSiteStreamImportsListSyncRunsMockHandler(runsPage([])))
})

async function open(stream = orders) {
  const { screen } = await renderWithRouter(
    <StreamImport
      workspaceId="101"
      connectionId={testId(45)}
      stream={stream}
      canManage
      unavailable={false}
    />,
  )
  return screen
}

test('starts an import that runs on by itself and shows its result', async () => {
  let current = saved
  worker.use(
    getSiteStreamImportsGetMockHandler(() => current),
    getSiteStreamImportsStartMockHandler(() => {
      current = processed('running', 0)
      return current
    }),
  )
  const screen = await open()
  await screen.getByRole('button', { name: 'Start import' }).click()
  await expect.element(screen.getByText('Import running. You can leave this page.')).toBeVisible()

  // The server reads on with no request from the page: the page only asks how far it is.
  current = processed('complete', 16)
  await expect.element(screen.getByText('Import complete'), { timeout: 5000 }).toBeVisible()
  await expect.element(screen.getByText('16 orders processed.')).toBeVisible()
  await expectAccessible()
})

test('pauses and resumes a run somebody else started', async () => {
  let current = processed('running', 12)
  worker.use(
    getSiteStreamImportsGetMockHandler(() => current),
    getSiteStreamImportsPauseMockHandler(() => {
      current = processed('paused', 12)
      return current
    }),
    getSiteStreamImportsResumeMockHandler(() => {
      current = processed('running', 12)
      return current
    }),
  )
  const screen = await open()
  await expect.element(screen.getByText('12 orders processed.')).toBeVisible()
  await screen.getByRole('button', { name: 'Pause import' }).click()
  await expect.element(screen.getByText('Import paused')).toBeVisible()
  await screen.getByRole('button', { name: 'Resume import' }).click()
  await expect.element(screen.getByRole('button', { name: 'Pause import' })).toBeVisible()
})

/** The orders stream with the given reading of later changes, if any. */
function reconciled(reconciliation: SiteImportStream['reconciliation'] | undefined) {
  return reconciliation ? { ...orders, reconciliation } : orders
}

test.each([
  [undefined, 'Later changes are not read by themselves. Import again to get them.'],
  [
    { everyMinutes: 5, whileSubscribed: false },
    'Once an import finishes, changes are read again every 5 minutes.',
  ],
  [
    { everyMinutes: 60, whileSubscribed: false },
    'Once an import finishes, changes are read again every hour.',
  ],
  [
    { everyMinutes: 90, whileSubscribed: true },
    'While live events are on, changes are read again every 90 minutes.',
  ],
  [
    { everyMinutes: 120, whileSubscribed: true },
    'While live events are on, changes are read again every 2 hours.',
  ],
])('says how the stream gets later changes: %o', async (reconciliation, text) => {
  worker.use(getSiteStreamImportsGetMockHandler(saved))
  const screen = await open(reconciled(reconciliation))
  await expect.element(screen.getByText(text)).toBeVisible()
})
