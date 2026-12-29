import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import type {
  SiteBulkTagInput,
  SiteContactCsvExportInput,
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
  getSiteContactsDeleteUrl,
  getSiteContactsListUrl,
  getSiteContactCsvExportsCreateUrl,
} from '../../generated/site-orval/site-contacts/site-contacts.ts'
import {
  getSiteContactTagCountsListMockHandler,
  getSiteTagsListMockHandler,
} from '../../generated/site-orval/site-tags/site-tags.msw.ts'
import {
  getSiteBulkTagApplicationsCreateUrl,
  getSiteBulkTagRemovalsCreateUrl,
  getSiteContactTagCountsListUrl,
  getSiteTagApplicationsCreateUrl,
  getSiteTagRemovalsCreateUrl,
} from '../../generated/site-orval/site-tags/site-tags.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as contactsRoute } from '../../routes/workspaces/$workspaceId/contacts.tsx'
import { Route as newImportRoute } from '../../routes/workspaces/$workspaceId/contacts/imports/new.tsx'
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
import { idle } from '../../test/queryClients.ts'
import { recording } from '../../test/recording.ts'
import { serveRemoteImage } from '../../test/remoteImage.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { formatDay, startOfDay } from '../../utils/datetime.ts'
import { ContactImportPage } from './importPage.tsx'
import { NewContactImportModal } from './importUpload.tsx'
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

  const show = screen.getByRole('button', { name: 'Show the photo from pixel.test' })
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

test('offers no other ways to add when the member cannot import contacts', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: [] })]),
    getSiteContactsListMockHandler(page([ALICE])),
  )
  const { screen } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)
  await expect.element(screen.getByText('alice@example.com')).toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'More ways to add contacts' }))
    .not.toBeInTheDocument()
  await expect.element(screen.getByRole('link', { name: 'Add contact', exact: true })).toBeVisible()
})

test('Import CSV opens the upload over the list, its filter kept', async () => {
  worker.use(getSiteContactsListMockHandler(page([ALICE])))
  const { screen, router } = await renderWithRouter(<ContactsListPage />, {
    ...withSearch(LIST_ROUTE, { country: '["FR"]' }),
    destinations: [{ route: newImportRoute, ui: <NewContactImportModal /> }],
  })

  await screen.getByRole('button', { name: 'More ways to add contacts' }).click()
  await screen.getByRole('menuitem', { name: 'Import CSV' }).click()

  await expect.element(screen.getByRole('dialog', { name: 'Import contacts' })).toBeVisible()
  await expect.element(screen.getByText('alice@example.com')).toBeInTheDocument()
  expect(router.state.location.search).toMatchObject({ country: ['FR'] })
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

test('offers view, edit and export per contact, and no erase without contacts:erase', async () => {
  worker.use(getSiteContactsListMockHandler(page([ALICE])))

  const { screen } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)
  await expect.element(screen.getByText('alice@example.com')).toBeInTheDocument()

  await screen.getByRole('button', { name: 'More actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'View' })).toBeInTheDocument()
  await expect.element(screen.getByRole('menuitem', { name: 'Edit' })).toBeInTheDocument()
  await expect.element(screen.getByRole('menuitem', { name: 'Export data' })).toBeInTheDocument()
  await expect.element(screen.getByRole('menuitem', { name: 'Erase' })).not.toBeInTheDocument()
})

test('a row erases its contact after a confirmation that names it, and the list stays', async () => {
  const erased: string[] = []
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['contacts:erase'] })]),
    getSiteContactsListMockHandler(page([ALICE])),
    getSiteContactErasuresListMockHandler(page([])),
    http.delete<{ workspaceId: string; contactId: string }>(
      getSiteContactsDeleteUrl(':workspaceId', ':contactId'),
      ({ params }) => {
        erased.push(params.contactId)
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )

  const { screen, router } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)
  await screen.getByRole('button', { name: 'More actions' }).click()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Export data' }))
    .not.toBeInTheDocument()
  await screen.getByRole('menuitem', { name: 'Erase' }).click()

  const dialog = screen.getByRole('dialog', { name: 'Erase contact' })
  await expect.element(dialog.getByText('alice@example.com', { exact: true })).toBeVisible()
  await expect.element(dialog.getByText(/cannot be undone/)).toBeInTheDocument()
  await dialog.getByRole('button', { name: 'Erase' }).click()

  await expect.poll(() => erased).toEqual([testId(1)])
  expect(router.state.location.pathname).toBe(LIST_ROUTE.initialPath)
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

test('the text, Tags and countries in the URL search filter the request and show on their controls', async () => {
  const requested: { search: string | null; tags: string[]; country: string[] }[] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteContactsListUrl(':workspaceId'), ({ request }) => {
      const params = new URL(request.url).searchParams
      requested.push({
        search: params.get('search'),
        tags: params.getAll('tags'),
        country: params.getAll('country'),
      })
      return HttpResponse.json(page([ALICE]))
    }),
  )

  const { screen } = await renderWithRouter(
    <ContactsListPage />,
    withSearch(LIST_ROUTE, {
      search: 'ali',
      tags: JSON.stringify(['vip']),
      country: JSON.stringify(['GB']),
    }),
  )

  await expect.element(screen.getByText('alice@example.com')).toBeInTheDocument()
  expect(requested).toEqual([{ search: 'ali', tags: ['vip'], country: ['GB'] }])
  await expect
    .element(screen.getByRole('textbox', { name: 'Search by name or email' }))
    .toHaveValue('ali')
  await expect
    .element(screen.getByRole('button', { name: /^Tags/ }).getByText('vip', { exact: true }))
    .toBeVisible()
})

