import type { AnyRouter, RouterHistory } from '@tanstack/react-router'
import { http } from 'msw'
import { beforeEach, expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'
import type { Locator } from 'vitest/browser'

import type { SiteAdSpendFile, SiteAdSpendResource } from '../../../generated/site-orval/models.ts'
import {
  getSiteAdSpendEntriesGetMockHandler,
  getSiteAdSpendEntriesPreviewMockHandler,
  getSiteAdSpendListMockHandler,
  getSiteAdSpendLoadFileMockHandler,
  getSiteAdSpendPreviewFileMockHandler,
} from '../../../generated/site-orval/site-ad-spend/site-ad-spend.msw.ts'
import { getSiteAdSpendEntriesUpdateUrl } from '../../../generated/site-orval/site-ad-spend/site-ad-spend.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as adSpendRoute } from '../../../routes/workspaces/$workspaceId/analytics/ad-spend.tsx'
import { Route as entryRoute } from '../../../routes/workspaces/$workspaceId/analytics/ad-spend/entries/$entryId.tsx'
import { Route as importRoute } from '../../../routes/workspaces/$workspaceId/analytics/ad-spend/import.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { page, workspace } from '../../../test/payloads.ts'
import { idle } from '../../../test/queryClients.ts'
import { recording, requestTarget } from '../../../test/recording.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { requestGate } from '../../../test/requestGate.ts'
import { routeMount } from '../../../test/routeMount.ts'
import { siteRefusal } from '../../../test/siteRefusal.ts'
import { worker } from '../../../test/worker.ts'
import { AdSpendEntryModal } from './EntryModal.tsx'
import { AdSpendFileModal } from './FileModal.tsx'
import { AdSpendPage } from './list.tsx'

const LIST = '/workspaces/101/analytics/ad-spend'

const ENTERED: SiteAdSpendResource = {
  id: '1',
  origin: 'manual',
  accountId: null,
  campaignId: null,
  campaignName: 'Spring sale',
  day: '2026-03-01',
  currency: 'USD',
  spend: '33.34',
  impressions: null,
  clicks: null,
  entryId: '7',
}

const HOLDS: SiteAdSpendFile = {
  rightRows: 2,
  wrongRows: 1,
  wrong: [{ line: 3, reason: 'Cost: not a number' }],
  firstDay: '2026-03-01',
  lastDay: '2026-03-02',
  totals: [{ currency: 'USD', spend: '21.50' }],
  ignoredColumns: ['CTR'],
  elsewhere: [{ origin: 'api', accountId: null, campaigns: ['Brand'], moreCampaigns: 2 }],
}

beforeEach(() => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['ad_spend:manage'] })]),
    getSiteAdSpendListMockHandler(page([ENTERED])),
    getSiteAdSpendEntriesPreviewMockHandler({ elsewhere: [] }),
  )
})

async function renderAdSpend(path = LIST) {
  return renderWithRouter(<AdSpendPage />, {
    ...routeMount(adSpendRoute, { workspaceId: '101' }),
    initialPath: path,
    destinations: [
      { route: importRoute, ui: <AdSpendFileModal /> },
      { route: entryRoute, ui: <AdSpendEntryModal /> },
    ],
  })
}

