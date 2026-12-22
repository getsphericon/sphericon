import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'
import { page as browserPage, userEvent } from 'vitest/browser'

import type { SiteContactCsvExportInput } from '../../generated/site-orval/models.ts'
import { getSiteContactImportsGetUrl } from '../../generated/site-orval/site-contact-imports/site-contact-imports.ts'
import { getSiteContactsListMockHandler } from '../../generated/site-orval/site-contacts/site-contacts.msw.ts'
import {
  getSiteContactsDeleteUrl,
  getSiteContactsListUrl,
  getSiteContactCsvExportsCreateUrl,
} from '../../generated/site-orval/site-contacts/site-contacts.ts'
import { getSiteTagsListMockHandler } from '../../generated/site-orval/site-tags/site-tags.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as contactsRoute } from '../../routes/workspaces/$workspaceId/contacts.tsx'
import { Route as newContactRoute } from '../../routes/workspaces/$workspaceId/contacts/new.tsx'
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
import { serveRemoteImage } from '../../test/remoteImage.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { ContactImportPage } from './importPage.tsx'
import { ContactsListPage } from './list.tsx'
import { NewContactModal } from './resource.tsx'

const LIST_ROUTE = routeMount(contactsRoute, { workspaceId: '101' })
const LIST = '/workspaces/101/contacts'
const NEW = `${LIST}/new`

async function renderContacts(initialPath = LIST) {
  return renderWithRouter(<ContactsListPage />, {
    ...LIST_ROUTE,
    initialPath,
    destinations: [{ route: newContactRoute, ui: <NewContactModal /> }],
  })
}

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

test('lists the workspace contacts with their country flag and without inline tags', async () => {
  worker.use(
    getSiteContactsListMockHandler(page([{ ...ALICE, country: 'GB', tags: ['vip', 'beta'] }, BOB])),
  )

  const { screen } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)

  await expect.element(screen.getByText('alice@example.com')).toBeInTheDocument()
  await expect.element(screen.getByText('bob@example.com')).toBeInTheDocument()
  await expect.element(screen.getByText('Alice Smith', { exact: true })).toBeInTheDocument()
  await expect
    .element(screen.getByRole('cell', { name: 'United Kingdom', exact: true }).getByRole('img'))
    .toBeVisible()
  await expect
    .element(screen.getByRole('table').getByText('Country', { exact: true }))
    .toBeVisible()
  await expect.element(screen.getByText('vip', { exact: true })).not.toBeInTheDocument()
  await expect.element(screen.getByText('beta', { exact: true })).not.toBeInTheDocument()
})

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

test('Add contact, in the header and in the empty list, leads to the address of a new Contact', async () => {
  worker.use(getSiteContactsListMockHandler(page([], 0)), getSiteTagsListMockHandler(page([], 0)))

  const { screen, router } = await renderContacts(`${LIST}?page=2`)
  await expect.element(screen.getByText('No contacts yet')).toBeVisible()
  const links = screen.getByRole('link', { name: 'Add contact', exact: true })
  await expect.element(links.first()).toHaveAttribute('href', `${NEW}?page=2`)
  await expect.element(links.last()).toHaveAttribute('href', `${NEW}?page=2`)
  await links.last().click()

  await expect.element(screen.getByRole('dialog', { name: 'New contact' })).toBeVisible()
  expect(router.state.location.pathname).toBe(NEW)
  expect(router.state.location.search).toMatchObject({ page: 2 })
})

test('the address of a new Contact opens its form, and Cancel returns to the list as it was filtered', async () => {
  worker.use(
    getSiteContactsListMockHandler(page([ALICE], 50)),
    getSiteTagsListMockHandler(page([], 0)),
  )

  const { screen, router } = await renderContacts(`${NEW}?search=ali&page=2`)
  const dialog = screen.getByRole('dialog', { name: 'New contact' })
  await expect.element(dialog.getByLabelText('Email')).toBeVisible()
  await expect.element(screen.getByText('alice@example.com')).toBeInTheDocument()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Cancel' }).click()

  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
  expect(router.state.location.pathname).toBe(LIST)
  expect(router.state.location.search).toEqual({ search: 'ali', page: 2 })
})

