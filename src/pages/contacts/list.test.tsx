import { Box } from '@mantine/core'
import { HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'
import { page as browserPage, userEvent } from 'vitest/browser'

import {
  handleSiteContactImportsGet,
  handleSiteContactImportsUpload,
  handleSiteContactsDelete,
  handleSiteContactsList,
  handleSiteTagsList,
  handleSiteWorkspacesList,
} from '../../generated/site/msw.gen.ts'
import { Route as contactsRoute } from '../../routes/workspaces/$workspaceId/contacts/index.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  contactImport,
  page,
  TIMESTAMPS,
  testId,
  workspace,
  NO_CONTACT_FIELDS,
} from '../../test/payloads.ts'
import { serveRemoteImage } from '../../test/remoteImage.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { ContactsListPage } from './list.tsx'

const LIST_ROUTE = routeMount(contactsRoute, { workspaceId: 'TestWs01' })

// The Workspace as its Owner sees it, who may export its contacts and import them.
beforeEach(() => {
  worker.use(
    handleSiteWorkspacesList({
      body: [workspace({ permissions: ['contacts:export', 'contacts:import'] })],
    }),
  )
})

test('uploads a CSV and shows its result in a dialog over the filtered list', async () => {
  const imp = contactImport({ state: 'done' })
  worker.use(
    handleSiteContactsList({ body: page([], 0) }),
    handleSiteContactImportsUpload(() => HttpResponse.json(imp)),
    handleSiteContactImportsGet(() => HttpResponse.json(imp)),
  )
  const { screen, router } = await renderWithRouter(
    <ContactsListPage />,
    withSearch(LIST_ROUTE, { tag: 'vip' }),
  )

  await screen.getByRole('button', { name: 'Add contacts', exact: true }).click()
  await screen.getByRole('menuitem', { name: 'Import CSV' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Import contacts' })
  const upload = dialog.getByRole('button', { name: 'Upload' })
  await expect.element(upload).toBeDisabled()
  await expectAccessible()
  await userEvent.upload(
    screen.container.querySelector('input[type="file"]') ?? document.body,
    new File(['email\nann@example.com'], 'contacts.csv', { type: 'text/csv' }),
  )
  await upload.click()
  await expect.element(dialog.getByText('Done', { exact: true })).toBeVisible()
  await userEvent.keyboard('{Escape}')
  await expect.element(dialog).not.toBeInTheDocument()
  expect(router.state.location.search).toEqual({ tag: 'vip' })
})

// Opens a column's filter: the button in its header, named by what it filters.
type Screen = Awaited<ReturnType<typeof renderWithRouter>>['screen']
const openFilter = async (screen: Screen, label: string) =>
  screen.getByRole('button', { name: label }).click()

const ALICE = {
  ...NO_CONTACT_FIELDS,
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
  id: testId(2),
  email: 'bob@example.com',
  tags: [],
  revision: 1,
  ...TIMESTAMPS,
}

test('lists the workspace contacts with their country flag and without inline tags', async () => {
  worker.use(
    handleSiteContactsList({
      body: page([{ ...ALICE, country: 'GB', tags: ['vip', 'beta'] }, BOB]),
    }),
  )

  const { screen } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)

  await expect.element(screen.getByText('alice@example.com')).toBeInTheDocument()
  await expect.element(screen.getByText('bob@example.com')).toBeInTheDocument()
  await expect.element(screen.getByText('Alice Smith', { exact: true })).toBeInTheDocument()
  await expect
    .element(screen.getByRole('cell', { name: 'United Kingdom', exact: true }).getByRole('img'))
    .toBeVisible()
  const countryHeader = screen
    .getByRole('button', { name: 'Filter by country' })
    .element()
    .closest('th')
  expect(countryHeader?.textContent).toContain('Country')
  await expect.element(screen.getByText('vip', { exact: true })).not.toBeInTheDocument()
  await expect.element(screen.getByText('beta', { exact: true })).not.toBeInTheDocument()
})

const PHOTO = 'https://pixel.test/alice.gif'

test('asks for a photo only after its click, which leaves the row closed', async () => {
  const requests = serveRemoteImage(PHOTO)
  worker.use(handleSiteContactsList({ body: page([{ ...ALICE, avatar: PHOTO }, BOB], 2) }))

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

test('Add contact opens the create form in a modal', async () => {
  worker.use(
    handleSiteContactsList({ body: page([], 0) }),
    handleSiteTagsList({ body: page([], 0) }),
  )

  const { screen } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)
  await screen.getByRole('button', { name: 'Add contacts', exact: true }).click()
  await screen.getByRole('menuitem', { name: 'Add manually' }).click()

  await expect.element(screen.getByRole('dialog')).toBeVisible()
  await expectAccessible()
  await expect.element(screen.getByLabelText('Email')).toBeVisible()
})

test('offers manual entry in the same menu when the member cannot import contacts', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [workspace({ permissions: [] })] }),
    handleSiteContactsList({ body: page([ALICE]) }),
    handleSiteTagsList({ body: page([], 0) }),
  )
  const { screen } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)
  await expect.element(screen.getByText('alice@example.com')).toBeVisible()
  await screen.getByRole('button', { name: 'Add contacts', exact: true }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Import CSV' })).not.toBeInTheDocument()
  await screen.getByRole('menuitem', { name: 'Add manually' }).click()
  await expect.element(screen.getByLabelText('Email')).toBeVisible()
})

