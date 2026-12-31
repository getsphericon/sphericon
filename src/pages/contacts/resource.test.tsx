import { useQuery } from '@tanstack/react-query'
import { Outlet } from '@tanstack/react-router'
import { http, HttpResponse } from 'msw'
import type { HttpResponseResolver } from 'msw'
import type { ReactElement } from 'react'
import { beforeEach, expect, test, vi } from 'vitest'
import { userEvent } from 'vitest/browser'

import {
  SiteContactFieldsAsIs as zSiteContactFieldsAsIs,
  SiteUpdateContactInput as zSiteUpdateContactInput,
} from '../../generated/site-orval/forms.ts'
import type {
  DestinationConfirmation,
  SiteContactFieldsAsIs,
  SiteContactResource,
  SiteCreateContactInput,
  SiteUpdateContactInput,
} from '../../generated/site-orval/models.ts'
import { getSiteContactConsentsGetMockHandler } from '../../generated/site-orval/site-consent/site-consent.msw.ts'
import { getSiteContactConsentsGetUrl } from '../../generated/site-orval/site-consent/site-consent.ts'
import {
  getSiteContactEnrollmentsListMockHandler,
  getSiteContactsCreateMockHandler,
  getSiteContactsGetMockHandler,
  getSiteContactSegmentsListMockHandler,
} from '../../generated/site-orval/site-contacts/site-contacts.msw.ts'
import {
  getSiteContactsCreateUrl,
  getSiteContactsGetQueryOptions,
  getSiteContactsGetUrl,
  getSiteContactsListQueryOptions,
  getSiteContactsListUrl,
  getSiteContactsUpdateUrl,
} from '../../generated/site-orval/site-contacts/site-contacts.ts'
import { getSiteCustomFieldsListMockHandler } from '../../generated/site-orval/site-custom-fields/site-custom-fields.msw.ts'
import { getSiteTagsListMockHandler } from '../../generated/site-orval/site-tags/site-tags.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as contactsRoute } from '../../routes/workspaces/$workspaceId/contacts.tsx'
import { Route as newContactRoute } from '../../routes/workspaces/$workspaceId/contacts/new.tsx'
import { Route as contactsEditRoute } from '../../routes/workspaces/$workspaceId/contacts_/$contactId/edit.tsx'
import { Route as contactsDetailRoute } from '../../routes/workspaces/$workspaceId/contacts_/$contactId/index.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { leaveBeforeAnswer } from '../../test/leaveBeforeAnswer.ts'
import {
  channelConsent,
  contactConsent,
  page,
  TIMESTAMPS,
  testId,
  NO_CONDITION_TESTS,
  NO_CONTACT_FIELDS,
  workspace,
} from '../../test/payloads.ts'
import { recording, requestTarget } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { ContactDetailPage } from './detail.tsx'
import { ContactEditPage, NewContactModal } from './resource.tsx'

// The form's tags field suggests the workspace's existing tags; the Contact's page, which a typo is
// asked about on, names its Segments and Automations.
beforeEach(() => {
  worker.use(
    getSiteTagsListMockHandler(page([{ id: testId(1), name: 'vip', ...TIMESTAMPS }])),
    getSiteCustomFieldsListMockHandler(page([])),
    getSiteContactSegmentsListMockHandler(page([])),
    getSiteContactEnrollmentsListMockHandler(page([])),
  )
})

const LIST_REQUEST = 'GET /ui/workspaces/101/contacts'

// Stands in for the contacts list screen: an active list query, so invalidation after a save
// is observable as a refetch.
function ListProbe() {
  useQuery(getSiteContactsListQueryOptions('101'))
  return null
}

// A new Contact's form starts from the contract's defaults, and its body is the whole form.
const BLANK_BODY = {
  email: '',
  phone: '',
  firstName: '',
  lastName: '',
  timeZone: null,
  country: null,
  locale: '',
  birthday: null,
  city: '',
  avatar: '',
  tags: [],
}

// What a create answers with about an address it has nothing to say of.
const LOADED_CONTACT: SiteContactResource = {
  ...NO_CONTACT_FIELDS,
  ...TIMESTAMPS,
  id: testId(7),
  email: 'ada@example.com',
  firstName: 'Ada',
  customFields: { plan: 'pro' },
  tags: ['vip'],
  revision: 1,
}

