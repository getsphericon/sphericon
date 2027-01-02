import { Outlet } from '@tanstack/react-router'
import { http, HttpResponse } from 'msw'
import type { HttpResponseResolver } from 'msw'
import { beforeEach, expect, test } from 'vitest'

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
import {
  getSiteContactEnrollmentsListMockHandler,
  getSiteContactsCreateMockHandler,
  getSiteContactsGetMockHandler,
  getSiteContactSegmentsListMockHandler,
} from '../../generated/site-orval/site-contacts/site-contacts.msw.ts'
import {
  getSiteContactsCreateUrl,
  getSiteContactsGetUrl,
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
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, routePath } from '../../test/routeMount.ts'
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

// The new Contact's dialog at its address.
async function renderNewContact() {
  return renderWithRouter(<Outlet />, {
    ...routeMount(contactsRoute, { workspaceId: '101' }),
    initialPath: '/workspaces/101/contacts/new',
    destinations: [
      { route: newContactRoute, ui: <NewContactModal /> },
      { route: contactsDetailRoute, ui: <ContactDetailPage /> },
    ],
  })
}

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
          email: 'ada@xn--bcher-kva.example',
          firstName: '',
          ...NO_WARNING,
        },
        201,
      ),
    ),
  )
  const { screen } = await renderNewContact()

  await screen.getByLabelText('Email').fill('ada@bücher.example')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => bodies).toEqual([{ ...BLANK_BODY, email: 'ada@bücher.example' }])
})

const EDIT_ROUTE = routeMount(contactsEditRoute, { workspaceId: '101', contactId: testId(7) })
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
  expect(router.state.location.pathname).toBe(
    routePath(contactsDetailRoute, { workspaceId: '101', contactId: testId(7) }),
  )
  await expectAccessible()
  await screen.getByRole('button', { name: 'Change email address' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([{ ...TYPO_CONTACT, email: 'ada@gmail.com', customFields: {} }])
  await expect.element(emailOf(screen)).toHaveTextContent('ada@gmail.com')
  await expect.element(screen.getByText('Did you mean ada@gmail.com?')).not.toBeInTheDocument()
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