test('offers view, edit and export per contact, and no erase without contacts:erase', async () => {
  worker.use(handleSiteContactsList({ body: page([ALICE], 1) }))

  const { screen } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)
  await expect.element(screen.getByText('alice@example.com')).toBeInTheDocument()

  await screen.getByRole('button', { name: 'More actions' }).first().click()
  await expect.element(screen.getByRole('menuitem', { name: 'View' })).toBeInTheDocument()
  await expect.element(screen.getByRole('menuitem', { name: 'Edit' })).toBeInTheDocument()
  await expect.element(screen.getByRole('menuitem', { name: 'Export data' })).toBeInTheDocument()
  await expect.element(screen.getByRole('menuitem', { name: 'Erase' })).not.toBeInTheDocument()
})

test('a row erases its contact after a confirmation that names it, and the list stays', async () => {
  const erased: string[] = []
  worker.use(
    handleSiteWorkspacesList({ body: [workspace({ permissions: ['contacts:erase'] })] }),
    handleSiteContactsList({ body: page([ALICE], 1) }),
    handleSiteContactsDelete(({ params }) => {
      erased.push(params.id)
      return new HttpResponse(null, { status: 204 })
    }),
  )

  const { screen, router } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)
  await screen.getByRole('button', { name: 'More actions' }).first().click()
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
    handleSiteContactsList(({ request }) => {
      pages.push(new URL(request.url).searchParams.get('page'))
      return HttpResponse.json(page([ALICE], 25))
    }),
  )

  await renderWithRouter(<ContactsListPage />, withSearch(LIST_ROUTE, { page: '2' }))

  await expect.poll(() => pages).toEqual(['2'])
})

test('choosing a page of the contacts puts it in the URL', async () => {
  worker.use(handleSiteContactsList({ body: page([ALICE], 50) }))

  const { screen, router } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)
  await expect.element(screen.getByText('alice@example.com')).toBeInTheDocument()
  await screen.getByRole('button', { name: '2', exact: true }).click()

  await expect.poll(() => router.state.location.search).toEqual({ page: 2 })
})