const NO_WARNING = { warnings: [], suggestedEmail: null }

// The new Contact's dialog at its address, over `list`.
async function renderNewContact(list: ReactElement = <Outlet />) {
  return renderWithRouter(list, {
    ...routeMount(contactsRoute, { workspaceId: '101' }),
    initialPath: '/workspaces/101/contacts/new',
    destinations: [
      { route: newContactRoute, ui: <NewContactModal /> },
      { route: contactsDetailRoute, ui: <ContactDetailPage /> },
    ],
  })
}

test('creating a contact sends the form with its tags, refreshes the list and closes the modal', async () => {
  const bodies: unknown[] = []
  const requests: string[] = []
  worker.use(
    http.post<{ workspaceId: string }, SiteCreateContactInput>(
      getSiteContactsCreateUrl(':workspaceId'),
      recording(
        bodies,
        {
          ...LOADED_CONTACT,
          id: testId(42),
          email: 'ada@example.com',
          firstName: 'Ada',
          ...NO_WARNING,
        },
        201,
      ),
    ),
    http.get<{ workspaceId: string }>(getSiteContactsListUrl(':workspaceId'), ({ request }) => {
      requests.push(requestTarget(request))
      return HttpResponse.json(page([]))
    }),
  )

  const { screen } = await renderNewContact(
    <>
      <ListProbe />
      <Outlet />
    </>,
  )
  await expect.poll(() => requests).toEqual([LIST_REQUEST])
  // The profile is edited on the Contact's page, not asked for here.
  await expect.element(screen.getByLabelText('First name')).toBeVisible()
  expect(screen.getByLabelText('City').elements()).toEqual([])
  expect(screen.getByRole('combobox', { name: 'Country' }).elements()).toEqual([])

  await screen.getByLabelText('Email').fill('ada@example.com')
  await screen.getByLabelText('First name').fill('Ada')
  await screen.getByRole('combobox', { name: 'Tags' }).fill('lead')
  await expectAccessible()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([{ ...BLANK_BODY, email: 'ada@example.com', firstName: 'Ada', tags: ['lead'] }])
  await expect.element(screen.getByText('Contact created')).toBeInTheDocument()
  await expect.poll(() => requests).toEqual([LIST_REQUEST, LIST_REQUEST])
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
})

test('a Contact on an internationalized domain is sent as typed', async () => {
  const bodies: unknown[] = []
  worker.use(
    http.post<{ workspaceId: string }, SiteCreateContactInput>(
      getSiteContactsCreateUrl(':workspaceId'),
      recording(
        bodies,
        {
          ...LOADED_CONTACT,
          id: testId(42),
          email: 'ada@xn--e1afmkfd.xn--p1ai',
          firstName: '',
          ...NO_WARNING,
        },
        201,
      ),
    ),
  )
  const { screen } = await renderNewContact()

  await screen.getByLabelText('Email').fill('ada@пример.рф')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => bodies).toEqual([{ ...BLANK_BODY, email: 'ada@пример.рф' }])
})

test('a refused email address shows under its field and the modal stays open', async () => {
  worker.use(
    http.post<{ workspaceId: string }, SiteCreateContactInput>(
      getSiteContactsCreateUrl(':workspaceId'),
      () => siteRefusal(400, { fields: { email: 'Invalid email address' } }),
    ),
  )

  const { screen } = await renderNewContact()

  await screen.getByLabelText('Email').fill('not-an-email')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('Invalid email address')).toBeVisible()
  await expect.element(screen.getByLabelText('Email')).toHaveAttribute('aria-invalid', 'true')
  await expect.element(screen.getByRole('dialog')).toBeInTheDocument()
})

const EDIT_ROUTE = routeMount(contactsEditRoute, { workspaceId: '101', contactId: testId(7) })
const DETAIL_REQUEST = `GET /ui/workspaces/101/contacts/${testId(7)}`

// Active detail query next to the edit page, so its invalidation is observable.
function DetailProbe() {
  useQuery(getSiteContactsGetQueryOptions('101', testId(7)))
  return null
}

