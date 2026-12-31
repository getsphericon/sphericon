import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import type {
  SiteBulkTagInput,
  SiteContactErasure,
  SiteContactsTagInput,
  SiteStartContactErasureInput,
} from '../../generated/site-orval/models.ts'
import { getSiteContactImportsGetUrl } from '../../generated/site-orval/site-contact-imports/site-contact-imports.ts'
import {
  getSiteContactErasuresListMockHandler,
  getSiteContactsListMockHandler,
} from '../../generated/site-orval/site-contacts/site-contacts.msw.ts'
import {
  getSiteContactErasuresCreateUrl,
  getSiteContactErasuresListUrl,
  getSiteContactErasuresStopUrl,
  getSiteContactsListUrl,
} from '../../generated/site-orval/site-contacts/site-contacts.ts'
import { getSiteTagsListMockHandler } from '../../generated/site-orval/site-tags/site-tags.msw.ts'
import {
  getSiteBulkTagApplicationsCreateUrl,
  getSiteBulkTagRemovalsCreateUrl,
  getSiteContactTagCountsListUrl,
  getSiteTagRemovalsCreateUrl,
} from '../../generated/site-orval/site-tags/site-tags.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as contactsRoute } from '../../routes/workspaces/$workspaceId/contacts.tsx'
import { Route as importPageRoute } from '../../routes/workspaces/$workspaceId/contacts_/imports/$importId.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  contactImport,
  page,
  TIMESTAMPS,
  testId,
  workspace,
  NO_CHANNEL_STATES,
  NO_CONTACT_FIELDS,
} from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { serveRemoteImage } from '../../test/remoteImage.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { startOfDay } from '../../utils/datetime.ts'
import { ContactImportPage } from './importPage.tsx'
import { ContactsListPage } from './list.tsx'

const LIST_ROUTE = routeMount(contactsRoute, { workspaceId: '101' })

// The Workspace as its Owner sees it, who may export its contacts and import them.
beforeEach(() => {
  worker.use(
    getSiteWorkspacesListMockHandler([
      workspace({ permissions: ['contacts:export', 'contacts:import'] }),
    ]),
  )
})

const ALICE = {
  ...NO_CONTACT_FIELDS,
  ...NO_CHANNEL_STATES,
  id: testId(1),
  email: 'alice@example.com',
  firstName: 'Alice',
  lastName: 'Smith',
  tags: [],
  revision: 1,
  ...TIMESTAMPS,
}

const BOB = {
  ...NO_CONTACT_FIELDS,
  ...NO_CHANNEL_STATES,
  id: testId(2),
  email: 'bob@example.com',
  tags: [],
  revision: 1,
  ...TIMESTAMPS,
}

const PHOTO = 'https://pixel.test/alice.gif'

test('asks for a photo only after its click, which leaves the row closed', async () => {
  const requests = serveRemoteImage(PHOTO)
  worker.use(getSiteContactsListMockHandler(page([{ ...ALICE, avatar: PHOTO }, BOB])))

  const { screen, router } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)

  const show = screen.getByRole('button', { name: 'AS Show the photo from pixel.test' })
  await expect.element(show).toBeVisible()
  await expect.element(screen.getByRole('img', { name: 'Alice Smith' })).not.toBeInTheDocument()
  expect(requests).toEqual([])

  await show.click()

  await expect
    .element(screen.getByRole('img', { name: 'Alice Smith' }))
    .toHaveAttribute('src', PHOTO)
  await expect.poll(() => requests).toEqual([PHOTO])
  expect(router.state.location.pathname).toBe(LIST_ROUTE.initialPath)
})

// The import's job adds Contacts after the write that started it, so the list read before is old.
test('the list left for a finished import shows the imported Contacts on return', async () => {
  let contacts: (typeof BOB)[] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteContactsListUrl(':workspaceId'), () =>
      HttpResponse.json(page(contacts)),
    ),
    http.get<{ workspaceId: string; importId: string }>(
      getSiteContactImportsGetUrl(':workspaceId', ':importId'),
      () => HttpResponse.json(contactImport({ progressState: 'done' })),
    ),
  )
  const { screen, router } = await renderWithRouter(<ContactsListPage />, {
    ...LIST_ROUTE,
    destinations: [{ route: importPageRoute, ui: <ContactImportPage /> }],
  })
  await expect.element(screen.getByText('No contacts yet')).toBeVisible()

  await router.navigate({
    to: importPageRoute.to,
    params: { workspaceId: '101', importId: testId(7) },
  })
  await expect.element(screen.getByText('Done', { exact: true })).toBeVisible()
  contacts = [BOB]
  await router.navigate({ to: contactsRoute.to, params: { workspaceId: '101' } })

  await expect.element(screen.getByText('bob@example.com')).toBeVisible()
})