test('typing in the search field puts the email in the URL search', async () => {
  worker.use(handleSiteContactsList({ body: page([ALICE, BOB], 2) }))

  const { screen, router } = await renderWithRouter(
    <ContactsListPage />,
    withSearch(LIST_ROUTE, { tag: 'vip', page: '3' }),
  )
  // Typing waits for the page to settle: on a busy CI runner a search typed the moment the test
  // router rendered was lost twice, for a reason not found. Typing while the list itself is still
  // loading reaches the URL (the next test), which is what a person can do.
  await expect.element(screen.getByText('bob@example.com')).toBeInTheDocument()
  await screen.getByRole('textbox', { name: 'Search by email' }).fill('bob')

  // The email joins the tag, back to the first page, in place of the entry it was typed on.
  await expect.poll(() => router.state.location.search).toEqual({ email: 'bob', tag: 'vip' })
  const canReturnToPreviousPage = router.history.canGoBack()
  expect(canReturnToPreviousPage).toBe(false)
})

test('a search typed while the list is still loading reaches the URL search', async () => {
  const { promise: answered, resolve: answer } = Promise.withResolvers<undefined>()
  worker.use(
    handleSiteContactsList(async () => {
      await answered
      return HttpResponse.json(page([ALICE, BOB], 2))
    }),
  )

  const { screen, router } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)
  await screen.getByRole('textbox', { name: 'Search by email' }).fill('bob')

  await expect.poll(() => router.state.location.search).toEqual({ email: 'bob' })
  answer(undefined)
  await expect.element(screen.getByText('bob@example.com')).toBeInTheDocument()
})

test('clearing the search field takes the email out of the URL search', async () => {
  worker.use(handleSiteContactsList({ body: page([BOB], 1) }))

  const { screen, router } = await renderWithRouter(
    <ContactsListPage />,
    withSearch(LIST_ROUTE, { email: 'bob' }),
  )
  await expect.element(screen.getByText('bob@example.com')).toBeInTheDocument()
  await screen.getByRole('textbox', { name: 'Search by email' }).fill('   ')

  await expect.poll(() => router.state.location.search).toEqual({})
})

test('the search field follows the URL search when back or forward changes it', async () => {
  worker.use(handleSiteContactsList({ body: page([ALICE, BOB], 2) }))

  const { screen, router } = await renderWithRouter(
    <ContactsListPage />,
    withSearch(LIST_ROUTE, { email: 'bob' }),
  )
  const field = screen.getByRole('textbox', { name: 'Search by email' })
  await expect.element(field).toHaveValue('bob')

  router.history.push(`${LIST_ROUTE.initialPath}?email=alice`)
  await expect.element(field).toHaveValue('alice')

  router.history.push(LIST_ROUTE.initialPath)
  await expect.element(field).toHaveValue('')
})

test('the field keeps what was typed when the URL search is its trimmed text', async () => {
  const requested: (string | null)[] = []
  worker.use(
    handleSiteContactsList(({ request }) => {
      requested.push(new URL(request.url).searchParams.get('email'))
      return HttpResponse.json(page([BOB], 1))
    }),
  )

  const { screen, router } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)
  await expect.element(screen.getByText('bob@example.com')).toBeInTheDocument()
  const field = screen.getByRole('textbox', { name: 'Search by email' })
  await field.fill(' bob ')

  router.history.push(`${LIST_ROUTE.initialPath}?email=bob`)
  // The page has read the new URL search once it asks for that email's contacts.
  await expect.poll(() => requested).toContain('bob')
  await expect.element(field).toHaveValue(' bob ')
})

test('the email in the URL search filters the request and fills the field', async () => {
  const requested: (string | null)[] = []
  worker.use(
    handleSiteContactsList(({ request }) => {
      requested.push(new URL(request.url).searchParams.get('email'))
      return HttpResponse.json(page([BOB], 1))
    }),
  )

  const { screen } = await renderWithRouter(
    <ContactsListPage />,
    withSearch(LIST_ROUTE, { email: 'bob' }),
  )

  await expect.element(screen.getByText('bob@example.com')).toBeInTheDocument()
  await expect.element(screen.getByRole('textbox', { name: 'Search by email' })).toHaveValue('bob')
  expect(requested).toEqual(['bob'])
})