// The Contact the mocked server keeps: a read serves what the last update stored, and an update
// records its body in `bodies` and stores `saved` of the fields it edits, which it answers with.
// Both are resolvers.
function contactServer(
  bodies: unknown[],
  saved: (fields: SiteContactFieldsAsIs) => SiteContactResource = (fields) => ({
    ...LOADED_CONTACT,
    ...fields,
  }),
  held: SiteContactResource = LOADED_CONTACT,
) {
  const stored = { current: held }
  return {
    get: () => HttpResponse.json(stored.current),
    update: async ({ request }: { request: Request }) => {
      const body = zSiteUpdateContactInput.parse(await request.json())
      bodies.push(body)
      stored.current = saved(zSiteContactFieldsAsIs.parse(body))
      return HttpResponse.json(stored.current)
    },
  }
}

// The edit form's values are LOADED_CONTACT as read (ADR 0206): its body when nothing is changed,
// its revision included, with no custom field changed (ADR 0415).
const LOADED_BODY = { ...LOADED_CONTACT, customFields: {} }

test('editing shows the loaded values; a cleared field is sent as an empty text', async () => {
  const bodies: unknown[] = []
  const listRequests: string[] = []
  const detailRequests: string[] = []
  const server = contactServer(bodies)
  worker.use(
    http.put<{ workspaceId: string; contactId: string }, SiteUpdateContactInput>(
      getSiteContactsUpdateUrl(':workspaceId', ':contactId'),
      server.update,
    ),
    http.get<{ workspaceId: string }>(getSiteContactsListUrl(':workspaceId'), ({ request }) => {
      listRequests.push(requestTarget(request))
      return HttpResponse.json(page([]))
    }),
    http.get<{ workspaceId: string; contactId: string }>(
      getSiteContactsGetUrl(':workspaceId', ':contactId'),
      ({ request }) => {
        detailRequests.push(requestTarget(request))
        return server.get()
      },
    ),
  )

  const { screen } = await renderWithRouter(
    <>
      <ListProbe />
      <DetailProbe />
      <ContactEditPage />
    </>,
    EDIT_ROUTE,
  )

  await expect.element(screen.getByLabelText('Email')).toHaveValue('ada@example.com')
  await expect.element(screen.getByLabelText('First name')).toHaveValue('Ada')
  await expect.element(screen.getByLabelText('Phone')).toHaveValue('')

  await screen.getByLabelText('First name').fill('')
  await expectAccessible()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => bodies).toEqual([{ ...LOADED_BODY, firstName: '' }])
  await expect.element(screen.getByText('Contact updated')).toBeInTheDocument()
  await expect.poll(() => listRequests).toEqual([LIST_REQUEST, LIST_REQUEST])
  await expect.poll(() => detailRequests).toEqual([DETAIL_REQUEST, DETAIL_REQUEST])
  await expect.element(screen.getByLabelText('First name')).toHaveValue('')
})

test('a second Save sends the saved Contact with the new change, at its new revision', async () => {
  const bodies: unknown[] = []
  const server = contactServer(bodies, (body) => ({ ...LOADED_CONTACT, ...body, revision: 2 }))
  worker.use(
    http.get<{ workspaceId: string; contactId: string }>(
      getSiteContactsGetUrl(':workspaceId', ':contactId'),
      server.get,
    ),
    http.put<{ workspaceId: string; contactId: string }, SiteUpdateContactInput>(
      getSiteContactsUpdateUrl(':workspaceId', ':contactId'),
      server.update,
    ),
  )
  const { screen } = await renderWithRouter(<ContactEditPage />, EDIT_ROUTE)

  await screen.getByLabelText('First name').fill('Grace')
  await screen.getByRole('button', { name: 'Save' }).click()
  await expect.element(screen.getByText('Contact updated')).toBeInTheDocument()
  await screen.getByLabelText('City').fill('London')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      { ...LOADED_BODY, firstName: 'Grace' },
      { ...LOADED_BODY, firstName: 'Grace', city: 'London', revision: 2 },
    ])
})