// A day of an entry opens the whole entry; a refused correction stays in the form to be mended.
test('corrects an entry opened from one of its days', async () => {
  const sent: unknown[] = []
  worker.use(
    getSiteAdSpendEntriesGetMockHandler({
      id: '7',
      campaignName: 'Spring sale',
      campaignId: '',
      firstDay: '2026-03-01',
      lastDay: '2026-03-03',
      currency: 'USD',
      spend: '100.00',
    }),
    http.put(
      getSiteAdSpendEntriesUpdateUrl(':workspaceId', ':entryId'),
      () => siteRefusal(400, { fields: { spend: 'too many decimals' } }),
      { once: true },
    ),
    http.put(getSiteAdSpendEntriesUpdateUrl(':workspaceId', ':entryId'), recording(sent)),
  )
  const { screen, router } = await renderAdSpend()

  await screen.getByRole('link', { name: 'Spring sale' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Edit spend' })
  const spend = dialog.getByRole('textbox', { name: 'Amount spent' })
  await expect.element(spend).toHaveValue('100.00')
  await expectAccessible()
  await spend.fill('120.505')
  await dialog.getByRole('button', { name: 'Save' }).click()
  await expect.element(spend).toHaveAccessibleDescription(/too many decimals/)

  await spend.fill('120.50')
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => router.state.location.pathname).toBe(LIST)
  expect(sent).toEqual([
    {
      campaignName: 'Spring sale',
      campaignId: '',
      firstDay: '2026-03-01',
      lastDay: '2026-03-03',
      currency: 'USD',
      spend: '120.50',
    },
  ])
})

// Spend of the campaign held elsewhere on the same days is told before the entry is saved, and the
// person saves it all the same.
test('warns that the campaign has spend elsewhere before it saves an entry', async () => {
  const sent: unknown[] = []
  worker.use(
    getSiteAdSpendEntriesGetMockHandler({
      id: '7',
      campaignName: 'Spring sale',
      campaignId: '',
      firstDay: '2026-03-01',
      lastDay: '2026-03-03',
      currency: 'USD',
      spend: '100.00',
    }),
    getSiteAdSpendEntriesPreviewMockHandler({
      elsewhere: [
        { origin: 'connection', accountId: '9', campaigns: ['Spring sale'], moreCampaigns: 0 },
        { origin: 'file', accountId: '123', campaigns: ['Spring sale'], moreCampaigns: 0 },
      ],
    }),
    http.put(getSiteAdSpendEntriesUpdateUrl(':workspaceId', ':entryId'), recording(sent)),
  )
  const { screen, router } = await renderAdSpend(`${LIST}/entries/7`)
  const dialog = screen.getByRole('dialog', { name: 'Edit spend' })
  await dialog.getByRole('textbox', { name: 'Amount spent' }).fill('90')
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect.element(dialog.getByText('File, Account: 123: Spring sale')).toBeVisible()
  await expect
    .element(dialog.getByText('A connection may also replace yours', { exact: false }))
    .toBeVisible()
  expect(sent).toEqual([])
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Save anyway' }).click()

  await expect.poll(() => router.state.location.pathname).toBe(LIST)
  expect(sent).toMatchObject([{ spend: '90' }])
})

test('without ad_spend:manage the list only shows, with the ID beside the name', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: [] })]),
    getSiteAdSpendListMockHandler(page([{ ...ENTERED, campaignId: '17' }])),
  )
  const { screen } = await renderAdSpend()

  await expect
    .element(screen.getByRole('cell', { name: 'Spring sale Campaign ID: 17' }))
    .toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Spring sale' })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Add spend' })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('checkbox')).not.toBeInTheDocument()
})

// Leaving the window while the entry is still previewed asks about the changes and saves nothing, also
// when the preview answers before the person does.
test.each<[string, (dialog: Locator, router: AnyRouter) => Promise<void> | void]>([
  ['closed', async (dialog) => dialog.getByRole('button', { name: 'Close' }).click()],
  [
    'left',
    (_, router) => {
      const history: RouterHistory = router.history
      history.push(LIST)
    },
  ],
])('saves no entry whose window was %s during its preview', async (_, leave) => {
  const gate = requestGate()
  const sent: unknown[] = []
  worker.use(
    getSiteAdSpendEntriesGetMockHandler({
      id: '7',
      campaignName: 'Spring sale',
      campaignId: '',
      firstDay: '2026-03-01',
      lastDay: '2026-03-03',
      currency: 'USD',
      spend: '100.00',
    }),
    getSiteAdSpendEntriesPreviewMockHandler(async () => {
      await gate.hold()
      return { elsewhere: [] }
    }),
    http.put(getSiteAdSpendEntriesUpdateUrl(':workspaceId', ':entryId'), recording(sent)),
  )
  const { screen, router } = await renderAdSpend(`${LIST}/entries/7`)
  const dialog = screen.getByRole('dialog', { name: 'Edit spend' })
  await dialog.getByRole('textbox', { name: 'Amount spent' }).fill('90')
  await dialog.getByRole('button', { name: 'Save' }).click()
  await gate.received

  await leave(dialog, router)
  const question = screen.getByRole('dialog', { name: 'Leave without saving?' })
  await expect.element(question).toBeVisible()
  gate.release()
  await idle()
  await question.getByRole('button', { name: 'Leave' }).click()

  await expect.poll(() => router.state.location.pathname).toBe(LIST)
  await idle()
  expect(sent).toEqual([])
})

