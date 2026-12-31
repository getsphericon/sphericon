import { http } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import type {
  SiteAdSpendReading,
  SiteAdSpendReadingSettings,
  SiteSettleAdSpendOverlapInput,
} from '../../../../generated/site-orval/models.ts'
import {
  getSiteAdSpendReadingsGetMockHandler,
  getSiteAdSpendReadingsListSyncRunsMockHandler,
  getSiteAdSpendReadingsSettleOverlapMockHandler,
  getSiteAdSpendReadingsTurnOnMockHandler,
} from '../../../../generated/site-orval/site-ad-spend/site-ad-spend.msw.ts'
import { getSiteAdSpendReadingsSettleOverlapUrl } from '../../../../generated/site-orval/site-ad-spend/site-ad-spend.ts'
import { getSiteConnectionsGetMockHandler } from '../../../../generated/site-orval/site-connections/site-connections.msw.ts'
import { expectAccessible } from '../../../../test/expectAccessible.ts'
import { testId } from '../../../../test/payloads.ts'
import { renderWithRouter } from '../../../../test/renderWithRouter.tsx'
import { connection } from '../../../../test/sendingProviders.ts'
import { settingOf } from '../../../../test/settings.ts'
import { siteRefusal } from '../../../../test/siteRefusal.ts'
import { worker } from '../../../../test/worker.ts'
import { AdSpendReading } from './AdSpendReading.tsx'

const off: SiteAdSpendReading = { reading: null }

function turnedOn(reading: Partial<SiteAdSpendReadingSettings> = {}): SiteAdSpendReading {
  return {
    reading: {
      state: 'following',
      lastReadAt: '2026-01-01T10:00:00Z',
      nextReadAt: '2026-01-02T10:00:00Z',
      error: null,
      overlap: [],
      ...reading,
    },
  }
}

const waitsFor = (accountId: string) =>
  turnedOn({
    state: 'overlap',
    nextReadAt: null,
    overlap: [{ origin: 'file', accountId, campaigns: ['Spring launch'], moreCampaigns: 0 }],
  })

beforeEach(() => {
  worker.use(
    getSiteAdSpendReadingsListSyncRunsMockHandler({
      items: [],
      page: 1,
      pageSize: 10,
      totalItems: 0,
      totalPages: 0,
    }),
    getSiteConnectionsGetMockHandler(connection(45, 'example-ads')),
  )
})

async function open(canManage = true) {
  const { screen } = await openPage(canManage)
  return screen
}

async function openPage(canManage = true) {
  return renderWithRouter(
    <AdSpendReading
      workspaceId="101"
      connectionId={testId(45)}
      adSpend={{ historyDays: 90, permission: 'reports.read' }}
      canManage={canManage}
    />,
  )
}

test('names the right the account needs, and turns the reading on', async () => {
  let current = off
  worker.use(
    getSiteAdSpendReadingsGetMockHandler(() => current),
    getSiteAdSpendReadingsTurnOnMockHandler(() => {
      current = turnedOn({ state: 'history', lastReadAt: null })
      return current
    }),
  )
  const screen = await open()
  await expect.element(screen.getByText('reports.read', { exact: false })).toBeVisible()
  await expectAccessible()

  await screen.getByRole('button', { name: 'Turn on' }).click()

  await expect.element(settingOf(screen, 'State')).toHaveTextContent('The history is being read')
})

test('a read that lacks a right says which one', async () => {
  worker.use(getSiteAdSpendReadingsGetMockHandler(turnedOn({ error: 'permission_denied' })))
  const screen = await open()
  await expect.element(settingOf(screen, 'State')).toMatchTextContent('The last read failed')
  await expect.element(settingOf(screen, 'State')).toMatchTextContent('reports.read')
})

test('says where spend was given before, and replaces it once that is confirmed', async () => {
  let current = turnedOn({
    state: 'overlap',
    lastReadAt: null,
    nextReadAt: null,
    overlap: [{ origin: 'file', accountId: null, campaigns: ['Spring launch'], moreCampaigns: 0 }],
  })
  const inputs: SiteSettleAdSpendOverlapInput[] = []
  worker.use(
    getSiteAdSpendReadingsGetMockHandler(() => current),
    getSiteAdSpendReadingsSettleOverlapMockHandler(async ({ request }) => {
      inputs.push(await request.json())
      current = turnedOn({ state: 'history', lastReadAt: null })
      return current
    }),
  )
  const screen = await open()
  await expect.element(screen.getByRole('alert')).toMatchTextContent('Spring launch')
  await expectAccessible()

  await screen.getByRole('button', { name: 'Replace older spend' }).click()
  const dialog = screen.getByRole('dialog')
  await expect.element(dialog).toMatchTextContent('An entry by hand is deleted whole')
  await expect.element(dialog).toMatchTextContent('what is given there later')
  await dialog.getByRole('button', { name: 'Replace older spend' }).click()

  await expect.element(settingOf(screen, 'State')).toHaveTextContent('The history is being read')
  expect(inputs).toEqual([{ places: [{ origin: 'file', accountId: null }], choice: 'replace' }])
})

// Another Member may settle the places on the screen, and the read then waits for others. The choice names those
// that were shown when its dialog was opened, is refused, and the new ones are shown.
test('a choice for places that no longer wait is refused and shows the ones that do', async () => {
  let current = waitsFor('first')
  const sent: unknown[] = []
  worker.use(
    getSiteAdSpendReadingsGetMockHandler(() => current),
    http.post(
      getSiteAdSpendReadingsSettleOverlapUrl(':workspaceId', ':connectionId'),
      async ({ request }) => {
        sent.push(await request.json())
        return siteRefusal(409)
      },
    ),
  )
  const { screen, queryClient } = await openPage()
  const replace = screen.getByRole('button', { name: 'Replace older spend' })
  const confirmation = screen.getByRole('dialog')
  await replace.click()
  current = waitsFor('second')
  await confirmation.getByRole('button', { name: 'Replace older spend' }).click()
  await expect.element(screen.getByText('Account: second', { exact: false })).toBeVisible()

  await replace.click()
  current = waitsFor('third')
  await queryClient.invalidateQueries()
  await expect.element(screen.getByText('Account: third', { exact: false })).toBeInTheDocument()
  await confirmation.getByRole('button', { name: 'Replace older spend' }).click()

  await expect
    .poll(() => sent)
    .toEqual([
      { places: [{ origin: 'file', accountId: 'first' }], choice: 'replace' },
      { places: [{ origin: 'file', accountId: 'second' }], choice: 'replace' },
    ])
})

test('a member who may not manage it sees the state and no actions', async () => {
  worker.use(getSiteAdSpendReadingsGetMockHandler(turnedOn()))
  const screen = await open(false)
  await expect.element(settingOf(screen, 'State')).toHaveTextContent('On')
  await expect.element(screen.getByRole('button', { name: 'Turn off' })).not.toBeInTheDocument()
})