test('offers no other ways to add when the member cannot import contacts', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: [] })]),
    getSiteContactsListMockHandler(page([ALICE])),
  )
  const { screen } = await renderContacts()
  await expect.element(screen.getByText('alice@example.com')).toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'More ways to add contacts' }))
    .not.toBeInTheDocument()
  await expect.element(screen.getByRole('link', { name: 'Add contact', exact: true })).toBeVisible()
})

test('Import CSV leads to the page of a new import', async () => {
  worker.use(getSiteContactsListMockHandler(page([ALICE])))
  const { screen } = await renderContacts()

  await screen.getByRole('button', { name: 'More ways to add contacts' }).click()

  await expect
    .element(screen.getByRole('menuitem', { name: 'Import CSV' }))
    .toHaveAttribute('href', `${LIST}/imports/new`)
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

  const dialog = screen.getByRole('dialog', { name: 'Erase alice@example.com?' })
  await expect.element(dialog.getByText(/cannot be undone/)).toBeInTheDocument()
  await dialog.getByRole('button', { name: 'Erase' }).click()

  await expect.poll(() => erased).toEqual([testId(1)])
  expect(router.state.location.pathname).toBe(LIST_ROUTE.initialPath)
})

test('the page in the URL is the page of the contacts requested', async () => {
  const pages: (string | null)[] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteContactsListUrl(':workspaceId'), ({ request }) => {
      pages.push(new URL(request.url).searchParams.get('page'))
      return HttpResponse.json(page([ALICE], 25))
    }),
  )

  await renderWithRouter(<ContactsListPage />, withSearch(LIST_ROUTE, { page: '2' }))

  await expect.poll(() => pages).toEqual(['2'])
})

test('choosing a page of the contacts puts it in the URL', async () => {
  worker.use(getSiteContactsListMockHandler(page([ALICE], 50)))

  const { screen, router } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)
  await expect.element(screen.getByText('alice@example.com')).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Next page' }).click()

  await expect.poll(() => router.state.location.search).toEqual({ page: 2 })
})

test('typing in the search field puts the text in the URL search', async () => {
  worker.use(getSiteContactsListMockHandler(page([ALICE, BOB])))

  const { screen, router } = await renderWithRouter(
    <ContactsListPage />,
    withSearch(LIST_ROUTE, { tags: JSON.stringify(['vip']), page: '3' }),
  )
  // Typing waits for the page to settle: on a busy CI runner a search typed the moment the test
  // router rendered was lost twice, for a reason not found. Typing while the list itself is still
  // loading reaches the URL (the next test), which is what a person can do.
  await expect.element(screen.getByText('bob@example.com')).toBeInTheDocument()
  await screen.getByRole('textbox', { name: 'Search by name or email' }).fill('bob')

  // The search joins the Tags, back to the first page, in place of the entry it was typed on.
  await expect.poll(() => router.state.location.search).toEqual({ search: 'bob', tags: ['vip'] })
  const canReturnToPreviousPage = router.history.canGoBack()
  expect(canReturnToPreviousPage).toBe(false)
})

test('a search typed while the list is still loading reaches the URL search', async () => {
  const { promise: answered, resolve: answer } = Promise.withResolvers<undefined>()
  worker.use(
    http.get<{ workspaceId: string }>(getSiteContactsListUrl(':workspaceId'), async () => {
      await answered
      return HttpResponse.json(page([ALICE, BOB]))
    }),
  )

  const { screen, router } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)
  await screen.getByRole('textbox', { name: 'Search by name or email' }).fill('bob')

  await expect.poll(() => router.state.location.search).toEqual({ search: 'bob' })
  answer(undefined)
  await expect.element(screen.getByText('bob@example.com')).toBeInTheDocument()
})