test('the picked country is sent as its code, the city, locale and photo as typed', async () => {
  const bodies: unknown[] = []
  const server = contactServer(bodies)
  worker.use(
    http.get<{ workspaceId: string; contactId: string }>(
      getSiteContactsGetUrl(':workspaceId', ':contactId'),
      server.get,
    ),
    http.put<{ workspaceId: string; contactId: string }, SiteUpdateContactInput>(
      getSiteContactsUpdateUrl(':workspaceId', ':contactId'),
      server.update,
    ),
  )
  const { screen } = await renderWithRouter(<ContactEditPage />, EDIT_ROUTE)

  await screen.getByRole('combobox', { name: 'Country' }).fill('Germ')
  await screen.getByRole('option', { name: 'Germany' }).click()
  await screen.getByLabelText('City').fill('London')
  await screen.getByLabelText('Locale').fill('en-GB')
  await screen.getByLabelText('Photo URL').fill('https://example.com/ada.png')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        ...LOADED_BODY,
        country: 'DE',
        city: 'London',
        locale: 'en-GB',
        avatar: 'https://example.com/ada.png',
      },
    ])
})

test('clearing the last Tag submits an empty collection and shows the normalized saved contact', async () => {
  const bodies: unknown[] = []
  const server = contactServer(bodies, () => ({ ...LOADED_CONTACT, firstName: 'Grace', tags: [] }))
  worker.use(
    http.get<{ workspaceId: string; contactId: string }>(
      getSiteContactsGetUrl(':workspaceId', ':contactId'),
      server.get,
    ),
    http.put<{ workspaceId: string; contactId: string }, SiteUpdateContactInput>(
      getSiteContactsUpdateUrl(':workspaceId', ':contactId'),
      server.update,
    ),
  )
  const { screen } = await renderWithRouter(<ContactEditPage />, EDIT_ROUTE)
  await expect.element(screen.getByLabelText('First name')).toHaveValue('Ada')
  await screen.getByRole('combobox', { name: 'Tags' }).click()
  await userEvent.keyboard('{Backspace}')
  await screen.getByLabelText('First name').fill(' grace ')
  await screen.getByRole('button', { name: 'Save' }).click()

  // The text goes as typed; the server trims it.
  await expect.poll(() => bodies).toMatchObject([{ firstName: ' grace ', tags: [] }])
  await expect.element(screen.getByLabelText('First name')).toHaveValue('Grace')
})

test('a refused field shows under it, and a second Save sends the same values again', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSiteContactsGetMockHandler(LOADED_CONTACT),
    http.put<{ workspaceId: string; contactId: string }, SiteUpdateContactInput>(
      getSiteContactsUpdateUrl(':workspaceId', ':contactId'),
      recording(bodies, () => siteRefusal(400, { fields: { email: 'Address taken' } })),
    ),
  )
  const { screen } = await renderWithRouter(<ContactEditPage />, EDIT_ROUTE)
  await screen.getByLabelText('Email').fill('grace@example.com')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('Address taken')).toBeVisible()
  await expect.element(screen.getByLabelText('Email')).toHaveAttribute('aria-invalid', 'true')
  await expect.element(screen.getByText('Failed to save contact')).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Save' }).click()

  const sent = { ...LOADED_BODY, email: 'grace@example.com' }
  await expect.poll(() => bodies).toEqual([sent, sent])
})

test('the form is disabled while its Save is pending', async () => {
  const gate = requestGate()
  const bodies: unknown[] = []
  const server = contactServer(bodies)
  worker.use(
    http.get<{ workspaceId: string; contactId: string }>(
      getSiteContactsGetUrl(':workspaceId', ':contactId'),
      server.get,
    ),
    http.put<{ workspaceId: string; contactId: string }, SiteUpdateContactInput>(
      getSiteContactsUpdateUrl(':workspaceId', ':contactId'),
      async (info) => {
        await gate.hold()
        return server.update(info)
      },
    ),
  )
  const { screen } = await renderWithRouter(<ContactEditPage />, EDIT_ROUTE)
  await screen.getByLabelText('First name').fill('Grace')
  await screen.getByRole('button', { name: 'Save' }).click()
  await gate.received

  await expect.element(screen.getByLabelText('First name')).toBeDisabled()
  await expect.element(screen.getByRole('combobox', { name: 'Tags' })).toBeDisabled()
  gate.release()

  await expect.element(screen.getByText('Contact updated')).toBeInTheDocument()
  await expect.element(screen.getByLabelText('First name')).toBeEnabled()
})