test('typing in the search field puts the text in the URL search', async () => {
  worker.use(getSiteContactsListMockHandler(page([ALICE, BOB])))

  const { screen, router } = await renderWithRouter(
    <ContactsListPage />,
    withSearch(LIST_ROUTE, { tags: JSON.stringify(['vip']), page: '3' }),
  )
  // Typing waits for the page to settle: on a busy CI runner a search typed the moment the test
  // router rendered was lost twice, for a reason not found.
  await expect.element(screen.getByText('bob@example.com')).toBeInTheDocument()
  await screen.getByRole('textbox', { name: 'Search by name or email' }).fill('bob')

  // The search joins the Tags, back to the first page, in place of the entry it was typed on.
  await expect.poll(() => router.state.location.search).toEqual({ search: 'bob', tags: ['vip'] })
  const canReturnToPreviousPage = router.history.canGoBack()
  expect(canReturnToPreviousPage).toBe(false)
})

test('picking another day moves the date filter in the URL search, and clearing the chip drops it', async () => {
  worker.use(getSiteContactsListMockHandler(page([ALICE])))

  const { screen, router } = await renderWithRouter(
    <ContactsListPage />,
    withSearch(LIST_ROUTE, { createdAfter: startOfDay('2026-03-01') }),
  )
  await screen.getByRole('button', { name: /^Created since/ }).click()
  await screen.getByRole('button', { name: '12 March 2026' }).click()

  await expect
    .poll(() => router.state.location.search)
    .toEqual({ createdAfter: startOfDay('2026-03-12') })
  await expect
    .element(screen.getByRole('button', { name: '12 March 2026' }))
    .not.toBeInTheDocument()

  await screen.getByRole('button', { name: 'Clear filter', exact: true }).click()
  await expect.poll(() => router.state.location.search).toEqual({})
})

// The bar offers what the member may do only.
test('Export CSV and Erase are not offered without their permissions', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: [] })]),
    getSiteContactsListMockHandler(page([BOB])),
  )

  const { screen } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)

  await expect.element(screen.getByText('bob@example.com')).toBeInTheDocument()
  await screen.getByRole('checkbox', { name: 'Select all rows on the page' }).click()
  await expect.element(screen.getByRole('button', { name: 'Add tag' })).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Export CSV' })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Erase' })).not.toBeInTheDocument()
})

test('the Channel chip filters by any of several states, on any Channel or on the one picked', async () => {
  const requested: Record<string, string[]>[] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteContactsListUrl(':workspaceId'), ({ request }) => {
      const query = new URL(request.url).searchParams
      requested.push({ channel: query.getAll('channel'), states: query.getAll('channelState') })
      return HttpResponse.json(page([]))
    }),
  )
  const { screen, router } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)

  await screen.getByRole('button', { name: 'Channel', exact: true }).click()
  await screen.getByRole('checkbox', { name: 'Opted out' }).click()
  await screen.getByRole('checkbox', { name: 'Suppressed' }).click()

  await expect
    .poll(() => router.state.location.search)
    .toEqual({ channelState: ['opted_out', 'suppressed'] })
  await expect
    .poll(() => requested.at(-1))
    .toEqual({ channel: [], states: ['opted_out', 'suppressed'] })
  await expect
    .element(screen.getByText('Any channel: Opted out, Suppressed', { exact: true }))
    .toBeVisible()

  await screen.getByRole('combobox', { name: 'Channel' }).click()
  await screen.getByRole('option', { name: 'SMS' }).click()

  await expect
    .poll(() => router.state.location.search)
    .toEqual({ channel: 'sms', channelState: ['opted_out', 'suppressed'] })
  await expect
    .poll(() => requested.at(-1))
    .toEqual({ channel: ['sms'], states: ['opted_out', 'suppressed'] })
  // A filter that matches nothing offers to clear it, not to add a contact.
  await expect.element(screen.getByText('No matching records')).toBeVisible()
  await expectAccessible()
})