test('clearing the search field takes the text out of the URL search', async () => {
  worker.use(getSiteContactsListMockHandler(page([BOB])))

  const { screen, router } = await renderWithRouter(
    <ContactsListPage />,
    withSearch(LIST_ROUTE, { search: 'bob' }),
  )
  await expect.element(screen.getByText('bob@example.com')).toBeInTheDocument()
  await screen.getByRole('textbox', { name: 'Search by name or email' }).fill('   ')

  await expect.poll(() => router.state.location.search).toEqual({})
})

test('the search field follows the URL search when back or forward changes it', async () => {
  worker.use(getSiteContactsListMockHandler(page([ALICE, BOB])))

  const { screen, router } = await renderWithRouter(
    <ContactsListPage />,
    withSearch(LIST_ROUTE, { search: 'bob' }),
  )
  const field = screen.getByRole('textbox', { name: 'Search by name or email' })
  await expect.element(field).toHaveValue('bob')

  router.history.push(withSearch(LIST_ROUTE, { search: 'alice' }).initialPath)
  await expect.element(field).toHaveValue('alice')

  router.history.push(LIST_ROUTE.initialPath)
  await expect.element(field).toHaveValue('')
})

test('the field keeps what was typed when the URL search is its trimmed text', async () => {
  const requested: (string | null)[] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteContactsListUrl(':workspaceId'), ({ request }) => {
      requested.push(new URL(request.url).searchParams.get('search'))
      return HttpResponse.json(page([BOB]))
    }),
  )

  const { screen, router } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)
  await expect.element(screen.getByText('bob@example.com')).toBeInTheDocument()
  const field = screen.getByRole('textbox', { name: 'Search by name or email' })
  await field.fill(' bob ')

  router.history.push(withSearch(LIST_ROUTE, { search: 'bob' }).initialPath)
  // The page has read the new URL search once it asks for that text's contacts.
  await expect.poll(() => requested).toContain('bob')
  await expect.element(field).toHaveValue(' bob ')
})

test('the text in the URL search filters the request and fills the field', async () => {
  const requested: (string | null)[] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteContactsListUrl(':workspaceId'), ({ request }) => {
      requested.push(new URL(request.url).searchParams.get('search'))
      return HttpResponse.json(page([BOB]))
    }),
  )

  const { screen } = await renderWithRouter(
    <ContactsListPage />,
    withSearch(LIST_ROUTE, { search: 'bob' }),
  )

  await expect.element(screen.getByText('bob@example.com')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('textbox', { name: 'Search by name or email' }))
    .toHaveValue('bob')
  expect(requested).toEqual(['bob'])
})

test('the Tags and the countries in the URL search filter the request and show on their chips', async () => {
  const requested: { tags: string[]; country: string[] }[] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteContactsListUrl(':workspaceId'), ({ request }) => {
      const params = new URL(request.url).searchParams
      requested.push({ tags: params.getAll('tags'), country: params.getAll('country') })
      return HttpResponse.json(page([ALICE]))
    }),
  )

  const { screen } = await renderWithRouter(
    <ContactsListPage />,
    withSearch(LIST_ROUTE, { tags: JSON.stringify(['vip']), country: JSON.stringify(['GB']) }),
  )

  await expect.element(screen.getByText('alice@example.com')).toBeInTheDocument()
  expect(requested).toEqual([{ tags: ['vip'], country: ['GB'] }])
  await expect
    .element(screen.getByRole('button', { name: /^Tags/ }).getByText('vip', { exact: true }))
    .toBeVisible()
})