// A preview keeps nothing, so closing during it still asks about the chosen file.
test('asks before it closes a file that is being checked', async () => {
  const gate = requestGate()
  worker.use(
    getSiteAdSpendPreviewFileMockHandler(async () => {
      await gate.hold()
      return HOLDS
    }),
  )
  const { screen } = await renderAdSpend(`${LIST}/import`)
  const dialog = screen.getByRole('dialog', { name: 'Import ad spend' })
  await expect.element(dialog.getByRole('button', { name: 'Check file' })).toBeVisible()
  const file = new File(['day,campaign,currency,cost\n'], 'spend.csv', { type: 'text/csv' })
  const input = document.querySelector<HTMLInputElement>('input[type="file"]')
  await userEvent.upload(input ?? document.body, file)
  await dialog.getByRole('button', { name: 'Check file' }).click()
  await gate.received

  await dialog.getByRole('button', { name: 'Close' }).click()

  await expect.element(screen.getByRole('dialog', { name: 'Leave without saving?' })).toBeVisible()
  gate.release()
})

// A filter of origin that matches nothing offers to clear it, not to add the first spend.
test('clears a filter of origin that matches nothing', async () => {
  worker.use(getSiteAdSpendListMockHandler(page([])))
  const { screen, router } = await renderAdSpend(`${LIST}?origin=%5B%22file%22%5D`)

  await screen.getByRole('button', { name: 'Clear filter', exact: true }).click()

  await expect.poll(() => router.state.location.search).toEqual({})
})

// The file is read first, and its right rows are added only once the person has seen the wrong ones.
test('adds the right rows of a file after it says which are wrong', async () => {
  const requests: string[] = []
  worker.use(
    getSiteAdSpendPreviewFileMockHandler(({ request }) => {
      requests.push(requestTarget(request))
      return HOLDS
    }),
    getSiteAdSpendLoadFileMockHandler(({ request }) => {
      requests.push(requestTarget(request))
      return HOLDS
    }),
  )
  const { screen, router } = await renderAdSpend(`${LIST}/import`)
  const dialog = screen.getByRole('dialog', { name: 'Import ad spend' })
  await expect.element(dialog.getByRole('button', { name: 'Check file' })).toBeVisible()
  const file = new File(['day,campaign,currency,cost\n'], 'spend.csv', { type: 'text/csv' })
  // Mantine's FileInput is a button over a hidden file input, which takes the file.
  const input = document.querySelector<HTMLInputElement>('input[type="file"]')
  await userEvent.upload(input ?? document.body, file)
  await dialog.getByRole('button', { name: 'Check file' }).click()

  await expect.element(dialog.getByRole('row', { name: '3 Cost: not a number' })).toBeVisible()
  await expect.element(dialog.getByText('API, no account: Brand and 2 more')).toBeVisible()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Add 2 rows' }).click()

  await expect.poll(() => router.state.location.pathname).toBe(LIST)
  const query = '?dateFormat=yyyy-mm-dd&decimalSeparator=point'
  expect(requests).toEqual([
    `POST /ui/workspaces/101/ad-spend/preview-file${query}`,
    `POST /ui/workspaces/101/ad-spend/load-file${query}`,
  ])
})