test('the tag and the country in the URL search filter the request and fill the filters', async () => {
  const requested: { tag: string | null; country: string | null }[] = []
  worker.use(
    handleSiteContactsList(({ request }) => {
      const params = new URL(request.url).searchParams
      requested.push({ tag: params.get('tag'), country: params.get('country') })
      return HttpResponse.json(page([ALICE], 1))
    }),
    // The Tag of the link is past the Tags the filter fetched: it still shows.
    handleSiteTagsList({
      body: page([{ id: testId(1), name: 'beta', createdAt: TIMESTAMPS.createdAt }], 1),
    }),
  )

  const { screen } = await renderWithRouter(
    <ContactsListPage />,
    withSearch(LIST_ROUTE, { tag: 'vip', country: 'GB' }),
  )

  await expect.element(screen.getByText('alice@example.com')).toBeInTheDocument()
  expect(requested).toEqual([{ tag: 'vip', country: 'GB' }])
  await expect.element(screen.getByRole('combobox', { name: 'Filter by tag' })).toHaveValue('vip')
})

test('removing one active filter keeps the other filters and resets the page, even with no matches', async () => {
  worker.use(handleSiteContactsList({ body: page([], 0) }))
  const { screen, router } = await renderWithRouter(
    <ContactsListPage />,
    withSearch(LIST_ROUTE, { email: 'bob', country: 'GB', tag: 'vip', page: '2' }),
  )
  await expect.element(screen.getByText('Country: United Kingdom')).toBeVisible()
  await screen.getByRole('button', { name: 'Remove Country: United Kingdom' }).click()
  await expect.poll(() => router.state.location.search).toEqual({ email: 'bob', tag: 'vip' })
  await expect.element(screen.getByText('Tag: vip')).not.toBeInTheDocument()
  await expect.element(screen.getByRole('combobox', { name: 'Filter by tag' })).toHaveValue('vip')
  await expect
    .element(screen.getByRole('button', { name: 'Clear filters', exact: true }))
    .toBeEnabled()
})

test('the contact search moves above the filter reset and Refresh on narrow screens', async () => {
  const { innerWidth, innerHeight } = window
  worker.use(handleSiteContactsList({ body: page([BOB]) }))
  const { screen } = await renderWithRouter(
    <ContactsListPage />,
    withSearch(LIST_ROUTE, { tag: 'vip', country: 'GB' }),
  )
  await expect.element(screen.getByText('bob@example.com')).toBeVisible()
  const search = screen.getByRole('textbox', { name: 'Search by email' }).element()
  const filter = screen.getByRole('button', { name: 'Clear filters' }).element()
  const actions = screen.getByRole('button', { name: 'Refresh' }).element()
  try {
    await browserPage.viewport(390, 800)
    await expect
      .poll(() => search.getBoundingClientRect().bottom <= filter.getBoundingClientRect().top)
      .toBe(true)
    expect(filter.getBoundingClientRect().top).toBeLessThan(actions.getBoundingClientRect().bottom)
    expect(actions.getBoundingClientRect().top).toBeLessThan(filter.getBoundingClientRect().bottom)
    await browserPage.viewport(1280, 800)
    await expect
      .poll(() => search.getBoundingClientRect().bottom > filter.getBoundingClientRect().top)
      .toBe(true)
  } finally {
    await browserPage.viewport(innerWidth, innerHeight)
  }
})

test('overflowing active filters scroll while the clear action stays available', async () => {
  worker.use(handleSiteContactsList({ body: page([], 0) }))
  const { screen, router } = await renderWithRouter(
    <Box w={220}>
      <ContactsListPage />
    </Box>,
    withSearch(LIST_ROUTE, { country: 'GS', tag: 'vip' }),
  )
  // The toolbar's icons are all in place (Export CSV waits for the Workspace's permissions).
  await expect.element(screen.getByRole('button', { name: 'Export CSV' })).toBeVisible()
  const clear = screen.getByRole('button', { name: 'Clear filters' })
  const before = clear.element().getBoundingClientRect().left
  await screen.getByRole('button', { name: 'Scroll right' }).click()
  await expect
    .element(screen.getByRole('button', { name: 'Scroll left' }))
    .toHaveAttribute('tabindex', '0')
  expect(clear.element().getBoundingClientRect().left).toBe(before)
  await clear.click()
  await expect.poll(() => router.state.location.searchStr).toBe('')
  await expect.element(clear).toHaveAttribute('aria-disabled', 'true')
})