test('removing one chip keeps the other filters and resets the page, even with no matches', async () => {
  worker.use(getSiteContactsListMockHandler(page([])))
  const { screen, router } = await renderWithRouter(
    <ContactsListPage />,
    withSearch(LIST_ROUTE, {
      search: 'bob',
      country: JSON.stringify(['GB']),
      tags: JSON.stringify(['vip']),
      page: '2',
    }),
  )
  await expect
    .element(
      screen.getByRole('button', { name: /^Country/ }).getByText('United Kingdom', { exact: true }),
    )
    .toBeVisible()
  await screen.getByRole('button', { name: 'Clear Country filter' }).click()
  await expect.poll(() => router.state.location.search).toEqual({ search: 'bob', tags: ['vip'] })
})

test('clearing all filters on a narrow screen resets the URL search', async () => {
  worker.use(getSiteContactsListMockHandler(page([BOB])))
  await browserPage.viewport(390, 800)
  const { screen, router } = await renderWithRouter(
    <ContactsListPage />,
    withSearch(LIST_ROUTE, { tags: JSON.stringify(['vip']), country: JSON.stringify(['GB']) }),
  )
  await expect.element(screen.getByText('bob@example.com')).toBeVisible()
  await screen.getByRole('button', { name: 'Clear filters' }).click()
  await expect.poll(() => router.state.location.searchStr).toBe('')
  await browserPage.viewport(1280, 800)
})

test('the country chip shows the countries of the URL search, and a country picked joins them', async () => {
  worker.use(getSiteContactsListMockHandler(page([ALICE])))

  const { screen, router } = await renderWithRouter(
    <ContactsListPage />,
    withSearch(LIST_ROUTE, { country: JSON.stringify(['GB']) }),
  )

  await expect.element(screen.getByText('alice@example.com')).toBeInTheDocument()
  await screen.getByRole('button', { name: /^Country/ }).click()
  await expect.element(screen.getByRole('checkbox', { name: 'United Kingdom' })).toBeChecked()
  await screen.getByRole('checkbox', { name: 'France' }).click()
  await expect.poll(() => router.state.location.search).toEqual({ country: ['GB', 'FR'] })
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

test('a filter that matches nothing offers to clear it, not to create the first contact', async () => {
  worker.use(getSiteContactsListMockHandler(page([])))

  const { screen } = await renderWithRouter(
    <ContactsListPage />,
    withSearch(LIST_ROUTE, { tags: JSON.stringify(['vip']) }),
  )

  await expect.element(screen.getByText('No matching records')).toBeInTheDocument()
  await expect.element(screen.getByText('No contacts yet')).not.toBeInTheDocument()
  // The header's Add is the one Add contact: the empty state offers none of its own.
  await expect
    .element(screen.getByRole('link', { name: 'Add contact', exact: true }))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Clear filter', exact: true }))
    .toBeInTheDocument()
})

test('Clear filter in the zero-results state takes every filter out of the URL search', async () => {
  worker.use(getSiteContactsListMockHandler(page([])))

  const { screen, router } = await renderWithRouter(
    <ContactsListPage />,
    withSearch(LIST_ROUTE, {
      search: 'bob',
      tags: JSON.stringify(['vip']),
      country: JSON.stringify(['DE']),
      page: '2',
    }),
  )
  await screen.getByRole('button', { name: 'Clear filter', exact: true }).click()

  await expect.poll(() => router.state.location.search).toEqual({})
})

// The CSV export of every contact is offered with contacts:export, and opens the column choice.
test('Export CSV opens the choice of columns', async () => {
  worker.use(getSiteContactsListMockHandler(page([BOB])))

  const { screen } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)
  await screen.getByRole('button', { name: 'Export CSV' }).click()

  await expect
    .element(screen.getByRole('dialog', { name: 'Export contacts as CSV' }))
    .toBeInTheDocument()
  await expectAccessible()
  await expect.element(screen.getByRole('checkbox', { name: 'Custom fields' })).toBeChecked()
})

// Without contacts:export the bulk export is not offered.
test('Export CSV is not offered without contacts:export', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: [] })]),
    getSiteContactsListMockHandler(page([BOB])),
  )

  const { screen } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)

  await expect.element(screen.getByText('bob@example.com')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Refresh' })).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Export CSV' })).not.toBeInTheDocument()
})

