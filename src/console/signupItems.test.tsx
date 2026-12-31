import { http, HttpResponse } from 'msw'
import type { PathParams } from 'msw'
import { beforeEach, expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import { SignupItemKind, StaffPermission } from '../generated/staff-orval/models.ts'
import type {
  StaffSignupItemInput,
  StaffSignupItemResource,
  StaffSignupItemUpdate,
  StaffSignupItemOrder,
  StaffSignupItemVersion,
} from '../generated/staff-orval/models.ts'
import {
  getStaffSignUpItemsGetMockHandler,
  getStaffSignUpItemsListVersionsMockHandler,
  getStaffSignUpItemsListMockHandler,
} from '../generated/staff-orval/staffmember-signup-items/staffmember-signup-items.msw.ts'
import {
  getStaffSignUpItemOrderReplaceUrl,
  getStaffSignUpItemsCreateUrl,
  getStaffSignUpItemsGetUrl,
  getStaffSignUpItemsListUrl,
  getStaffSignUpItemsListVersionsUrl,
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
import { idle } from '../test/queryClients.ts'
import { recording, requestTarget } from '../test/recording.ts'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { requestGate } from '../test/requestGate.ts'
import { routeMount } from '../test/routeMount.ts'
import { signedInStaff } from '../test/staffSession.ts'
import { worker } from '../test/worker.ts'
import { ConsoleSignupItemPage } from './signupItem.tsx'
import { ConsoleSignupItemsPage, NewSignupItemModal } from './signupItems.tsx'
import { SignupItemsNotice } from './SignupItemsNotice.tsx'

const LIST = routeMount(consoleSignupItemsRoute)
const ITEM = routeMount(consoleSignupItemRoute, { itemId: testId(7) })
const NEW = routeMount(newSignupItemRoute).initialPath

const TERMS_LINE =
  'I agree to the [Terms of service](https://example.com/terms/2026-01-01) and the [Rules](https://example.com/rules/2026-01-01)'

async function renderList(initialPath = LIST.initialPath) {
  return renderWithRouter(<ConsoleSignupItemsPage />, {
    ...LIST,
    initialPath,
    destinations: [{ route: newSignupItemRoute, ui: <NewSignupItemModal /> }],
  })
}

beforeEach(() => {
  worker.use(signedInStaff())
})

function item(over: Partial<StaffSignupItemResource> = {}): StaffSignupItemResource {
  return { ...lineless(over), currentVersion: version(1, TERMS_LINE), ...over }
}

// An item from before items had a line (ADR 0407).
function lineless(over: Partial<StaffSignupItemResource> = {}): StaffSignupItemResource {
  return {
    id: testId(7),
    key: 'terms',
    kind: SignupItemKind.required_acceptance,
    position: 1,
    mailingsConsent: false,
    createdAt: '2026-10-01T00:00:00Z',
    ...over,
  }
}

function version(number: number, line: string): StaffSignupItemVersion {
  return {
    number,
    line,
    createdAt: '2026-10-01T00:00:00Z',
    createdBy: { id: testId(1), email: 'staff@sphericon.test' },
  }
}

// The item page reads the item and the versions of its line.
function serveItem(body: StaffSignupItemResource, versions: StaffSignupItemVersion[] = []) {
  worker.use(
    getStaffSignUpItemsGetMockHandler(body),
    getStaffSignUpItemsListVersionsMockHandler({ items: versions }),
  )
}

test('lists the items with their line, or that they have none', async () => {
  worker.use(
    getStaffSignUpItemsListMockHandler({
      items: [
        item(),
        lineless({
          id: testId(8),
          key: 'news',
          kind: SignupItemKind.optional_consent,
          mailingsConsent: true,
        }),
      ],
    }),
  )

  const { screen } = await renderWithRouter(<ConsoleSignupItemsPage />, LIST)

  await expect
    .element(screen.getByRole('cell', { name: 'I agree to the Terms of service and the Rules' }))
    .toBeInTheDocument()
  await expectAccessible()
  await expect.element(screen.getByRole('cell', { name: 'No line' })).toBeInTheDocument()
  await expect.element(screen.getByText('Mailings consent', { exact: true })).toBeInTheDocument()
})

test('moving an item sends the new order of every item', async () => {
  const orders: string[][] = []
  const items = [
    item(),
    item({ id: testId(8), key: 'privacy', position: 2 }),
    item({ id: testId(9), key: 'news', position: 3 }),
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

  await screen.getByRole('button', { name: 'Move terms down' }).click()

  await expect.poll(() => orders).toEqual([[testId(8), testId(7), testId(9)]])
  expect(router.state.location.pathname).toBe(LIST.initialPath)
  await expect.element(screen.getByRole('button', { name: 'Move terms up' })).toBeDisabled()
  await expect.element(screen.getByRole('button', { name: 'Move news down' })).toBeDisabled()
})

test('adding an item sends it and opens it', async () => {
  const sent: StaffSignupItemInput[] = []
  worker.use(
    getStaffSignUpItemsListMockHandler({ items: [] }),
    http.post<PathParams, StaffSignupItemInput>(
      getStaffSignUpItemsCreateUrl(),
      recording(
        sent,
        item({ id: testId(9), key: 'news', kind: SignupItemKind.optional_consent }),
        201,
      ),
    ),
  )
  const { screen, router } = await renderList()

  await screen.getByRole('link', { name: 'Add sign-up item' }).first().click()
  expect(router.state.location.pathname).toBe(NEW)
  await screen.getByLabelText('Key').fill('news')
  await screen
    .getByRole('textbox', { name: 'Line' })
    .fill('I want [news](https://example.com/news)')
  await screen.getByRole('combobox', { name: 'Kind' }).click()
  await screen.getByRole('option', { name: 'Optional consent' }).click()
  await screen.getByLabelText('Consent to the mailings').click()
  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Add sign-up item' }).click()

  await expect
    .poll(() => sent)
    .toEqual([
      {
        key: 'news',
        line: 'I want [news](https://example.com/news)',
        kind: SignupItemKind.optional_consent,
        mailingsConsent: true,
      },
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

  await screen.getByRole('link', { name: 'Add sign-up item' }).first().click()
  // Enter submits from the field: the error a blur shows moves the button away from a click.
  await screen.getByLabelText('Key').click()
  await userEvent.keyboard('{Enter}')

  await Promise.all(
    [
      screen.getByRole('textbox', { name: 'Key' }),
      screen.getByRole('textbox', { name: 'Line' }),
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

// What a line may hold is the server's to refuse: its refusal shows under the field.
test('a line the server refuses shows why under the field', async () => {
  serveItem(item())
  worker.use(
    http.patch<{ signUpItemId: string }, StaffSignupItemUpdate>(
      getStaffSignUpItemsUpdateUrl(':signUpItemId'),
      () =>
        problem(400, {
          detail: 'a link must be a full https address',
          errors: { line: ['a link must be a full https address'] },
        }),
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleSignupItemPage />, ITEM)

  await screen.getByRole('textbox', { name: 'Line' }).fill('[Terms](http://example.com/terms)')
  await screen.getByRole('button', { name: 'Save line' }).click()

  await expect
    .element(screen.getByRole('textbox', { name: 'Line' }))
    .toHaveAccessibleDescription(/a link must be a full https address/)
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

// An item from before items had a line (ADR 0407) gets its first one here.
test('a line is previewed as people see it, saved, and listed as a version', async () => {
  const updates: StaffSignupItemUpdate[] = []
  let stored = lineless()
  let versions: StaffSignupItemVersion[] = []
  worker.use(
    http.get<{ signUpItemId: string }>(getStaffSignUpItemsGetUrl(':signUpItemId'), () =>
      HttpResponse.json(stored),
    ),
    http.get<{ signUpItemId: string }>(getStaffSignUpItemsListVersionsUrl(':signUpItemId'), () =>
      HttpResponse.json({ items: versions }),
    ),
    http.patch<{ signUpItemId: string }, StaffSignupItemUpdate>(
      getStaffSignUpItemsUpdateUrl(':signUpItemId'),
      async ({ request }) => {
        const body = await request.json()
        updates.push(body)
        const saved = version(1, body.line ?? '')
        versions = [saved]
        stored = item({ currentVersion: saved })
        return HttpResponse.json(stored)
      },
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleSignupItemPage />, ITEM)
  await expect.element(screen.getByRole('button', { name: 'No line' })).toBeVisible()

  await screen.getByRole('textbox', { name: 'Line' }).fill(TERMS_LINE)
  await expect
    .element(screen.getByRole('link', { name: 'Rules' }))
    .toHaveAttribute('href', 'https://example.com/rules/2026-01-01')
  await expectAccessible()
  await screen.getByRole('button', { name: 'Save line' }).click()

  await expect.poll(() => updates).toEqual([{ line: TERMS_LINE }])
  await expect
    .element(screen.getByRole('cell', { name: 'I agree to the Terms of service and the Rules' }))
    .toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'No line' })).not.toBeInTheDocument()
})

// A line runs to 1,000 characters: a link away asks before it is lost.
test('leaving a line half typed asks first', async () => {
  serveItem(item())
  const { screen, router } = await renderWithRouter(<ConsoleSignupItemPage />, ITEM)

  await screen.getByRole('textbox', { name: 'Line' }).fill('I agree to the')
  await screen.getByRole('link', { name: 'Sign-up items' }).click()

  await expect.element(screen.getByRole('dialog')).toBeVisible()
  expect(router.state.location.pathname).toBe(ITEM.initialPath)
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
    .element(dialog.getByText('leaves the sign-up form and the list', { exact: false }))
    .toBeInTheDocument()
  await expect.element(dialog.getByRole('button', { name: 'Delete' })).toBeDisabled()
  expect(deleteRequests).toEqual([])
  await dialog.getByLabelText('Type terms to confirm').fill('terms')
  await dialog.getByRole('button', { name: 'Delete' }).click()

  await expect.poll(() => deleteRequests).toEqual([`DELETE /ui-staff/sign-up-items/${testId(7)}`])
  await expect.poll(() => router.state.location.pathname).toBe(LIST.initialPath)
})

test('a deleted item is shown read-only', async () => {
  serveItem(item({ discardedAt: '2026-10-29T00:00:00Z' }), [version(1, 'I agreed to these terms')])

  const { screen } = await renderWithRouter(<ConsoleSignupItemPage />, ITEM)

  await expect.element(screen.getByText('Deleted', { exact: true })).toBeInTheDocument()
  await expect
    .element(screen.getByText('I agreed to these terms', { exact: true }))
    .toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Delete' })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('textbox', { name: 'Line' })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Save line' })).not.toBeInTheDocument()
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
  await screen.getByRole('textbox', { name: 'Line' }).fill('Terms')
  await screen.getByRole('combobox', { name: 'Kind' }).click()
  await screen.getByRole('option', { name: 'Optional consent' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Add sign-up item' }).click()
  await leaveBeforeAnswer({ gate, router, queryClient })
  expect(router.state.location.pathname).toBe('/elsewhere')
})

// Every page of the Staff console carries the notice in its banner.
test('the Staff console warns of each item without a line until it has one', async () => {
  let items = [
    lineless(),
    item({ id: testId(8), key: 'news' }),
    lineless({ id: testId(9), key: 'offers' }),
  ]
  worker.use(http.get(getStaffSignUpItemsListUrl(), () => HttpResponse.json({ items })))
  const { screen, queryClient } = await renderWithRouter(<SignupItemsNotice />)

  const notice = screen.getByRole('alert', { name: 'Sign-up items without a line' })
  await expect.element(notice.getByText('terms and offers', { exact: false })).toBeVisible()
  await expect
    .element(notice.getByRole('link', { name: 'Open sign-up items' }))
    .toHaveAttribute('href', LIST.initialPath)
  await expect.element(notice.getByRole('button')).not.toBeInTheDocument()
  await expectAccessible()

  items = [item()]
  await queryClient.invalidateQueries()
  await expect.element(notice).not.toBeInTheDocument()
})

test('the warning is not read for Staff who may not read the items', async () => {
  worker.use(signedInStaff([StaffPermission.instance_settingsread]))
  const reads: string[] = []
  worker.use(
    http.get(getStaffSignUpItemsListUrl(), ({ request }) => {
      reads.push(requestTarget(request))
      return HttpResponse.json({ items: [lineless()] })
    }),
  )
  const { screen } = await renderWithRouter(<SignupItemsNotice />)
  await idle()

  await expect.element(screen.getByRole('alert')).not.toBeInTheDocument()
  expect(reads).toEqual([])
})