test('unticking a row ends Select all, and a page that is the whole list does not offer it', async () => {
  let total = 12
  worker.use(
    http.get<{ workspaceId: string }>(getSiteContactsListUrl(':workspaceId'), () =>
      HttpResponse.json(page([ALICE, BOB], total)),
    ),
  )
  const { screen } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)
  const bar = screen.getByRole('group', { name: 'Actions on the selected contacts' })
  const bob = screen
    .getByRole('row', { name: /bob@example\.com/ })
    .getByRole('checkbox', { name: 'Select row' })

  await screen.getByRole('checkbox', { name: 'Select all rows on the page' }).click()
  await bar.getByRole('button', { name: 'Select all 12' }).click()
  await expect.element(bar.getByText('12 selected')).toBeVisible()
  await bob.click()
  await expect.element(bar.getByText('1 selected', { exact: true })).toBeVisible()

  total = 2
  await screen.getByRole('button', { name: 'Refresh' }).click()
  await bob.click()
  await expect.element(bar.getByText('2 selected', { exact: true })).toBeVisible()
  await expect.element(bar.getByRole('button', { name: /^Select all/ })).not.toBeInTheDocument()
})

test('Remove tag lists the Tags of the selected Contacts with how many have each', async () => {
  const sent: SiteContactsTagInput[] = []
  worker.use(
    getSiteContactsListMockHandler(
      page([
        { ...ALICE, tags: ['vip', 'webinar'] },
        { ...BOB, tags: ['vip'] },
      ]),
    ),
    http.post(getSiteTagRemovalsCreateUrl(':workspaceId'), recording(sent)),
  )
  const { screen } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)

  await screen.getByRole('checkbox', { name: 'Select all rows on the page' }).click()
  await screen.getByRole('button', { name: 'Remove tag' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'vip 2 of 2' })).toBeVisible()
  await screen.getByRole('menuitem', { name: 'webinar 1 of 2' }).click()

  await expect.element(screen.getByText('Tag removed')).toBeVisible()
  expect(sent).toEqual([{ name: 'webinar', contactIds: [testId(1), testId(2)] }])
})

// The list's twelve Contacts carrying a Tag of the filter, two of them on the page, all selected.
async function selectAllTwelve() {
  worker.use(getSiteContactsListMockHandler(page([ALICE, BOB], 12)))
  const { screen } = await renderWithRouter(
    <ContactsListPage />,
    withSearch(LIST_ROUTE, { tags: JSON.stringify(['vip']) }),
  )
  await screen.getByRole('checkbox', { name: 'Select all rows on the page' }).click()
  const bar = screen.getByRole('group', { name: 'Actions on the selected contacts' })
  await bar.getByRole('button', { name: 'Select all 12' }).click()
  return { screen, bar }
}

// The bulk requests as they were sent to the URL, each with its query, answered with the count.
function serveBulkTag(url: string, count: number) {
  const sent: { query: Record<string, string>; body: SiteBulkTagInput }[] = []
  worker.use(
    http.post<{ workspaceId: string }, SiteBulkTagInput>(url, async ({ request }) => {
      const query = Object.fromEntries(new URL(request.url).searchParams)
      sent.push({ query, body: await request.json() })
      return HttpResponse.json({ count })
    }),
  )
  return sent
}

test('Add tag of Select all says how many it reaches and sends the filter of the list', async () => {
  const sent = serveBulkTag(getSiteBulkTagApplicationsCreateUrl(':workspaceId'), 12)
  worker.use(getSiteTagsListMockHandler(page([])))
  const { screen, bar } = await selectAllTwelve()

  await bar.getByRole('button', { name: 'Add tag' }).click()
  await expect
    .element(screen.getByText('This adds the tag to 12 contacts in the background'))
    .toBeVisible()
  await expectAccessible()
  await screen.getByRole('combobox', { name: 'Tag' }).fill('win-back')
  await screen.getByRole('button', { name: 'Add', exact: true }).click()

  await expect
    .element(screen.getByText('Adding the tag to 12 contacts in the background'))
    .toBeVisible()
  await expect.element(bar).not.toBeInTheDocument()
  expect(sent).toEqual([{ query: { tags: 'vip' }, body: { name: 'win-back' } }])
})

