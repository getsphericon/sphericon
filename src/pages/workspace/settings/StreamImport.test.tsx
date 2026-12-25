import { beforeEach, expect, test } from 'vitest'

import type {
  SetStreamImportInput,
  SiteImportStream,
  StreamImport as StreamImportRead,
  SyncRun,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteStreamImportsCreatePreviewMockHandler,
  getSiteStreamImportsGetMockHandler,
  getSiteStreamImportsListSyncRunsMockHandler,
  getSiteStreamImportsPauseMockHandler,
  getSiteStreamImportsResumeMockHandler,
  getSiteStreamImportsStartMockHandler,
  getSiteStreamImportsUpdateMockHandler,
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
const customers: SiteImportStream = { ...orders, id: 'customers', reader: 'customers' }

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

async function open(stream = orders, props: { canManage?: boolean; unavailable?: boolean } = {}) {
  const { screen } = await renderWithRouter(
    <StreamImport
      workspaceId="101"
      connectionId={testId(45)}
      stream={stream}
      canManage={props.canManage ?? true}
      unavailable={props.unavailable ?? false}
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

test('offers to resume a failed run', async () => {
  worker.use(getSiteStreamImportsGetMockHandler(processed('failed', 12)))
  const screen = await open()
  await expect.element(screen.getByText(/Import stopped after repeated failures/)).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Resume import' })).toBeEnabled()
})

test('saves a selection of customer fields before the import can start', async () => {
  let current: StreamImportRead = { ...saved, syncMode: '' }
  const inputs: SetStreamImportInput[] = []
  worker.use(
    getSiteStreamImportsGetMockHandler(() => current),
    getSiteStreamImportsCreatePreviewMockHandler({
      fields: [{ key: 'directory.custom.loyalty', example: 'gold' }],
      nextPageToken: '',
    }),
    getSiteStreamImportsUpdateMockHandler(async ({ request }) => {
      const input: SetStreamImportInput = await request.json()
      inputs.push(input)
      current = { ...current, syncMode: input.syncMode, mode: 'manual', fields: input.fields ?? [] }
      return current
    }),
    getSiteStreamImportsStartMockHandler(() => {
      current = {
        ...current,
        state: 'complete',
        progress: { created: 1, updated: 0, skipped: 0, processed: 0 },
      }
      return current
    }),
  )
  const screen = await open(customers)
  const start = screen.getByRole('button', { name: 'Start import' })
  await expect.element(start).toBeDisabled()
  await screen.getByRole('button', { name: 'Preview fields' }).click()
  await expect.element(screen.getByText('gold', { exact: true })).toBeVisible()
  await screen.getByRole('radio', { name: 'Include selected fields' }).click()
  await screen.getByRole('checkbox', { name: 'directory.custom.loyalty' }).click()
  await expectAccessible()
  await screen.getByRole('button', { name: 'Save import settings' }).click()
  await expect
    .poll(() => inputs)
    .toEqual([
      {
        mode: 'manual',
        fields: ['directory.custom.loyalty'],
        syncMode: 'backfill',
        parameters: {},
      },
    ])
  await start.click()
  await expect.element(screen.getByText('Created 1, updated 0, skipped 0.')).toBeVisible()
})

test('an account that cannot import still shows where the run stands', async () => {
  worker.use(getSiteStreamImportsGetMockHandler(processed('paused', 12)))
  const screen = await open(orders, { unavailable: true })
  await expect.element(screen.getByText('This account cannot run this import now.')).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Resume import' })).toBeDisabled()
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

const finished: SyncRun = {
  id: testId(1),
  kind: 'import',
  runState: 'succeeded',
  startedAt: '2026-01-02T10:00:00Z',
  finishedAt: '2026-01-02T10:01:00Z',
  counts: { created: 0, updated: 0, skipped: 0, processed: 16 },
}

test('lists the recent runs to a Member who may only see the import', async () => {
  worker.use(
    getSiteStreamImportsGetMockHandler(processed('complete', 16)),
    getSiteStreamImportsListSyncRunsMockHandler(
      runsPage([
        { ...finished, id: testId(2), kind: 'reconciliation', runState: 'running' },
        finished,
      ]),
    ),
  )
  const screen = await open(orders, { canManage: false })
  const runs = screen.getByRole('table', { name: 'Recent runs' })
  await expect.element(runs.getByText('Later changes')).toBeVisible()
  await expect.element(runs.getByText('Running')).toBeVisible()
  await expect.element(runs.getByText('Succeeded')).toBeVisible()
  await expect.element(runs.getByText('16 orders processed.').first()).toBeVisible()
  await expectAccessible()
})

test.each([
  [
    { id: '1042', reason: 'data_invalid' },
    'Record 1042 was skipped: some of its data is not valid.',
  ],
  [
    { id: '1043', reason: 'record_unreadable' },
    'Record 1043 was skipped: some of its data is missing or cannot be read.',
  ],
  [
    { id: '', reason: 'record_unsupported' },
    'A record without an ID was skipped: it holds something that cannot be imported, such as an amount in points.',
  ],
] as const)('a run names the last record it skipped: %o', async (lastSkipped, text) => {
  worker.use(
    getSiteStreamImportsGetMockHandler(processed('complete', 16)),
    getSiteStreamImportsListSyncRunsMockHandler(
      runsPage([{ ...finished, counts: { ...finished.counts, skipped: 2 }, lastSkipped }]),
    ),
  )
  const screen = await open(orders)
  await expect.element(screen.getByText('16 orders processed. Skipped 2.')).toBeVisible()
  await expect.element(screen.getByText(text)).toBeVisible()
})

test.each([
  [
    { code: 'authorization_rejected', action: 'authorize' },
    'The service rejected the authorization.',
    'Authorize the connection again.',
  ],
  [
    { code: 'records_rejected', action: 'retry' },
    'Some records could not be saved.',
    'Fix the cause, then try again.',
  ],
  [
    { code: 'service_unavailable', action: 'wait' },
    'The service did not answer.',
    'Wait, then try again later.',
  ],
] as const)('a failed run says why and what to do: %o', async (error, why, what) => {
  worker.use(
    getSiteStreamImportsGetMockHandler(processed('failed', 3)),
    getSiteStreamImportsListSyncRunsMockHandler(
      runsPage([{ ...finished, runState: 'failed', error }]),
    ),
  )
  const screen = await open()
  await expect.element(screen.getByText(why)).toBeVisible()
  await expect.element(screen.getByText(what)).toBeVisible()
})

test('a stopped stream says why its run ended', async () => {
  const stopped: SyncRun = {
    id: testId(7),
    kind: 'import',
    runState: 'failed',
    startedAt: '2026-12-01T10:00:00Z',
    finishedAt: '2026-12-01T10:05:00Z',
    counts: processed('paused', 12).progress,
    error: { code: 'stream_unsupported', action: 'wait' },
  }
  worker.use(
    getSiteStreamImportsGetMockHandler(processed('paused', 12)),
    getSiteStreamImportsListSyncRunsMockHandler(runsPage([stopped])),
  )
  const screen = await open(orders, { unavailable: true })
  await expect.element(screen.getByText('Import paused')).toBeVisible()
  await expect.element(screen.getByText('The service no longer offers this stream.')).toBeVisible()
  await expect.element(screen.getByText('Wait, then try again later.')).toBeVisible()
  await expect.element(screen.getByText('12 orders processed.').first()).toBeVisible()
  await expectAccessible()
})