test('leaving with changes asks, and not once they are typed back', async () => {
  worker.use(getSiteContactsGetMockHandler(LOADED_CONTACT))
  const { screen, router } = await renderWithRouter(<ContactEditPage />, EDIT_ROUTE)
  await screen.getByLabelText('First name').fill('Grace')
  await screen.getByRole('link', { name: 'Cancel' }).click()

  await expect.element(screen.getByRole('dialog', { name: 'Leave without saving?' })).toBeVisible()
  await screen.getByRole('button', { name: 'Keep editing' }).click()
  await screen.getByLabelText('First name').fill('Ada')
  await screen.getByRole('link', { name: 'Cancel' }).click()

  await expect
    .poll(() => router.state.location.pathname)
    .toBe(`/workspaces/101/contacts/${testId(7)}`)
})

test('after a Save, leaving asks nothing', async () => {
  const server = contactServer([])
  worker.use(
    http.get<{ workspaceId: string; contactId: string }>(
      getSiteContactsGetUrl(':workspaceId', ':contactId'),
      server.get,
    ),
    http.put<{ workspaceId: string; contactId: string }, SiteUpdateContactInput>(
      getSiteContactsUpdateUrl(':workspaceId', ':contactId'),
      server.update,
    ),
  )
  const { screen, router } = await renderWithRouter(<ContactEditPage />, EDIT_ROUTE)
  await screen.getByLabelText('First name').fill('Grace')
  await screen.getByRole('button', { name: 'Save' }).click()
  await expect.element(screen.getByText('Contact updated')).toBeInTheDocument()

  await screen.getByRole('link', { name: 'Cancel' }).click()

  await expect
    .poll(() => router.state.location.pathname)
    .toBe(`/workspaces/101/contacts/${testId(7)}`)
})

const TEXTER_PHONE = '+14155550810'
const CONFIRMATION: DestinationConfirmation = {
  provenance: 'imported',
  wording: 'Text me offers',
  source: 'checkout form',
  brand: 'Acme',
  confirmedAt: TIMESTAMPS.createdAt,
  captured: false,
}

// ADR 0274: consent to texts is for a number, so replacing a confirmed one says so before Save.
test.each([
  {
    name: 'a confirmed number is replaced',
    confirmation: CONFIRMATION,
    typed: '+14155550811',
    shown: '+1 (415) 555-0811',
    warns: true,
  },
  {
    name: 'a confirmed number is typed back',
    confirmation: CONFIRMATION,
    typed: TEXTER_PHONE,
    shown: '+1 (415) 555-0810',
    warns: false,
  },
  {
    name: 'a number without a Confirmation is replaced',
    confirmation: null,
    typed: '+14155550811',
    shown: '+1 (415) 555-0811',
    warns: false,
  },
])('the phone field warns when $name: $warns', async ({ confirmation, typed, shown, warns }) => {
  worker.use(
    getSiteContactsGetMockHandler({ ...LOADED_CONTACT, phone: TEXTER_PHONE }),
    getSiteContactConsentsGetMockHandler(
      contactConsent([channelConsent({ channel: 'sms', destination: TEXTER_PHONE, confirmation })]),
    ),
  )
  const { screen } = await renderWithRouter(<ContactEditPage />, EDIT_ROUTE)
  await expect.element(screen.getByLabelText('Phone')).toHaveValue('+1 (415) 555-0810')

  await screen.getByLabelText('Phone').fill(typed)

  // Hidden is the other half of the check; a wait on it would pass before the warning could appear.
  await expect.element(screen.getByLabelText('Phone')).toHaveValue(shown)
  await expect
    .poll(() => screen.getByText(/new number does not inherit it/).query() !== null)
    .toBe(warns)
})