test('Remove tag of Select all lists the Tags of everything the filter matches', async () => {
  const sent = serveBulkTag(getSiteBulkTagRemovalsCreateUrl(':workspaceId'), 5)
  const counted: Record<string, string>[] = []
  worker.use(
    http.get<{ workspaceId: string }>(
      getSiteContactTagCountsListUrl(':workspaceId'),
      ({ request }) => {
        counted.push(Object.fromEntries(new URL(request.url).searchParams))
        return HttpResponse.json(
          page(
            [
              { name: 'vip', count: 12 },
              { name: 'webinar', count: 5 },
            ],
            3,
          ),
        )
      },
    ),
  )
  const { screen, bar } = await selectAllTwelve()

  await bar.getByRole('button', { name: 'Remove tag' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'vip 12 of 12' })).toBeVisible()
  await expect.element(screen.getByText(/^Showing the 2 most common tags/)).toBeVisible()
  await screen.getByRole('menuitem', { name: 'webinar 5 of 12' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Remove tag' })
  await expect
    .element(dialog.getByText(/^This removes the tag from 5 contacts in the background/))
    .toBeVisible()
  await expect.element(dialog.getByText('webinar')).toBeVisible()
  expect(sent).toEqual([])
  await dialog.getByRole('button', { name: 'Remove tag' }).click()

  await expect
    .element(screen.getByText('Removing the tag from 5 contacts in the background'))
    .toBeVisible()
  await expect.element(bar).not.toBeInTheDocument()
  expect(counted[0]).toEqual({ tags: 'vip', pageSize: '100' })
  expect(sent).toEqual([{ query: { tags: 'vip' }, body: { name: 'webinar' } }])
})

test.each([
  { change: 'another page', search: { page: 2 } },
  { change: 'a filter', search: { country: ['FR'] } },
  { change: 'the text search', search: { search: 'bob' } },
  { change: 'the order', search: { sort: 'email' as const } },
])('$change clears the selection', async ({ search }) => {
  worker.use(getSiteContactsListMockHandler(page([ALICE, BOB])))
  const { screen, router } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)
  const bar = screen.getByRole('group', { name: 'Actions on the selected contacts' })

  await screen
    .getByRole('row', { name: /bob@example\.com/ })
    .getByRole('checkbox', { name: 'Select row' })
    .click()
  await expect.element(bar.getByText('1 selected')).toBeVisible()
  await router.navigate({ to: '.', search })

  await expect.element(bar).not.toBeInTheDocument()
})

test('Erase starts the erasure of the Contacts ticked, whose progress shows over the list until it is stopped', async () => {
  const sent: SiteStartContactErasureInput[] = []
  const stopped: string[] = []
  const running: SiteContactErasure = {
    id: testId(9),
    progressState: 'running',
    total: 1,
    erased: 0,
    kept: 0,
  }
  let erasures: SiteContactErasure[] = []
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['contacts:erase'] })]),
    getSiteContactsListMockHandler(page([ALICE, BOB])),
    http.get<{ workspaceId: string }>(getSiteContactErasuresListUrl(':workspaceId'), () =>
      HttpResponse.json(page(erasures)),
    ),
    http.post(
      getSiteContactErasuresCreateUrl(':workspaceId'),
      recording(sent, () => {
        erasures = [running]
        return HttpResponse.json({ count: 1, erasure: running })
      }),
    ),
    http.post<{ workspaceId: string; erasureId: string }>(
      getSiteContactErasuresStopUrl(':workspaceId', ':erasureId'),
      ({ params }) => {
        stopped.push(params.erasureId)
        erasures = [{ ...running, progressState: 'stopped', kept: 1 }]
        return HttpResponse.json(erasures[0])
      },
    ),
  )
  const { screen } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)

  await screen
    .getByRole('row', { name: /bob@example\.com/ })
    .getByRole('checkbox', { name: 'Select row' })
    .click()
  const bar = screen.getByRole('group', { name: 'Actions on the selected contacts' })
  await bar.getByRole('button', { name: 'Erase' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Erase the selected contacts' })
  const start = dialog.getByRole('button', { name: 'Start erasure' })
  await expect.element(start).toBeDisabled()
  await expectAccessible()
  await dialog.getByRole('textbox', { name: 'Contact count' }).fill('1')
  await start.click()

  await expect.element(screen.getByText(/^Erasure running/)).toBeVisible()
  await expect.element(bar).not.toBeInTheDocument()
  expect(sent).toEqual([{ contactIds: [testId(2)], confirmedCount: 1 }])

  await screen.getByRole('button', { name: 'Stop erasure' }).click()
  await screen
    .getByRole('dialog', { name: 'Stop erasure' })
    .getByRole('button', { name: 'Stop erasure' })
    .click()
  await expect
    .element(screen.getByText('Erasure stopped. 0 erased and 1 kept out of 1.'))
    .toBeVisible()
  expect(stopped).toEqual([testId(9)])
})