test('Clear filters shows while a chip is set and clears every chip, the text search kept', async () => {
  worker.use(getSiteContactsListMockHandler(page([BOB])))
  const { screen, router } = await renderWithRouter(
    <ContactsListPage />,
    withSearch(LIST_ROUTE, {
      search: 'bob',
      tags: JSON.stringify(['vip']),
      emailState: JSON.stringify(['opted_out']),
    }),
  )
  await expect.element(screen.getByText('bob@example.com')).toBeVisible()
  await screen.getByRole('button', { name: 'Clear filters', exact: true }).click()

  await expect.poll(() => router.state.location.search).toEqual({ search: 'bob' })
  await expect
    .element(screen.getByRole('button', { name: 'Clear filters', exact: true }))
    .not.toBeInTheDocument()
})

test("a row shows the Contact's state on each Channel in one Channels column", async () => {
  worker.use(
    getSiteContactsListMockHandler(
      page([{ ...ALICE, emailState: 'may_receive', smsState: 'opted_out' }]),
    ),
  )
  const { screen } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)

  await expect.element(screen.getByText('Channels', { exact: true })).toBeVisible()
  const row = screen.getByRole('row', { name: /Alice Smith/ })
  await expect.element(row.getByText('Email: Can receive', { exact: true })).toBeInTheDocument()
  await expect.element(row.getByText('SMS: Opted out', { exact: true })).toBeInTheDocument()
  await expect
    .element(row.getByText('Telegram: No destination', { exact: true }))
    .toBeInTheDocument()
  // The name is hidden text inside the icon: the pointer rests on the icon.
  const icon = row.getByText('Email: Can receive', { exact: true }).element().parentElement
  await userEvent.hover(icon ?? document.body)
  await expect.element(screen.getByRole('tooltip', { name: 'Email: Can receive' })).toBeVisible()
})

test('a Channel state chip takes any of several states, the URL and the request holding them as a list', async () => {
  const requested: string[][] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteContactsListUrl(':workspaceId'), ({ request }) => {
      requested.push(new URL(request.url).searchParams.getAll('smsState'))
      return HttpResponse.json(page([]))
    }),
  )
  const { screen, router } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)

  await screen.getByRole('button', { name: /^SMS state/ }).click()
  await screen.getByRole('checkbox', { name: 'Opted out' }).click()
  await screen.getByRole('checkbox', { name: 'Suppressed' }).click()

  await expect
    .poll(() => router.state.location.search)
    .toEqual({ smsState: ['opted_out', 'suppressed'] })
  await expect.poll(() => requested.at(-1)).toEqual(['opted_out', 'suppressed'])
  // A filter that matches nothing offers to clear it, not to add a contact.
  await expect.element(screen.getByText('No matching records')).toBeVisible()
  await expectAccessible()
})

test('the export holds the filtered list: the query of the list as it is', async () => {
  const sent: { query: URLSearchParams; body: SiteContactCsvExportInput }[] = []
  worker.use(
    getSiteContactsListMockHandler(page([ALICE])),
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
      telegramState: JSON.stringify(['suppressed']),
    }),
  )

  await expect
    .element(
      screen
        .getByRole('button', { name: /^Telegram state/ })
        .getByText('Suppressed', { exact: true }),
    )
    .toBeVisible()
  await screen.getByRole('button', { name: 'Export CSV' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Export contacts as CSV' })
  await expect
    .element(dialog.getByText('The contacts the list shows now', { exact: false }))
    .toBeVisible()
  await dialog.getByRole('button', { name: 'Export', exact: true }).click()

  await expect
    .poll(() => sent[0] && Object.fromEntries(sent[0].query))
    .toEqual({ tags: 'vip', telegramState: 'suppressed' })
  expect(sent[0]?.body.segmentId).toBeUndefined()
})
