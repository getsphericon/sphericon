import { http } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import type {
  SiteWorkspaceResource,
  SiteUpdateCustomFieldInput,
} from '../../generated/site-orval/models.ts'
import {
  getSiteCustomFieldsListMockHandler,
  getSiteCustomFieldsGetMockHandler,
  getSiteCustomFieldsUnreadCountMockHandler,
} from '../../generated/site-orval/site-custom-fields/site-custom-fields.msw.ts'
import {
  getSiteCustomFieldsUpdateUrl,
  getSiteCustomFieldsUnreadCountUrl,
} from '../../generated/site-orval/site-custom-fields/site-custom-fields.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as customFieldsRoute } from '../../routes/workspaces/$workspaceId/custom-fields/index.tsx'
import { answerOf } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  NO_CONDITION_TESTS,
  page,
  TIMESTAMPS,
  testId,
  workspace as workspacePayload,
} from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { CustomFieldsListPage } from './list.tsx'

const LIST_ROUTE = routeMount(customFieldsRoute, { workspaceId: '101' })

const PLAN = {
  id: testId(1),
  key: 'plan',
  name: 'Plan',
  type: 'string' as const,
  conditionTests: NO_CONDITION_TESTS,
  revision: 1,
  ...TIMESTAMPS,
}
const SEATS = {
  id: testId(2),
  key: 'seats',
  name: 'Seats',
  type: 'number' as const,
  conditionTests: NO_CONDITION_TESTS,
  revision: 1,
  ...TIMESTAMPS,
}

test('lists the custom fields with their key and type', async () => {
  worker.use(getSiteCustomFieldsListMockHandler(page([PLAN, SEATS])))

  const { screen } = await renderWithRouter(<CustomFieldsListPage />, LIST_ROUTE)

  await expect.element(screen.getByText('Plan', { exact: true })).toBeInTheDocument()
  await expectAccessible()
  await expect.element(screen.getByText('plan', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Text', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Seats', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Number', { exact: true })).toBeInTheDocument()
})

test('shows the empty state when there are no custom fields', async () => {
  worker.use(getSiteCustomFieldsListMockHandler(page([])))

  const { screen } = await renderWithRouter(<CustomFieldsListPage />, LIST_ROUTE)

  await expect
    .element(
      screen.getByText(
        'Custom fields appear here once a contact gets a new attribute from the API, an import or a server-side Event source',
      ),
    )
    .toBeInTheDocument()
})

const workspace = (permissions: SiteWorkspaceResource['permissions']) =>
  getSiteWorkspacesListMockHandler([
    workspacePayload({
      postalAddress: null,
      permissions,
      role: 'admin',
    }),
  ])

// Every test but the one that grants it starts as a member who may not manage custom fields.
beforeEach(() => {
  worker.use(workspace([]))
})

test('changes a field name and type when the member may manage custom fields', async () => {
  const bodies: unknown[] = []
  worker.use(
    workspace(['custom_fields:manage']),
    getSiteCustomFieldsListMockHandler(page([PLAN])),
    // The edit modal opens on the field as stored.
    getSiteCustomFieldsGetMockHandler(PLAN),
    getSiteCustomFieldsUnreadCountMockHandler({ count: 0 }),
    http.put<{ workspaceId: string; customFieldId: string }, SiteUpdateCustomFieldInput>(
      getSiteCustomFieldsUpdateUrl(':workspaceId', ':customFieldId'),
      recording(bodies, { ...PLAN, name: 'Renewal', type: 'datetime', revision: 2 }),
    ),
  )
  const { screen } = await renderWithRouter(<CustomFieldsListPage />, LIST_ROUTE)

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Edit' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Name/).fill('Renewal')
  await expectAccessible()
  await dialog.getByRole('combobox', { name: 'Type' }).click()
  await screen.getByRole('option', { name: 'Date and time' }).click()
  await dialog.getByRole('button', { name: 'Save' }).click()

  // The field is sent back as read with the edit: the server ignores what it does not take.
  await expect.poll(() => bodies).toEqual([{ ...PLAN, name: 'Renewal', type: 'datetime' }])
  await expect.element(screen.getByText('Custom field updated')).toBeInTheDocument()
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
})

// A type a Segment's test of the field does not take is refused (409, `usedBy`): the modal stays
// open with the edit kept, and the toast says why.
test('a type change the server refuses says why and keeps the edit', async () => {
  worker.use(
    workspace(['custom_fields:manage']),
    getSiteCustomFieldsListMockHandler(page([PLAN])),
    getSiteCustomFieldsGetMockHandler(PLAN),
    getSiteCustomFieldsUnreadCountMockHandler({ count: 0 }),
    http.put<{ workspaceId: string; customFieldId: string }, SiteUpdateCustomFieldInput>(
      getSiteCustomFieldsUpdateUrl(':workspaceId', ':customFieldId'),
      () => siteRefusal(409, { fields: {}, form: 'The segment Ends soon tests this field' }),
    ),
  )
  const { screen } = await renderWithRouter(<CustomFieldsListPage />, LIST_ROUTE)

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Edit' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByRole('combobox', { name: 'Type' }).click()
  await screen.getByRole('option', { name: 'Number' }).click()
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('The segment Ends soon tests this field')).toBeVisible()
  await expectAccessible()
  await expect.element(dialog.getByRole('combobox', { name: 'Type' })).toHaveValue('Number')
  await expect.element(dialog.getByRole('button', { name: 'Save' })).toBeEnabled()
})

test('offers no edit without the permission to manage custom fields', async () => {
  worker.use(getSiteCustomFieldsListMockHandler(page([PLAN])))

  const { screen } = await renderWithRouter(<CustomFieldsListPage />, LIST_ROUTE)

  await expect.element(screen.getByText('Plan', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'More actions' })).not.toBeInTheDocument()
})

// The retype screen says how many Contacts hold a value the selected type does not read, and asks
// again when the type changes.
test('the edit shows how many contacts the selected type does not read', async () => {
  worker.use(
    workspace(['custom_fields:manage']),
    getSiteCustomFieldsListMockHandler(page([PLAN])),
    getSiteCustomFieldsGetMockHandler(PLAN),
    http.get<{ workspaceId: string; customFieldId: string }>(
      getSiteCustomFieldsUnreadCountUrl(':workspaceId', ':customFieldId'),
      ({ request }) => {
        const counts = new Map([
          ['string', 1],
          ['number', 3],
        ])
        const candidate = new URL(request.url).searchParams.get('type')
        return Response.json({ count: answerOf(counts, candidate) })
      },
    ),
  )
  const { screen } = await renderWithRouter(<CustomFieldsListPage />, LIST_ROUTE)

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Edit' }).click()
  const dialog = screen.getByRole('dialog')
  await expect
    .element(dialog.getByText('1 contact has a stored value this type does not read'))
    .toBeInTheDocument()

  await dialog.getByRole('combobox', { name: 'Type' }).click()
  await screen.getByRole('option', { name: 'Number' }).click()
  await expect
    .element(dialog.getByText('3 contacts have a stored value this type does not read'))
    .toBeInTheDocument()
})