test('the country filter on the Country column shows the country of the URL search', async () => {
  worker.use(handleSiteContactsList({ body: page([ALICE], 1) }))

  const { screen } = await renderWithRouter(
    <ContactsListPage />,
    withSearch(LIST_ROUTE, { country: 'GB' }),
  )

  await expect.element(screen.getByText('alice@example.com')).toBeInTheDocument()
  await openFilter(screen, 'Filter by country')
  await expect
    .element(screen.getByRole('combobox', { name: 'Country' }))
    .toHaveValue('United Kingdom')
})

test('picking a tag puts it in the URL search and keeps the email search', async () => {
  worker.use(
    handleSiteContactsList({ body: page([ALICE], 1) }),
    handleSiteTagsList({
      body: page([{ id: testId(1), name: 'vip', createdAt: TIMESTAMPS.createdAt }], 1),
    }),
  )

  const { screen, router } = await renderWithRouter(
    <ContactsListPage />,
    withSearch(LIST_ROUTE, { email: 'ali', page: '2' }),
  )
  await expect.element(screen.getByText('alice@example.com')).toBeInTheDocument()
  await screen.getByRole('combobox', { name: 'Filter by tag' }).click()
  await screen.getByRole('option', { name: 'vip' }).click()

  await expect.poll(() => router.state.location.search).toEqual({ email: 'ali', tag: 'vip' })
})

test('a filter that matches nothing offers to clear it, not to create the first contact', async () => {
  worker.use(handleSiteContactsList({ body: page([], 0) }))

  const { screen } = await renderWithRouter(
    <ContactsListPage />,
    withSearch(LIST_ROUTE, { tag: 'vip' }),
  )

  await expect.element(screen.getByText('No contacts match')).toBeInTheDocument()
  await expect.element(screen.getByText('No contacts yet')).not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Add contact', exact: true }))
    .not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Clear filter', exact: true }))
    .toBeInTheDocument()
})

test('Clear filter in the zero-results state takes every filter out of the URL search', async () => {
  worker.use(handleSiteContactsList({ body: page([], 0) }))

  const { screen, router } = await renderWithRouter(
    <ContactsListPage />,
    withSearch(LIST_ROUTE, { email: 'bob', tag: 'vip', country: 'DE', page: '2' }),
  )
  await screen.getByRole('button', { name: 'Clear filter', exact: true }).click()

  await expect.poll(() => router.state.location.search).toEqual({})
})

// The CSV export of every contact is offered with contacts:export, and opens the column choice.
test('Export CSV opens the choice of columns', async () => {
  worker.use(handleSiteContactsList({ body: page([BOB]) }))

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
    handleSiteWorkspacesList({ body: [workspace({ permissions: [] })] }),
    handleSiteContactsList({ body: page([BOB]) }),
  )

  const { screen } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)

  await expect.element(screen.getByText('bob@example.com')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Refresh' })).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Export CSV' })).not.toBeInTheDocument()
})

test('the reset clears an email that is still being typed', async () => {
  worker.use(handleSiteContactsList({ body: page([BOB]) }))
  const { screen, router } = await renderWithRouter(<ContactsListPage />, LIST_ROUTE)
  await expect.element(screen.getByText('bob@example.com')).toBeVisible()
  const input = screen.getByRole('textbox', { name: 'Search by email' })
  const reset = screen.getByRole('button', { name: 'Clear filters', exact: true })
  await expect.element(reset).toHaveAttribute('aria-disabled', 'true')
  await input.fill('bob')
  await reset.click()
  await expect.element(input).toHaveValue('')
  await expect.element(reset).toHaveAttribute('aria-disabled', 'true')
  await new Promise<void>((resolve) => {
    setTimeout(resolve, 350)
  })
  expect(router.state.location.searchStr).toBe('')
})