// The warning needs a Confirmation known to exist: a consent read that has not answered, one that
// failed and one with no entry on SMS each leave the Contact's own number untouched, silent.
test.each([
  {
    name: 'the consent read fails',
    consent: http.get<{ workspaceId: string; contactId: string }>(
      getSiteContactConsentsGetUrl(':workspaceId', ':contactId'),
      () => siteRefusal(500),
    ),
  },
  {
    name: 'the Contact has no SMS entry',
    consent: getSiteContactConsentsGetMockHandler(contactConsent([])),
  },
  {
    name: 'the consent read has not answered',
    consent: http.get<{ workspaceId: string; contactId: string }>(
      getSiteContactConsentsGetUrl(':workspaceId', ':contactId'),
      async () => new Promise<never>(vi.fn<() => void>()),
    ),
  },
])('the phone field does not warn when $name', async ({ consent }) => {
  worker.use(getSiteContactsGetMockHandler({ ...LOADED_CONTACT, phone: TEXTER_PHONE }), consent)
  const { screen } = await renderWithRouter(<ContactEditPage />, EDIT_ROUTE)
  await expect.element(screen.getByLabelText('Phone')).toHaveValue('+1 (415) 555-0810')

  await screen.getByLabelText('Phone').fill('+14155550811')

  await expect.element(screen.getByLabelText('Phone')).toHaveValue('+1 (415) 555-0811')
  await expect
    .poll(() => screen.getByText(/new number does not inherit it/).query() !== null)
    .toBe(false)
})

test('a success that arrives after the person left does not pull them back', async () => {
  const gate = requestGate()
  worker.use(
    http.post(getSiteContactsCreateUrl('101'), async () => {
      await gate.hold()
      return HttpResponse.json({ ...LOADED_CONTACT, ...NO_WARNING }, { status: 201 })
    }),
  )
  const { screen, router, queryClient } = await renderNewContact()
  await screen.getByLabelText('Email').fill('ann@example.com')
  await screen.getByRole('button', { name: 'Save' }).click()
  await leaveBeforeAnswer({ gate, router, queryClient })
  expect(router.state.location.pathname).toBe('/elsewhere')
})

// A Contact stored with an address that looks like a typo, as the create answers it.
const TYPO_CONTACT: SiteContactResource = { ...LOADED_CONTACT, email: 'ada@gmial.com' }

// The person adds that Contact; `update` is what the server does with a later update of it.
async function addTypoContact(update: HttpResponseResolver) {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace()]),
    getSiteContactsCreateMockHandler({
      ...TYPO_CONTACT,
      warnings: ['email_typo'],
      suggestedEmail: 'ada@gmail.com',
    }),
    http.put(getSiteContactsUpdateUrl(':workspaceId', ':contactId'), update),
    getSiteContactConsentsGetMockHandler(contactConsent([])),
  )
  const rendered = await renderNewContact()
  await rendered.screen.getByLabelText('Email').fill('ada@gmial.com')
  await rendered.screen.getByRole('button', { name: 'Save' }).click()
  return rendered
}

// The address on the Contact's page: the first of its Details.
function emailOf(screen: Awaited<ReturnType<typeof addTypoContact>>['screen']) {
  return screen.getByRole('definition').first()
}