test('the dates in the URL search filter the request and show on their controls', async () => {
  const createdAfter = startOfDay('2026-03-01')
  const updatedAfter = startOfDay('2026-03-05')
  const requested: { createdAfter: string | null; updatedAfter: string | null }[] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteContactsListUrl(':workspaceId'), ({ request }) => {
      const params = new URL(request.url).searchParams
      requested.push({
        createdAfter: params.get('createdAfter'),
        updatedAfter: params.get('updatedAfter'),
      })
      return HttpResponse.json(page([ALICE]))
    }),
  )

  const { screen } = await renderWithRouter(
    <ContactsListPage />,
    withSearch(LIST_ROUTE, { createdAfter, updatedAfter }),
  )

  await expect.element(screen.getByText('alice@example.com')).toBeInTheDocument()
  expect(requested).toEqual([{ createdAfter, updatedAfter }])
  await expect
    .element(screen.getByRole('button', { name: /^Created since/ }))
    .toHaveTextContent(`Created since${formatDay('2026-03-01', 'en')}`)
  await expect
    .element(screen.getByRole('button', { name: /^Updated since/ }))
    .toHaveTextContent(`Updated since${formatDay('2026-03-05', 'en')}`)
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

test('picking a Tag puts it in the URL search and keeps the text search', async () => {
  worker.use(
    getSiteContactsListMockHandler(page([ALICE])),
    getSiteTagsListMockHandler(
      page([{ id: testId(1), name: 'vip', createdAt: TIMESTAMPS.createdAt }]),
    ),
  )

  const { screen, router } = await renderWithRouter(
    <ContactsListPage />,
    withSearch(LIST_ROUTE, { search: 'ali', page: '2' }),
  )
  await expect.element(screen.getByText('alice@example.com')).toBeInTheDocument()
  await screen.getByRole('button', { name: /^Tags/ }).click()
  await screen.getByRole('checkbox', { name: 'vip' }).click()

  await expect.poll(() => router.state.location.search).toEqual({ search: 'ali', tags: ['vip'] })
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

test('a row shows the state on each Channel the Contact has, and a dash for a Contact with none', async () => {
  worker.use(
    getSiteContactsListMockHandler(
      page([
        { ...ALICE, emailState: 'may_receive', smsState: 'opted_out' },
        // With a country, so the row's one dash is that of its Channels.
        { ...BOB, country: 'US' },
      ]),
    ),
  )
  const { screen } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)

  await expect.element(screen.getByText('Channels', { exact: true })).toBeVisible()
  const row = screen.getByRole('row', { name: /Alice Smith/ })
  await expect.element(row.getByText('Email: Can receive', { exact: true })).toBeInTheDocument()
  await expect.element(row.getByText('SMS: Opted out', { exact: true })).toBeInTheDocument()
  await expect.element(row.getByText(/^Telegram:/)).not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('row', { name: /bob@example\.com/ }).getByText('-', { exact: true }))
    .toBeVisible()
  // The name is hidden text inside the icon: the pointer rests on the icon.
  const icon = row.getByText('Email: Can receive', { exact: true }).element().parentElement
  await userEvent.hover(icon ?? document.body)
  await expect.element(screen.getByRole('tooltip', { name: 'Email: Can receive' })).toBeVisible()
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

test('a Channel picked before its states waits for them, and clearing the chip clears both', async () => {
  worker.use(getSiteContactsListMockHandler(page([ALICE])))
  const { screen, router } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)

  await screen.getByRole('button', { name: 'Channel', exact: true }).click()
  await screen.getByRole('combobox', { name: 'Channel' }).click()
  await screen.getByRole('option', { name: 'Telegram' }).click()
  await screen.getByRole('checkbox', { name: 'Opted out' }).click()

  await expect
    .poll(() => router.state.location.search)
    .toEqual({ channel: 'telegram', channelState: ['opted_out'] })

  await screen.getByRole('button', { name: 'Clear filter', exact: true }).click()

  await expect.poll(() => router.state.location.search).toEqual({})
})

test('Select all exports everything the filters match: the query of the list, and no ids', async () => {
  const sent: { query: URLSearchParams; body: SiteContactCsvExportInput }[] = []
  worker.use(
    getSiteContactsListMockHandler(page([ALICE, BOB], 12)),
    http.post<{ workspaceId: string }, SiteContactCsvExportInput>(
      getSiteContactCsvExportsCreateUrl(':workspaceId'),
      async ({ request }) => {
        sent.push({ query: new URL(request.url).searchParams, body: await request.json() })
        // Refused, so the page does not follow a link: the request is what the test reads.
        return siteRefusal(403, { fields: {}, form: 'not this time' })
      },
    ),
  )
  const { screen } = await renderWithRouter(
    <ContactsListPage />,
    withSearch(LIST_ROUTE, {
      tags: JSON.stringify(['vip']),
      channel: 'telegram',
      channelState: JSON.stringify(['suppressed']),
    }),
  )

  await expect.element(screen.getByText('Telegram: Suppressed', { exact: true })).toBeVisible()
  await screen
    .getByRole('row', { name: /bob@example\.com/ })
    .getByRole('checkbox', { name: 'Select row' })
    .click()
  const bar = screen.getByRole('group', { name: 'Actions on the selected contacts' })
  await expect.element(bar.getByText('1 selected')).toBeVisible()
  await expect.element(bar.getByRole('button', { name: 'Select all 12' })).not.toBeInTheDocument()
  await screen.getByRole('checkbox', { name: 'Select all rows on the page' }).click()
  await bar.getByRole('button', { name: 'Select all 12' }).click()
  await expect.element(bar.getByText('12 selected')).toBeVisible()
  await bar.getByRole('button', { name: 'Export CSV' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Export contacts as CSV' })
  await expect.element(dialog.getByRole('checkbox', { name: 'Custom fields' })).toBeChecked()
  await expectAccessible()
  await expect
    .element(dialog.getByText('The contacts the list shows now', { exact: false }))
    .toBeVisible()
  await dialog.getByRole('button', { name: 'Export', exact: true }).click()

  await expect
    .poll(() => sent[0] && Object.fromEntries(sent[0].query))
    .toEqual({ tags: 'vip', channel: 'telegram', channelState: 'suppressed' })
  expect(sent[0]?.body).not.toHaveProperty('contactIds')
})

test('Export CSV exports the Contacts ticked on the page, without the filter of the list', async () => {
  const sent: SiteContactCsvExportInput[] = []
  const queries: string[] = []
  worker.use(
    getSiteContactsListMockHandler(page([ALICE, BOB])),
    http.post<{ workspaceId: string }, SiteContactCsvExportInput>(
      getSiteContactCsvExportsCreateUrl(':workspaceId'),
      async ({ request }) => {
        queries.push(new URL(request.url).search)
        sent.push(await request.json())
        // Refused, so the page does not follow a link: the request is what the test reads.
        return siteRefusal(403, { fields: {}, form: 'not this time' })
      },
    ),
  )
  const { screen } = await renderWithRouter(
    <ContactsListPage />,
    withSearch(LIST_ROUTE, { country: '["FR"]' }),
  )

  await screen
    .getByRole('row', { name: /bob@example\.com/ })
    .getByRole('checkbox', { name: 'Select row' })
    .click()
  await screen.getByRole('button', { name: 'Export CSV' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Export contacts as CSV' })
  await expect
    .element(dialog.getByText('The 1 contact you selected', { exact: false }))
    .toBeVisible()
  await dialog.getByRole('button', { name: 'Export', exact: true }).click()

  await expect.poll(() => sent[0]?.contactIds).toEqual([testId(2)])
  expect(queries).toEqual([''])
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

test('a Tag is added to the Contacts ticked on the page, and the selection is cleared', async () => {
  const sent: SiteContactsTagInput[] = []
  worker.use(
    getSiteContactsListMockHandler(page([ALICE, BOB])),
    getSiteTagsListMockHandler(
      page([{ id: testId(1), name: 'vip', createdAt: TIMESTAMPS.createdAt }]),
    ),
    http.post(getSiteTagApplicationsCreateUrl(':workspaceId'), recording(sent)),
  )
  const { screen, router } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)
  const bar = screen.getByRole('group', { name: 'Actions on the selected contacts' })
  await expect.element(screen.getByText('alice@example.com')).toBeVisible()
  await expect.element(bar).not.toBeInTheDocument()

  await screen.getByRole('checkbox', { name: 'Select all rows on the page' }).click()
  await expect.element(bar.getByText('2 selected')).toBeVisible()
  expect(router.state.location.pathname).toBe(LIST_ROUTE.initialPath)

  await bar.getByRole('button', { name: 'Add tag' }).click()
  await screen.getByRole('combobox', { name: 'Tag' }).fill('win-back')
  await screen.getByRole('button', { name: 'Add', exact: true }).click()

  await expect.element(screen.getByText('Tag added')).toBeVisible()
  await expect.element(bar).not.toBeInTheDocument()
  expect(sent).toEqual([{ name: 'win-back', contactIds: [testId(1), testId(2)] }])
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

test('Remove tag of Select all says when no selected Contact has the Tag any more', async () => {
  serveBulkTag(getSiteBulkTagRemovalsCreateUrl(':workspaceId'), 0)
  worker.use(getSiteContactTagCountsListMockHandler(page([{ name: 'vip', count: 12 }])))
  const { screen, bar } = await selectAllTwelve()

  await bar.getByRole('button', { name: 'Remove tag' }).click()
  await screen.getByRole('menuitem', { name: 'vip 12 of 12' }).click()
  await screen
    .getByRole('dialog', { name: 'Remove tag' })
    .getByRole('button', { name: 'Remove tag' })
    .click()

  await expect.element(screen.getByText('None of the selected contacts has the tag')).toBeVisible()
})

test('a refused removal from Select all keeps the selection', async () => {
  worker.use(
    getSiteContactTagCountsListMockHandler(page([{ name: 'vip', count: 12 }])),
    http.post(getSiteBulkTagRemovalsCreateUrl(':workspaceId'), () =>
      siteRefusal(409, { fields: {}, form: 'still under way' }),
    ),
  )
  const { screen, bar } = await selectAllTwelve()

  await bar.getByRole('button', { name: 'Remove tag' }).click()
  await screen.getByRole('menuitem', { name: 'vip 12 of 12' }).click()
  await screen
    .getByRole('dialog', { name: 'Remove tag' })
    .getByRole('button', { name: 'Remove tag' })
    .click()

  await expect.element(screen.getByText('still under way')).toBeVisible()
  await expect.element(bar.getByText('12 selected')).toBeVisible()
})

test('a refused Tag keeps the selection and shows under the field', async () => {
  worker.use(
    getSiteContactsListMockHandler(page([ALICE, BOB])),
    getSiteTagsListMockHandler(page([])),
    http.post(getSiteTagApplicationsCreateUrl(':workspaceId'), () =>
      siteRefusal(400, { fields: { name: 'must not be blank' } }),
    ),
  )
  const { screen } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)

  await screen
    .getByRole('row', { name: /bob@example\.com/ })
    .getByRole('checkbox', { name: 'Select row' })
    .click()
  await screen.getByRole('button', { name: 'Add tag' }).click()
  await screen.getByRole('button', { name: 'Add', exact: true }).click()

  await expect.element(screen.getByText('must not be blank')).toBeVisible()
  await expect
    .element(
      screen
        .getByRole('group', { name: 'Actions on the selected contacts' })
        .getByText('1 selected'),
    )
    .toBeVisible()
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

test('Remove tag says when it is available while no selected Contact has a Tag', async () => {
  worker.use(getSiteContactsListMockHandler(page([ALICE, BOB])))
  const { screen } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)

  await screen.getByRole('checkbox', { name: 'Select all rows on the page' }).click()
  const remove = screen.getByRole('button', { name: 'Remove tag' })
  await expect.element(remove).toHaveAttribute('data-disabled')
  await remove.hover()

  await expect
    .element(screen.getByText('Available when a selected contact has a tag'))
    .toBeVisible()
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

test('an erasure that ends at once shows its outcome', async () => {
  const ended: SiteContactErasure = {
    id: testId(9),
    progressState: 'completed',
    total: 1,
    erased: 1,
    kept: 0,
  }
  let erasures: SiteContactErasure[] = []
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['contacts:erase'] })]),
    getSiteContactsListMockHandler(page([BOB])),
    http.get<{ workspaceId: string }>(getSiteContactErasuresListUrl(':workspaceId'), () =>
      HttpResponse.json(page(erasures)),
    ),
    http.post<{ workspaceId: string }>(getSiteContactErasuresCreateUrl(':workspaceId'), () => {
      erasures = [ended]
      return HttpResponse.json({
        count: 1,
        erasure: { ...ended, progressState: 'running', erased: 0 },
      })
    }),
  )
  const { screen } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)

  await screen.getByRole('checkbox', { name: 'Select all rows on the page' }).click()
  await screen.getByRole('button', { name: 'Erase' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Erase the selected contacts' })
  await dialog.getByRole('textbox', { name: 'Contact count' }).fill('1')
  await dialog.getByRole('button', { name: 'Start erasure' }).click()

  await expect
    .element(screen.getByText('Erasure complete. 1 erased and 0 kept out of 1.'))
    .toBeVisible()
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

test('a member without contacts:erase does not see the running erasure', async () => {
  worker.use(
    getSiteContactsListMockHandler(page([ALICE])),
    getSiteContactErasuresListMockHandler(page([RUNNING])),
  )
  const { screen } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)

  await expect.element(screen.getByText('alice@example.com')).toBeVisible()
  await idle()
  await expect.element(screen.getByText(/^Erasure running/)).not.toBeInTheDocument()
})

test('an erasure that ended before the page opened is not shown', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['contacts:erase'] })]),
    getSiteContactsListMockHandler(page([ALICE])),
    getSiteContactErasuresListMockHandler(
      page([{ id: testId(9), progressState: 'completed' as const, total: 5, erased: 5, kept: 0 }]),
    ),
  )
  const { screen } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)

  await expect.element(screen.getByText('alice@example.com')).toBeVisible()
  await idle()
  await expect.element(screen.getByText(/^Erasure complete/)).not.toBeInTheDocument()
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

test('the list asks for the newest first, or for the order the URL names', async () => {
  const orders: (string | null)[][] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteContactsListUrl(':workspaceId'), ({ request }) => {
      const query = new URL(request.url).searchParams
      orders.push([query.get('sort'), query.get('direction')])
      return HttpResponse.json(page([ALICE]))
    }),
  )

  const plain = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)
  await expect.element(plain.screen.getByText('alice@example.com')).toBeVisible()
  expect(orders).toEqual([['createdAt', null]])
  await plain.screen.unmount()

  const sorted = await renderWithRouter(
    <ContactsListPage />,
    withSearch(LIST_ROUTE, { sort: 'email', direction: 'desc' }),
  )
  await expect.element(sorted.screen.getByText('alice@example.com')).toBeVisible()
  expect(orders.at(-1)).toEqual(['email', 'desc'])
})
