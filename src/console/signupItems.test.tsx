import { http, HttpResponse } from 'msw'
import type { PathParams } from 'msw'
import { beforeEach, expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import { SignupItemKind, StaffPermission } from '../generated/staff-orval/models.ts'
import type {
  StaffLegalDocumentVersion,
  StaffSignupItemInput,
  StaffSignupItemResource,
  StaffSignupItemUpdate,
  StaffSignupItemOrder,
  StaffLegalDocumentDraftInput,
  StaffLegalDocumentPublishInput,
} from '../generated/staff-orval/models.ts'
import { getStaffMeGetMockHandler } from '../generated/staff-orval/staff-member/staff-member.msw.ts'
import {
  getStaffSignUpItemsGetMockHandler,
  getStaffSignUpItemsListVersionsMockHandler,
  getStaffSignUpItemsListMockHandler,
} from '../generated/staff-orval/staffmember-signup-items/staffmember-signup-items.msw.ts'
import {
  getStaffSignUpItemOrderReplaceUrl,
  getStaffSignUpItemsCreateUrl,
  getStaffSignUpItemsGetUrl,
  getStaffSignUpItemsSaveDraftUrl,
  getStaffSignUpItemsListVersionsUrl,
  getStaffSignUpItemsCreateVersionUrl,
  getStaffSignUpItemsUpdateUrl,
  getStaffSignUpItemsDeleteUrl,
} from '../generated/staff-orval/staffmember-signup-items/staffmember-signup-items.ts'
import { Route as newSignupItemRoute } from '../routes/console/_authed/sign-up-items.new.tsx'
import { Route as consoleSignupItemsRoute } from '../routes/console/_authed/sign-up-items.tsx'
import { Route as consoleSignupItemRoute } from '../routes/console/_authed/sign-up-items_.$itemId.tsx'
import { expectAccessible } from '../test/expectAccessible.ts'
import { leaveBeforeAnswer } from '../test/leaveBeforeAnswer.ts'
import { testId } from '../test/payloads.ts'
import { staffProblem as problem } from '../test/problem.ts'
import { recording, requestTarget } from '../test/recording.ts'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { requestGate } from '../test/requestGate.ts'
import { routeMount } from '../test/routeMount.ts'
import { signedInStaff } from '../test/staffSession.ts'
import { worker } from '../test/worker.ts'
import { ConsoleSignupItemPage } from './signupItem.tsx'
import { ConsoleSignupItemsPage, NewSignupItemModal } from './signupItems.tsx'

const LIST = routeMount(consoleSignupItemsRoute)
const ITEM = routeMount(consoleSignupItemRoute, { itemId: testId(7) })
const NEW = routeMount(newSignupItemRoute).initialPath

async function renderList(initialPath = LIST.initialPath) {
  return renderWithRouter(<ConsoleSignupItemsPage />, {
    ...LIST,
    initialPath,
    destinations: [{ route: newSignupItemRoute, ui: <NewSignupItemModal /> }],
  })
}

beforeEach(() => {
  worker.use(
    getStaffMeGetMockHandler({
      id: testId(1),
      email: 'staff@sphericon.test',
      permissions: Object.values(StaffPermission),
    }),
  )
})

function item(over: Partial<StaffSignupItemResource> = {}): StaffSignupItemResource {
  return {
    id: testId(7),
    key: 'terms',
    title: 'Terms of service',
    kind: SignupItemKind.required_acceptance,
    position: 1,
    mailingsConsent: false,
    draft: '',
    createdAt: '2026-10-01T00:00:00Z',
    ...over,
  }
}

function version(label: string, email = 'staff@sphericon.test'): StaffLegalDocumentVersion {
  return { label, publishedAt: '2026-10-01T00:00:00Z', publishedBy: { id: testId(1), email } }
}

// The item page reads the item and its published versions.
function serveItem(body: StaffSignupItemResource, versions: StaffLegalDocumentVersion[] = []) {
  worker.use(
    getStaffSignUpItemsGetMockHandler(body),
    getStaffSignUpItemsListVersionsMockHandler({ items: versions }),
  )
}

test('lists the items with their current version, or that none is published', async () => {
  worker.use(
    getStaffSignUpItemsListMockHandler({
      items: [
        item({ currentVersion: version('2026-10') }),
        item({
          id: testId(8),
          key: 'news',
          title: 'News',
          kind: SignupItemKind.optional_consent,
          mailingsConsent: true,
        }),
      ],
    }),
  )

  const { screen } = await renderWithRouter(<ConsoleSignupItemsPage />, LIST)

  await expect.element(screen.getByText('Terms of service', { exact: true })).toBeInTheDocument()
  await expectAccessible()
  await expect.element(screen.getByText('2026-10', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Not published', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Mailings consent', { exact: true })).toBeInTheDocument()
})

test('moving an item sends the new order of every item', async () => {
  const orders: string[][] = []
  const items = [
    item(),
    item({ id: testId(8), key: 'privacy', title: 'Privacy notice', position: 2 }),
    item({ id: testId(9), key: 'news', title: 'News', position: 3 }),
  ]
  worker.use(
    getStaffSignUpItemsListMockHandler({ items }),
    http.put<PathParams, StaffSignupItemOrder>(
      getStaffSignUpItemOrderReplaceUrl(),
      async ({ request }) => {
        const { ids } = await request.json()
        orders.push(ids)
        return HttpResponse.json({ items })
      },
    ),
  )
  const { screen, router } = await renderWithRouter(<ConsoleSignupItemsPage />, LIST)

  await screen.getByRole('button', { name: 'Move Terms of service down' }).click()

  await expect.poll(() => orders).toEqual([[testId(8), testId(7), testId(9)]])
  expect(router.state.location.pathname).toBe(LIST.initialPath)
  await expect
    .element(screen.getByRole('button', { name: 'Move Terms of service up' }))
    .toBeDisabled()
  await expect.element(screen.getByRole('button', { name: 'Move News down' })).toBeDisabled()
})

test('adding an item sends it and opens it', async () => {
  const sent: StaffSignupItemInput[] = []
  worker.use(
    getStaffSignUpItemsListMockHandler({ items: [] }),
    http.post<PathParams, StaffSignupItemInput>(
      getStaffSignUpItemsCreateUrl(),
      recording(
        sent,
        item({ id: testId(9), key: 'news', title: 'News', kind: SignupItemKind.optional_consent }),
        201,
      ),
    ),
  )
  const { screen, router } = await renderList()

  await screen.getByRole('link', { name: 'Add sign-up item' }).click()
  expect(router.state.location.pathname).toBe(NEW)
  await screen.getByLabelText('Key').fill('news')
  await screen.getByLabelText('Title').fill('News')
  await screen.getByRole('combobox', { name: 'Kind' }).click()
  await screen.getByRole('option', { name: 'Optional consent' }).click()
  await screen.getByLabelText('Consent to the mailings').click()
  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Add sign-up item' }).click()

  await expect
    .poll(() => sent)
    .toEqual([
      { key: 'news', title: 'News', kind: SignupItemKind.optional_consent, mailingsConsent: true },
    ])
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(routeMount(consoleSignupItemRoute, { itemId: testId(9) }).initialPath)
})

test('an item is checked against the contract before it is sent', async () => {
  const sent: unknown[] = []
  worker.use(
    getStaffSignUpItemsListMockHandler({ items: [] }),
    http.post<PathParams, StaffSignupItemInput>(
      getStaffSignUpItemsCreateUrl(),
      recording(sent, item(), 201),
    ),
  )
  const { screen } = await renderList()

  await screen.getByRole('link', { name: 'Add sign-up item' }).click()
  // Enter submits from the field: the error a blur shows moves the button away from a click.
  await screen.getByLabelText('Title').click()
  await userEvent.keyboard('{Enter}')

  await Promise.all(
    [
      screen.getByRole('textbox', { name: 'Key' }),
      screen.getByRole('textbox', { name: 'Title' }),
      screen.getByRole('combobox', { name: 'Kind' }),
    ].map(async (field) => {
      await expect.element(field).toHaveAccessibleDescription(/This field is required/)
    }),
  )
  await screen.getByLabelText('Key').fill('Not A Key')
  await userEvent.keyboard('{Enter}')
  await expect.element(screen.getByText(/match pattern/)).toBeInTheDocument()
  expect(sent).toEqual([])
})

// A title of spaces is the server's to refuse (it trims what was typed): its refusal shows under
// the field.
test('a title the server refuses shows under the field', async () => {
  worker.use(
    getStaffSignUpItemsListMockHandler({ items: [] }),
    http.post<PathParams, StaffSignupItemInput>(getStaffSignUpItemsCreateUrl(), () =>
      problem(400, {
        detail: 'The title is blank',
        errors: { title: ['Enter a title'] },
      }),
    ),
  )
  const { screen } = await renderList()

  await screen.getByRole('link', { name: 'Add sign-up item' }).click()
  await screen.getByLabelText('Key').fill('news')
  await screen.getByLabelText('Title').fill('   ')
  await screen.getByRole('combobox', { name: 'Kind' }).click()
  await screen.getByRole('option', { name: 'Notice' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Add sign-up item' }).click()

  await expect
    .element(screen.getByRole('textbox', { name: 'Title' }))
    .toHaveAccessibleDescription(/Enter a title/)
})

test('the address of a new item opens the form over the list, and closing returns', async () => {
  worker.use(getStaffSignUpItemsListMockHandler({ items: [item()] }))
  const { screen, router } = await renderList(NEW)

  const dialog = screen.getByRole('dialog', { name: 'Add an item' })
  await expect.element(dialog.getByLabelText('Key')).toBeVisible()
  await expect.element(screen.getByText('Terms of service', { exact: true })).toBeInTheDocument()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Close' }).click()

  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
  expect(router.state.location.pathname).toBe(LIST.initialPath)
})

test('tells a Staff member who may not add items so at the address of a new item', async () => {
  worker.use(
    signedInStaff([StaffPermission.signup_itemsread]),
    getStaffSignUpItemsListMockHandler({ items: [] }),
  )
  const { screen } = await renderList(NEW)

  const dialog = screen.getByRole('dialog', { name: 'Add an item' })
  await expect
    .element(
      dialog.getByText('You do not have permission to add this. A Staff member who can grant', {
        exact: false,
      }),
    )
    .toBeVisible()
  await expect.element(dialog.getByRole('textbox')).not.toBeInTheDocument()
  await expectAccessible()
})

test('saving the draft sends its Markdown, and the preview renders it', async () => {
  const drafts: string[] = []
  // The item is read again after the save, with the draft it stored.
  let stored = item()
  worker.use(
    http.get<{ signUpItemId: string }>(getStaffSignUpItemsGetUrl(':signUpItemId'), () =>
      HttpResponse.json(stored),
    ),
    getStaffSignUpItemsListVersionsMockHandler({ items: [] }),
    http.put<{ signUpItemId: string }, StaffLegalDocumentDraftInput>(
      getStaffSignUpItemsSaveDraftUrl(':signUpItemId'),
      async ({ request }) => {
        const { draft } = await request.json()
        drafts.push(draft)
        stored = item({ draft })
        return HttpResponse.json(stored)
      },
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleSignupItemPage />, ITEM)
  // No draft is written yet: the editor starts blank, which is none to publish.
  await expect.element(screen.getByLabelText('Draft')).toHaveValue('')
  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeDisabled()

  await screen.getByLabelText('Draft').fill('## Using the service')
  await screen.getByRole('button', { name: 'Save draft' }).click()
  await screen.getByRole('tab', { name: 'Preview' }).click()

  await expect.poll(() => drafts).toEqual(['## Using the service'])
  await expect
    .element(screen.getByRole('heading', { name: 'Using the service' }))
    .toBeInTheDocument()
  // The saved draft is the editor's new start: it can be published.
  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeEnabled()
  await expect
    .element(screen.getByText('Save the draft first: publishing takes the saved text'))
    .not.toBeInTheDocument()
})

// A new version is published at once, and the history shows it.
test('publishing a version sends the label at once and lists it', async () => {
  const labels: string[] = []
  let stored = item({ draft: '# Terms' })
  let versions: StaffLegalDocumentVersion[] = []
  worker.use(
    http.get<{ signUpItemId: string }>(getStaffSignUpItemsGetUrl(':signUpItemId'), () =>
      HttpResponse.json(stored),
    ),
    http.get<{ signUpItemId: string }>(getStaffSignUpItemsListVersionsUrl(':signUpItemId'), () =>
      HttpResponse.json({ items: versions }),
    ),
    http.post<{ signUpItemId: string }, StaffLegalDocumentPublishInput>(
      getStaffSignUpItemsCreateVersionUrl(':signUpItemId'),
      async ({ request }) => {
        const { label } = await request.json()
        labels.push(label)
        stored = { ...stored, currentVersion: version(label) }
        versions = [version(label)]
        return HttpResponse.json(stored, { status: 201 })
      },
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleSignupItemPage />, ITEM)

  await screen.getByLabelText('Version label').fill('2026-10')
  await screen.getByRole('button', { name: 'Publish' }).click()

  await expect.poll(() => labels).toEqual(['2026-10'])
  await expect
    .element(screen.getByText('Current version: 2026-10', { exact: false }))
    .toBeInTheDocument()
  await expect.element(screen.getByRole('cell', { name: '2026-10' })).toBeInTheDocument()
})

test('a draft with unsaved edits cannot be published until it is saved', async () => {
  serveItem(item({ draft: '# Terms' }))
  const { screen } = await renderWithRouter(<ConsoleSignupItemPage />, ITEM)
  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeEnabled()

  await screen.getByLabelText('Draft').fill('# Terms, edited')

  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeDisabled()
  await expect
    .element(screen.getByText('Save the draft first: publishing takes the saved text'))
    .toBeInTheDocument()
})

test('a label the item already has is refused with the reason', async () => {
  serveItem(item({ kind: SignupItemKind.notice, draft: '# Terms' }))
  worker.use(
    http.post<{ signUpItemId: string }, StaffLegalDocumentPublishInput>(
      getStaffSignUpItemsCreateVersionUrl(':signUpItemId'),
      () =>
        problem(400, {
          detail: 'this item already has a version with this label',
          errors: { label: ['this item already has a version with this label'] },
        }),
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleSignupItemPage />, ITEM)

  await screen.getByLabelText('Version label').fill('v1')
  await screen.getByRole('button', { name: 'Publish' }).click()

  await expect
    .element(screen.getByText('this item already has a version with this label'))
    .toBeInTheDocument()
})

test('lists every published version with its label, publisher and time', async () => {
  serveItem(item({ currentVersion: version('v2') }), [
    version('v2', 'ada@sphericon.test'),
    version('v1', 'staff@sphericon.test'),
  ])

  const { screen } = await renderWithRouter(<ConsoleSignupItemPage />, ITEM)

  await expect.element(screen.getByRole('cell', { name: 'v2' })).toBeInTheDocument()
  await expect.element(screen.getByRole('cell', { name: 'ada@sphericon.test' })).toBeInTheDocument()
  await expect.element(screen.getByRole('cell', { name: 'v1' })).toBeInTheDocument()
  await expect
    .element(screen.getByRole('cell', { name: 'staff@sphericon.test' }))
    .toBeInTheDocument()
})

test('retitling sends the new title', async () => {
  const updates: StaffSignupItemUpdate[] = []
  serveItem(item())
  worker.use(
    http.patch<{ signUpItemId: string }, StaffSignupItemUpdate>(
      getStaffSignUpItemsUpdateUrl(':signUpItemId'),
      async ({ request }) => {
        const body = await request.json()
        updates.push(body)
        return HttpResponse.json(item({ title: body.title ?? 'Terms of service' }))
      },
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleSignupItemPage />, ITEM)

  await screen.getByLabelText('Title').fill('Terms of use')
  await screen.getByRole('button', { name: 'Save title' }).click()

  await expect.poll(() => updates).toEqual([{ title: 'Terms of use' }])
})

// A delete cannot be undone, so it takes the additional confirmation (docs/standards/ui.md,
// "Deleting"): the item's key is typed before the button enables.
test('deleting asks for the key first, then goes back to the list', async () => {
  const deleteRequests: string[] = []
  serveItem(item())
  worker.use(
    http.delete<{ signUpItemId: string }>(
      getStaffSignUpItemsDeleteUrl(':signUpItemId'),
      ({ request }) => {
        deleteRequests.push(requestTarget(request))
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )
  const { screen, router } = await renderWithRouter(<ConsoleSignupItemPage />, ITEM)

  await screen.getByRole('button', { name: 'Sign-up item actions' }).click()
  await screen.getByRole('menuitem', { name: 'Delete' }).click()
  const dialog = screen.getByRole('dialog')
  await expect
    .element(dialog.getByText('leaves the sign-up form, its public page', { exact: false }))
    .toBeInTheDocument()
  await expect.element(dialog.getByRole('button', { name: 'Delete' })).toBeDisabled()
  expect(deleteRequests).toEqual([])
  await dialog.getByLabelText('Type terms to confirm').fill('terms')
  await dialog.getByRole('button', { name: 'Delete' }).click()

  await expect.poll(() => deleteRequests).toEqual([`DELETE /staff/sign-up-items/${testId(7)}`])
  await expect.poll(() => router.state.location.pathname).toBe(LIST.initialPath)
})

test('a deleted item is shown read-only', async () => {
  serveItem(item({ discardedAt: '2026-10-29T00:00:00Z' }), [version('2026-10')])

  const { screen } = await renderWithRouter(<ConsoleSignupItemPage />, ITEM)

  await expect.element(screen.getByText('Deleted', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('2026-10', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Delete' })).not.toBeInTheDocument()
  await expect.element(screen.getByLabelText('Title')).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Save draft' })).not.toBeInTheDocument()
})

test('an optional consent is marked as the mailings consent', async () => {
  const marks: (boolean | undefined)[] = []
  serveItem(item({ kind: SignupItemKind.optional_consent, key: 'news' }))
  worker.use(
    http.patch<{ signUpItemId: string }, StaffSignupItemUpdate>(
      getStaffSignUpItemsUpdateUrl(':signUpItemId'),
      async ({ request }) => {
        const { mailingsConsent } = await request.json()
        marks.push(mailingsConsent)
        return HttpResponse.json(
          item({
            kind: SignupItemKind.optional_consent,
            key: 'news',
            mailingsConsent: mailingsConsent ?? false,
          }),
        )
      },
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleSignupItemPage />, ITEM)

  await screen.getByRole('switch', { name: 'Consent to the mailings' }).click()

  await expect.poll(() => marks).toEqual([true])
})

test('the empty list offers Add sign-up item at its address, under the header one', async () => {
  worker.use(getStaffSignUpItemsListMockHandler({ items: [] }))
  const { screen } = await renderList()
  await expect.element(screen.getByText('No sign-up items yet')).toBeVisible()

  const links = screen.getByRole('link', { name: 'Add sign-up item' })
  await expect.element(links.last()).toHaveAttribute('href', NEW)
  expect(links.first().element()).not.toBe(links.last().element())
})

test('the empty list offers no Add to who has none in the header', async () => {
  worker.use(
    getStaffSignUpItemsListMockHandler({ items: [] }),
    signedInStaff([StaffPermission.signup_itemsread]),
  )
  const { screen } = await renderList()
  await expect.element(screen.getByText('No sign-up items yet')).toBeVisible()

  await expect
    .element(screen.getByRole('link', { name: 'Add sign-up item' }))
    .not.toBeInTheDocument()
})

test('a success that arrives after the person left does not pull them back', async () => {
  worker.use(getStaffSignUpItemsListMockHandler({ items: [] }))
  const gate = requestGate()
  worker.use(
    http.post(getStaffSignUpItemsCreateUrl(), async () => {
      await gate.hold()
      return HttpResponse.json(item(), { status: 201 })
    }),
  )
  const { screen, router, queryClient } = await renderList(NEW)
  await screen.getByLabelText('Key').fill('terms')
  await screen.getByLabelText('Title').fill('Terms')
  await screen.getByRole('combobox', { name: 'Kind' }).click()
  await screen.getByRole('option', { name: 'Optional consent' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Add sign-up item' }).click()
  await leaveBeforeAnswer({ gate, router, queryClient })
  expect(router.state.location.pathname).toBe('/elsewhere')
})