test('a new contact with a likely typo is asked about on its page, and one click changes the address', async () => {
  const bodies: unknown[] = []
  const server = contactServer(bodies, undefined, TYPO_CONTACT)
  worker.use(http.get(getSiteContactsGetUrl(':workspaceId', ':contactId'), server.get))

  const { screen, router } = await addTypoContact(server.update)

  await expect.element(screen.getByText('Did you mean ada@gmail.com?')).toBeVisible()
  expect(router.state.location.pathname).toBe(`/workspaces/101/contacts/${testId(7)}`)
  await expectAccessible()
  await screen.getByRole('button', { name: 'Change email address' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([{ ...TYPO_CONTACT, email: 'ada@gmail.com', customFields: {} }])
  await expect.element(emailOf(screen)).toHaveTextContent('ada@gmail.com')
  await expect.element(screen.getByText('Did you mean ada@gmail.com?')).not.toBeInTheDocument()
})

test('a dismissed typo warning keeps the address as typed', async () => {
  const bodies: unknown[] = []
  worker.use(getSiteContactsGetMockHandler(TYPO_CONTACT))
  const { screen } = await addTypoContact(recording(bodies, TYPO_CONTACT))

  await screen.getByRole('button', { name: 'Keep the address' }).click()

  await expect.element(screen.getByText('Did you mean ada@gmail.com?')).not.toBeInTheDocument()
  await expect.element(emailOf(screen)).toHaveTextContent('ada@gmial.com')
  expect(bodies).toEqual([])
})

test('a refused fix says why and leaves the contact as it was', async () => {
  worker.use(getSiteContactsGetMockHandler(TYPO_CONTACT))
  const { screen } = await addTypoContact(() =>
    siteRefusal(409, { fields: { email: 'A contact with this email already exists' } }),
  )

  await screen.getByRole('button', { name: 'Change email address' }).click()

  await expect.element(screen.getByText('A contact with this email already exists')).toBeVisible()
  await expect.element(emailOf(screen)).toHaveTextContent('ada@gmial.com')
  await expect.element(screen.getByText('Did you mean ada@gmail.com?')).toBeVisible()
})

const CATALOGUE = page(
  (
    [
      ['plan', 'Plan', 'string'],
      ['courses', 'Courses completed', 'number'],
      ['trial', 'On trial', 'bool'],
      ['renewal', 'Renewal on', 'datetime'],
    ] as const
  ).map(([key, name, type], index) => ({
    id: testId(index + 1),
    key,
    name,
    type,
    conditionTests: NO_CONDITION_TESTS,
    revision: 1,
    ...TIMESTAMPS,
  })),
)

// ADR 0415: a value a machine wrote since the page was opened is not put back by a Save.
test('only the changed custom fields are sent, each as its type reads it, and a blank one as null', async () => {
  const bodies: unknown[] = []
  const held = { plan: 'pro', courses: 3, trial: true, renewal: '2027-01-31' }
  worker.use(
    getSiteCustomFieldsListMockHandler(CATALOGUE),
    getSiteContactsGetMockHandler({ ...LOADED_CONTACT, customFields: held }),
    http.put<{ workspaceId: string; contactId: string }, SiteUpdateContactInput>(
      getSiteContactsUpdateUrl(':workspaceId', ':contactId'),
      recording(bodies, { ...LOADED_CONTACT, customFields: held }),
    ),
  )
  const { screen } = await renderWithRouter(<ContactEditPage />, EDIT_ROUTE)
  await expect.element(screen.getByLabelText('Renewal on')).toHaveValue('2027-01-31')
  await expect.element(screen.getByLabelText('Courses completed')).toHaveValue('3')
  await expectAccessible()

  await screen.getByLabelText('Plan').fill('')
  await screen.getByLabelText('Courses completed').fill('4')
  await screen.getByRole('combobox', { name: 'On trial' }).click()
  await screen.getByRole('option', { name: 'No' }).click()
  await screen.getByLabelText('Renewal on').fill('2028-01-31')
  await screen.getByLabelText('Renewal on').fill('2027-01-31')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([{ ...LOADED_BODY, customFields: { plan: null, courses: 4, trial: false } }])
  await expect.element(screen.getByText('Contact updated')).toBeInTheDocument()
  await expect.element(screen.getByLabelText('Plan')).toHaveValue('pro')
})

test('a refused custom field shows under its input', async () => {
  worker.use(
    getSiteCustomFieldsListMockHandler(CATALOGUE),
    getSiteContactsGetMockHandler(LOADED_CONTACT),
    http.put(getSiteContactsUpdateUrl(':workspaceId', ':contactId'), () =>
      siteRefusal(400, { fields: { 'customFields.renewal': 'Not a date' } }),
    ),
  )
  const { screen } = await renderWithRouter(<ContactEditPage />, EDIT_ROUTE)
  await screen.getByLabelText('Renewal on').fill('tomorrow')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('Not a date')).toBeVisible()
  await expect.element(screen.getByLabelText('Renewal on')).toHaveAttribute('aria-invalid', 'true')
})

test('a value a retype left unread is told and stays until it is replaced', async () => {
  worker.use(
    getSiteCustomFieldsListMockHandler(CATALOGUE),
    getSiteContactsGetMockHandler({ ...LOADED_CONTACT, customFields: { courses: 'three' } }),
  )
  const { screen } = await renderWithRouter(<ContactEditPage />, EDIT_ROUTE)

  await expect.element(screen.getByLabelText('Courses completed')).toHaveValue('')
  await expect.element(screen.getByText(/Holds three/)).toBeVisible()
  await screen.getByLabelText('Courses completed').fill('3')
  await expect.element(screen.getByText(/Holds three/)).not.toBeInTheDocument()
})
