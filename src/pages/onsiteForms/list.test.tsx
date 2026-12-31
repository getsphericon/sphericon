import { http, HttpResponse } from 'msw'
import { assert, expect, test } from 'vitest'
import { page as browserPage, userEvent } from 'vitest/browser'

import type { SiteOnsiteFormListItem } from '../../generated/site-orval/models.ts'

import '@mantine/charts/styles.css'

import {
  getSiteOnsiteFormsGetMockHandler,
  getSiteOnsiteFormsListMockHandler,
  getSiteOnsiteFormReportsGetMockHandler,
} from '../../generated/site-orval/site-on-site-forms/site-on-site-forms.msw.ts'
import {
  getSiteOnsiteFormsListUrl,
  getSiteOnsiteFormsDeactivateUrl,
  getSiteOnsiteFormsArchiveUrl,
  getSiteOnsiteFormsUnarchiveUrl,
} from '../../generated/site-orval/site-on-site-forms/site-on-site-forms.ts'
import { Route as listRoute } from '../../routes/workspaces/$workspaceId/onsite-forms.tsx'
import { Route as detailRoute } from '../../routes/workspaces/$workspaceId/onsite-forms_/$onsiteFormId/index.tsx'
import { answerOf } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { page } from '../../test/payloads.ts'
import { appShell, renderApp, renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { OnsiteFormDetailPage } from './detail.tsx'
import { OnsiteFormsListPage } from './list.tsx'

const LIST = '/workspaces/101/onsite-forms'
const FORM = {
  id: '200',
  name: 'Newsletter signup',
  format: 'popup',
  purpose: 'capture',
  priority: 'normal',
  activityState: 'active',
  liveVersion: 1,
  draftVersion: 2,
  archivedAt: null,
  revision: 2,
  newContacts: 1,
  views: 2,
  submitRate: 0.5,
} satisfies SiteOnsiteFormListItem

const NEVER_PUBLISHED = {
  ...FORM,
  id: '201',
  name: 'Spring sale',
  activityState: 'inactive',
  liveVersion: null,
  draftVersion: 1,
} satisfies SiteOnsiteFormListItem

test('finds a form and distinguishes its draft from the live version', async () => {
  const searches: Array<string | null> = []
  const formsBySearch = new Map<string | null, SiteOnsiteFormListItem[]>([
    [null, [FORM, NEVER_PUBLISHED]],
    ['no match', []],
  ])
  worker.use(
    ...appShell(),
    http.get<{ workspaceId: string }>(getSiteOnsiteFormsListUrl(':workspaceId'), ({ request }) => {
      const search = new URL(request.url).searchParams.get('search')
      searches.push(search)
      return HttpResponse.json(page(answerOf(formsBySearch, search)))
    }),
    getSiteOnsiteFormsGetMockHandler({ ...FORM, liveSegment: null }),
  )
  await renderWithRouter(<OnsiteFormsListPage />, {
    ...routeMount(listRoute, { workspaceId: '101' }),
    destinations: [{ route: detailRoute, ui: <OnsiteFormDetailPage /> }],
  })

  const form = browserPage.getByRole('row', { name: /Newsletter signup/ })
  await expect.element(form.getByText('Popup')).toBeVisible()
  await expect.element(form.getByText('Active', { exact: true })).toBeVisible()
  await form.getByRole('button', { name: 'Active' }).click()
  await expect
    .element(browserPage.getByText(/^Visitors see its last published version/))
    .toBeVisible()
  const neverPublished = browserPage.getByRole('row', { name: /Spring sale/ })
  await expect.element(neverPublished.getByText('Draft', { exact: true })).toBeVisible()
  await expectAccessible()

  await browserPage.getByPlaceholder('Search by name').fill('no match')
  await expect.poll(() => searches.at(-1)).toBe('no match')
  await expect.element(form).not.toBeInTheDocument()
  await expect.element(browserPage.getByText('No matching records')).toBeVisible()
  await browserPage.getByRole('button', { name: 'Clear filter' }).click()
  await form.getByRole('link', { name: FORM.name }).click()
  // Its page shows the same status beside its name.
  await expect
    .element(browserPage.getByRole('heading', { name: FORM.name, level: 1 }))
    .toBeVisible()
  await expect.element(browserPage.getByRole('button', { name: 'Active' })).toBeVisible()
  await expect.element(browserPage.getByRole('definition').getByText('Popup')).toBeVisible()
})

test('deactivates, archives and restores through the list', async () => {
  const inactive: SiteOnsiteFormListItem = { ...FORM, activityState: 'inactive' }
  const archivedForm: SiteOnsiteFormListItem = { ...inactive, archivedAt: '2026-12-17T12:00:00Z' }
  const formsByArchive = new Map<string | null, SiteOnsiteFormListItem[]>([
    [null, [FORM]],
    ['true', []],
  ])
  worker.use(
    ...appShell(),
    http.get<{ workspaceId: string }>(getSiteOnsiteFormsListUrl(':workspaceId'), ({ request }) => {
      const archived = new URL(request.url).searchParams.get('archived')
      return HttpResponse.json(page(answerOf(formsByArchive, archived)))
    }),
    http.post<{ workspaceId: string; onsiteFormId: string }>(
      getSiteOnsiteFormsDeactivateUrl(':workspaceId', ':onsiteFormId'),
      () => {
        formsByArchive.set(null, [inactive])
        return HttpResponse.json(FORM)
      },
    ),
    http.post<{ workspaceId: string; onsiteFormId: string }>(
      getSiteOnsiteFormsArchiveUrl(':workspaceId', ':onsiteFormId'),
      () => {
        formsByArchive.set(null, [])
        formsByArchive.set('true', [archivedForm])
        return HttpResponse.json(FORM)
      },
    ),
    http.post<{ workspaceId: string; onsiteFormId: string }>(
      getSiteOnsiteFormsUnarchiveUrl(':workspaceId', ':onsiteFormId'),
      () => {
        formsByArchive.set(null, [inactive])
        formsByArchive.set('true', [])
        return HttpResponse.json(FORM)
      },
    ),
  )
  await renderApp(LIST)

  await browserPage.getByRole('button', { name: 'More actions' }).click()
  await browserPage.getByRole('menuitem', { name: 'Deactivate' }).click()
  const deactivate = browserPage.getByRole('dialog', { name: 'Deactivate form' })
  await expect.element(deactivate.getByText('Newsletter signup', { exact: true })).toBeVisible()
  await expect.element(deactivate.getByText(/have one hour/)).toBeVisible()
  await deactivate.getByRole('button', { name: 'Deactivate' }).click()
  await expect.element(browserPage.getByText('Inactive', { exact: true })).toBeVisible()

  await browserPage.getByRole('button', { name: 'More actions' }).click()
  await browserPage.getByRole('menuitem', { name: 'Archive' }).click()
  const archive = browserPage.getByRole('dialog', { name: 'Archive form' })
  await expect.element(archive.getByText('Newsletter signup', { exact: true })).toBeVisible()
  await expect.element(archive.getByText(/stops accepting responses immediately/)).toBeVisible()
  await archive.getByRole('button', { name: 'Archive' }).click()
  await expect.element(browserPage.getByText('No on-site forms yet')).toBeVisible()

  const archived = browserPage.getByRole('button', { name: 'Archived' })
  await archived.click()
  await expect.element(browserPage.getByRole('row', { name: /Newsletter signup/ })).toBeVisible()
  await browserPage.getByRole('button', { name: 'More actions' }).click()
  await browserPage.getByRole('menuitem', { name: 'Restore' }).click()
  await expect.element(browserPage.getByText('On-site form restored')).toBeVisible()
  await archived.click()
  await expect.element(browserPage.getByText('Inactive', { exact: true })).toBeVisible()
})

test('a refused archive leaves the displayed state active', async () => {
  worker.use(
    ...appShell(),
    getSiteOnsiteFormsListMockHandler(page([FORM])),
    http.post<{ workspaceId: string; onsiteFormId: string }>(
      getSiteOnsiteFormsArchiveUrl(':workspaceId', ':onsiteFormId'),
      () => siteRefusal(409, { fields: {}, form: 'This form could not be archived' }),
    ),
  )
  await renderApp(LIST)
  await browserPage.getByRole('button', { name: 'More actions' }).click()
  await browserPage.getByRole('menuitem', { name: 'Archive' }).click()
  await browserPage.getByRole('dialog').getByRole('button', { name: 'Archive' }).click()

  await expect.element(browserPage.getByText('This form could not be archived')).toBeVisible()
  await expect.element(browserPage.getByText('Active', { exact: true })).toBeVisible()
  await expect.element(browserPage.getByText('On-site form archived')).not.toBeInTheDocument()
})

test('opens a form report from the list with its totals and empty days', async () => {
  const reportResponse = getSiteOnsiteFormReportsGetMockHandler({
    versions: [2, 1],
    capturedRevenue: '20.05',
    reportingCurrency: 'USD',
    byDevice: [
      {
        device: 'mobile',
        capturedRevenue: '20.05',
        figures: {
          views: 2,
          closes: 1,
          clicks: 1,
          submits: 1,
          newContacts: 1,
          submitRate: 0.5,
          emailConfirmations: 1,
          spam: 3,
        },
      },
    ],
    totals: {
      views: 2,
      closes: 1,
      clicks: 1,
      submits: 1,
      newContacts: 1,
      submitRate: 0.5,
      emailConfirmations: 1,
      spam: 3,
    },
    daily: [
      {
        day: '2026-12-16',
        capturedRevenue: '0.00',
        views: 0,
        closes: 0,
        clicks: 0,
        submits: 0,
        newContacts: 0,
        submitRate: null,
        emailConfirmations: 0,
        spam: 0,
      },
      {
        day: '2026-12-17',
        capturedRevenue: '20.05',
        views: 2,
        closes: 1,
        clicks: 1,
        submits: 1,
        newContacts: 1,
        submitRate: 0.5,
        emailConfirmations: 0,
        spam: 0,
      },
      {
        day: '2026-12-18',
        capturedRevenue: '0.00',
        views: 0,
        closes: 0,
        clicks: 0,
        submits: 0,
        newContacts: 0,
        submitRate: null,
        emailConfirmations: 1,
        spam: 3,
      },
    ],
  })
  worker.use(
    ...appShell(),
    getSiteOnsiteFormsListMockHandler(page([FORM])),
    getSiteOnsiteFormsGetMockHandler({ ...FORM, liveSegment: null }),
    reportResponse,
  )
  await renderApp(LIST)
  const row = browserPage.getByRole('row', { name: /Newsletter signup/ })
  await expect.element(row.getByRole('cell', { name: '1', exact: true })).toBeVisible()
  await expect.element(row.getByRole('cell', { name: '50%' })).toBeVisible()
  await row.getByRole('button', { name: 'More actions' }).click()
  await browserPage.getByRole('menuitem', { name: 'View report' }).click()
  const report = browserPage.getByRole('dialog', { name: 'Newsletter signup report' })
  await expect
    .element(report.getByRole('article', { name: 'Views' }).getByText('2', { exact: true }))
    .toBeVisible()
  await expect
    .element(report.getByRole('article', { name: 'New Contacts' }).getByText('1', { exact: true }))
    .toBeVisible()
  await expect
    .element(report.getByRole('article', { name: 'Submit rate' }).getByText('50%'))
    .toBeVisible()
  await expect
    .element(report.getByRole('article', { name: 'Closes' }).getByText('1', { exact: true }))
    .toBeVisible()
  await expect
    .element(
      report.getByRole('article', { name: 'Email Confirmations' }).getByText('1', { exact: true }),
    )
    .toBeVisible()
  await expect
    .element(report.getByRole('article', { name: 'URL clicks' }).getByText('1', { exact: true }))
    .toBeVisible()
  await expect
    .element(report.getByRole('article', { name: 'Spam' }).getByText('3', { exact: true }))
    .toBeVisible()
  await expect.element(report.getByRole('figure', { name: 'What visitors did' })).toBeVisible()
  await expect.element(report.getByRole('figure', { name: 'What came of it' })).toBeVisible()
  await expect
    .element(report.getByRole('article', { name: 'Captured revenue' }).getByText('$20.05'))
    .toBeVisible()
  await expect
    .element(report.getByRole('row', { name: /Mobile/ }).getByText('$20.05'))
    .toBeVisible()
  const versions = report.getByRole('combobox', { name: 'Version' })
  await expect.element(versions).toHaveValue('All versions')
  await versions.click()
  await browserPage.getByRole('option', { name: '1', exact: true }).click()
  await expect.element(versions).toHaveValue('1')
  await report.getByText('Daily counts').click()
  const daily = report.getByRole('table', { name: 'Daily counts' })
  const spamColumn = daily.getByRole('columnheader', { name: 'Spam' }).element()
  assert(spamColumn instanceof HTMLTableCellElement)
  const clickColumn = daily.getByRole('columnheader', { name: 'URL clicks' }).element()
  assert(clickColumn instanceof HTMLTableCellElement)
  const confirmationColumn = daily
    .getByRole('columnheader', { name: 'Email Confirmations' })
    .element()
  assert(confirmationColumn instanceof HTMLTableCellElement)
  const confirmationIndex = confirmationColumn.cellIndex - 1
  const submitDay = report.getByRole('row').filter({ hasText: '12/17/2026' })
  await expect
    .element(submitDay.getByRole('cell').nth(clickColumn.cellIndex - 1))
    .toHaveTextContent('1')
  await expect.element(submitDay.getByRole('cell').nth(confirmationIndex)).toHaveTextContent('0')
  await expect.element(daily.getByText('Email Confirmations', { exact: true })).toBeVisible()
  const confirmedDay = report.getByRole('row').filter({ hasText: '12/18/2026' })
  await expect
    .element(confirmedDay.getByRole('cell').nth(spamColumn.cellIndex - 1))
    .toHaveTextContent('3')
  await expect.element(confirmedDay.getByRole('cell').nth(confirmationIndex)).toHaveTextContent('1')
  const emptyDay = report.getByRole('row').filter({ hasText: '12/16/2026' })
  await expect.element(emptyDay.getByText('Unavailable')).toBeVisible()
  await expect.element(emptyDay.getByRole('cell').nth(confirmationIndex)).toHaveTextContent('0')
  const zeroes = emptyDay.getByRole('cell', { name: '0', exact: true })
  await expect.element(zeroes.nth(0)).toBeVisible()
  await expect.element(zeroes.nth(1)).toBeVisible()
  await expectAccessible()
  await userEvent.keyboard('{Escape}')
  await row.getByRole('link', { name: FORM.name }).click()
  const detailReport = browserPage.getByRole('region', { name: 'Newsletter signup report' })
  await expect.element(detailReport.getByRole('article', { name: 'Submit rate' })).toBeVisible()
  await expect.element(detailReport.getByRole('figure', { name: 'Submit rate' })).toBeVisible()
})

const BANNER = {
  ...FORM,
  id: '202',
  name: 'Sale announcement',
  format: 'bar',
  purpose: 'notice',
  priority: 'high',
} satisfies SiteOnsiteFormListItem

test('tells banners from forms, and asks the server to filter and order over every page', async () => {
  await browserPage.viewport(1280, 900)
  const queries: URLSearchParams[] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteOnsiteFormsListUrl(':workspaceId'), ({ request }) => {
      queries.push(new URL(request.url).searchParams)
      return HttpResponse.json(page([FORM, BANNER]))
    }),
  )
  await renderWithRouter(<OnsiteFormsListPage />, {
    ...routeMount(listRoute, { workspaceId: '101' }),
  })

  const banner = browserPage.getByRole('row', { name: /Sale announcement/ })
  await expect.element(banner.getByRole('cell', { name: 'Banner' })).toBeVisible()
  await expect.element(banner.getByRole('cell', { name: 'High' })).toBeVisible()
  // A banner takes no submit, so it has no submit rate and no new Contacts.
  await expect.element(banner.getByRole('cell', { name: '-', exact: true }).nth(1)).toBeVisible()
  await expectAccessible()

  await browserPage.getByRole('button', { name: 'On-site priority' }).click()
  await expect.poll(() => queries.at(-1)?.get('sort')).toBe('priority')
  expect(queries.at(-1)?.get('direction')).toBeNull()

  await browserPage.getByRole('button', { name: 'Type', exact: true }).click()
  await browserPage.getByRole('checkbox', { name: 'Banner' }).click()
  await expect.poll(() => queries.at(-1)?.getAll('purpose')).toEqual(['notice'])
})
