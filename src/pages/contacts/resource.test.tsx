import { useQuery } from '@tanstack/react-query'
import { HttpResponse } from 'msw'
import { useState } from 'react'
import { beforeEach, expect, test, vi } from 'vitest'
import { userEvent } from 'vitest/browser'

import {
  siteContactsGetOptions,
  siteContactsListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import {
  handleSiteContactsCreate,
  handleSiteContactsGet,
  handleSiteContactsList,
  handleSiteContactsUpdate,
  handleSiteTagsList,
} from '../../generated/site/msw.gen.ts'
import { Route as contactsEditRoute } from '../../routes/workspaces/$workspaceId/contacts/$contactId/edit.tsx'
import { Route as contactsRoute } from '../../routes/workspaces/$workspaceId/contacts/index.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { page, TIMESTAMPS, testId, NO_CONTACT_FIELDS } from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { recording, requestTarget } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { ContactCreateModal, ContactEditPage } from './resource.tsx'

// The form's tags field suggests the workspace's existing tags.
beforeEach(() => {
  worker.use(handleSiteTagsList({ body: page([{ id: testId(1), name: 'vip', ...TIMESTAMPS }]) }))
})

const CREATE_ROUTE = routeMount(contactsRoute, { workspaceId: '101' })
const LIST_REQUEST = 'GET /site/workspaces/101/contacts'

// Stands in for the contacts list screen: an active list query, so invalidation after a save
// is observable as a refetch.
function ListProbe() {
  useQuery(siteContactsListOptions({ path: { workspaceId: '101' } }))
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

function CreateContact() {
  const [opened, setOpened] = useState(true)
  return <ContactCreateModal opened={opened} onClose={() => setOpened(false)} />
}

test('creating a contact sends the form with its tags, refreshes the list and closes the modal', async () => {
  const bodies: unknown[] = []
  const requests: string[] = []
  worker.use(
    handleSiteContactsCreate(
      recording(bodies, { id: testId(42), email: 'ada@example.com', firstName: 'Ada' }, 201),
    ),
    handleSiteContactsList(({ request }) => {
      requests.push(requestTarget(request))
      return HttpResponse.json(page([]))
    }),
  )

  const { screen } = await renderWithRouter(
    <>
      <ListProbe />
      <CreateContact />
    </>,
    CREATE_ROUTE,
  )
  await expect.poll(() => requests).toEqual([LIST_REQUEST])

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

test('picking a country sends its code', async () => {
  const bodies: unknown[] = []
  worker.use(
    handleSiteContactsCreate(recording(bodies, { id: testId(42), email: 'ada@example.com' }, 201)),
  )

  const { screen } = await renderWithRouter(
    <ContactCreateModal opened onClose={vi.fn<() => void>()} />,
    CREATE_ROUTE,
  )

  await screen.getByLabelText('Email').fill('ada@example.com')
  await screen.getByRole('combobox', { name: 'Country' }).fill('Germ')
  await screen.getByRole('option', { name: 'Germany' }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([{ ...BLANK_BODY, email: 'ada@example.com', country: 'DE' }])
})

test('the city, the locale and the photo are sent as typed', async () => {
  const bodies: unknown[] = []
  worker.use(
    handleSiteContactsCreate(recording(bodies, { id: testId(42), email: 'ada@example.com' }, 201)),
  )

  const { screen } = await renderWithRouter(
    <ContactCreateModal opened onClose={vi.fn<() => void>()} />,
    CREATE_ROUTE,
  )

  await screen.getByLabelText('Email').fill('ada@example.com')
  await screen.getByLabelText('City').fill('London')
  await screen.getByLabelText('Locale').fill('en-GB')
  await screen.getByLabelText('Photo URL').fill('https://example.com/ada.png')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        ...BLANK_BODY,
        email: 'ada@example.com',
        city: 'London',
        locale: 'en-GB',
        avatar: 'https://example.com/ada.png',
      },
    ])
})

test('a refused email address shows under its field and the modal stays open', async () => {
  worker.use(
    handleSiteContactsCreate(() =>
      problem(422, { title: 'Unprocessable', errors: { email: ['Invalid email address'] } }),
    ),
  )

  const { screen } = await renderWithRouter(
    <ContactCreateModal opened onClose={vi.fn<() => void>()} />,
    CREATE_ROUTE,
  )

  await screen.getByLabelText('Email').fill('not-an-email')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('Invalid email address')).toBeVisible()
  await expect.element(screen.getByLabelText('Email')).toHaveAttribute('aria-invalid', 'true')
  await expect.element(screen.getByRole('dialog')).toBeInTheDocument()
})

const EDIT_ROUTE = routeMount(contactsEditRoute, { workspaceId: '101', contactId: testId(7) })
const DETAIL_REQUEST = `GET /site/workspaces/101/contacts/${testId(7)}`

const LOADED_CONTACT = {
  ...NO_CONTACT_FIELDS,
  ...TIMESTAMPS,
  id: testId(7),
  email: 'ada@example.com',
  firstName: 'Ada',
  customFields: { plan: 'pro' },
  tags: ['vip'],
  revision: 1,
}

// Active detail query next to the edit page, so its invalidation is observable.
function DetailProbe() {
  useQuery(siteContactsGetOptions({ path: { workspaceId: '101', id: testId(7) } }))
  return null
}

test('editing shows the loaded values; a cleared field is sent as an empty text', async () => {
  const bodies: unknown[] = []
  const listRequests: string[] = []
  const detailRequests: string[] = []
  worker.use(
    handleSiteContactsUpdate(recording(bodies, { ...LOADED_CONTACT, firstName: '', revision: 2 })),
    handleSiteContactsList(({ request }) => {
      listRequests.push(requestTarget(request))
      return HttpResponse.json(page([]))
    }),
    handleSiteContactsGet(({ request }) => {
      detailRequests.push(requestTarget(request))
      return HttpResponse.json(LOADED_CONTACT)
    }),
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
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        revision: 1,
        email: 'ada@example.com',
        phone: '',
        firstName: '',
        lastName: '',
        timeZone: null,
        country: null,
        locale: '',
        birthday: null,
        city: '',
        avatar: '',
        tags: ['vip'],
      },
    ])
  await expect.element(screen.getByText('Contact updated')).toBeInTheDocument()
  await expect.poll(() => listRequests).toEqual([LIST_REQUEST, LIST_REQUEST])
  await expect.poll(() => detailRequests).toEqual([DETAIL_REQUEST, DETAIL_REQUEST])
})

test('clearing the last Tag submits an empty collection and shows the normalized saved contact', async () => {
  const bodies: unknown[] = []
  worker.use(
    handleSiteContactsGet({ body: LOADED_CONTACT }),
    handleSiteContactsUpdate(
      recording(bodies, { ...LOADED_CONTACT, firstName: 'Grace', tags: [] }),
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

test('editing shows no form while the contact loads, then the loaded values', async () => {
  const gate = Promise.withResolvers<undefined>()
  worker.use(
    handleSiteContactsGet(async () => {
      await gate.promise
      return HttpResponse.json(LOADED_CONTACT)
    }),
  )

  const { screen } = await renderWithRouter(<ContactEditPage />, EDIT_ROUTE)

  await expect.element(screen.getByLabelText('Email')).not.toBeInTheDocument()
  gate.resolve(undefined)

  await expect.element(screen.getByLabelText('Email')).toHaveValue('ada@example.com')
})