test('Erase of Select all sends the filter of the list, and asks again when the count changed', async () => {
  const sent: { query: URLSearchParams; body: SiteStartContactErasureInput }[] = []
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['contacts:erase'] })]),
    getSiteContactsListMockHandler(page([ALICE, BOB], 12)),
    getSiteContactErasuresListMockHandler(page([])),
    http.post<{ workspaceId: string }, SiteStartContactErasureInput>(
      getSiteContactErasuresCreateUrl(':workspaceId'),
      async ({ request }) => {
        sent.push({ query: new URL(request.url).searchParams, body: await request.json() })
        return HttpResponse.json({ count: 13 })
      },
    ),
  )
  const { screen } = await renderWithRouter(
    <ContactsListPage />,
    withSearch(LIST_ROUTE, { tags: JSON.stringify(['vip']) }),
  )

  await screen.getByRole('checkbox', { name: 'Select all rows on the page' }).click()
  const bar = screen.getByRole('group', { name: 'Actions on the selected contacts' })
  await bar.getByRole('button', { name: 'Select all 12' }).click()
  await bar.getByRole('button', { name: 'Erase' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Erase the selected contacts' })
  await dialog.getByRole('textbox', { name: 'Contact count' }).fill('12')
  await dialog.getByRole('button', { name: 'Start erasure' }).click()

  await expect.element(dialog.getByText(/13 contacts are selected/)).toBeVisible()
  await expect.element(dialog.getByRole('button', { name: 'Start erasure' })).toBeDisabled()
  expect(sent.map(({ query }) => Object.fromEntries(query))).toEqual([{ tags: 'vip' }])
  expect(sent.map(({ body }) => body)).toEqual([{ confirmedCount: 12 }])
})

const RUNNING: SiteContactErasure = {
  id: testId(9),
  progressState: 'running',
  total: 30,
  erased: 25,
  kept: 0,
}

test('an erasure that runs already when the page opens shows with its stop', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['contacts:erase'] })]),
    getSiteContactsListMockHandler(page([ALICE])),
    getSiteContactErasuresListMockHandler(page([RUNNING])),
  )
  const { screen } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)

  await expect
    .element(screen.getByText('Erasure running. 25 erased and 0 kept out of 30.'))
    .toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Stop erasure' })).toBeVisible()
})

test('a sortable header orders the list; the newest first is the plain URL', async () => {
  worker.use(getSiteContactsListMockHandler(page([ALICE])))

  const { screen, router } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)
  const email = screen.getByRole('columnheader', { name: /^Contact/ }).getByRole('button')
  await email.click()
  await expect.poll(() => router.state.location.search).toEqual({ sort: 'email' })
  await email.click()
  await expect
    .poll(() => router.state.location.search)
    .toEqual({ sort: 'email', direction: 'desc' })

  // Back to the newest first, the default order, is the plain URL; turned round, the oldest.
  const added = screen.getByRole('columnheader', { name: /^Added/ }).getByRole('button')
  await added.click()
  await expect.poll(() => router.state.location.search).toEqual({})
  await added.click()
  await expect.poll(() => router.state.location.search).toEqual({ direction: 'asc' })
})
