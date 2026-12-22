import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  getSiteOnsiteFormsListMockHandler,
  getSiteOnsiteFormsGetMockHandler,
} from '../../generated/site-orval/site-on-site-forms/site-on-site-forms.msw.ts'
import { getSiteOnsiteFormsCreateUrl } from '../../generated/site-orval/site-on-site-forms/site-on-site-forms.ts'
import { Route as listRoute } from '../../routes/workspaces/$workspaceId/onsite-forms.tsx'
import { Route as newRoute } from '../../routes/workspaces/$workspaceId/onsite-forms/new.tsx'
import { Route as editRoute } from '../../routes/workspaces/$workspaceId/onsite-forms_/$onsiteFormId/edit.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { leaveBeforeAnswer } from '../../test/leaveBeforeAnswer.ts'
import { page, testId } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { NewOnsiteFormModal } from './create.tsx'
import { OnsiteFormsListPage } from './list.tsx'

const LIST = '/workspaces/101/onsite-forms'
const NEW = `${LIST}/new`

async function renderForms(initialPath = LIST) {
  worker.use(getSiteOnsiteFormsListMockHandler(page([])), getSiteOnsiteFormsGetMockHandler())
  return renderWithRouter(<OnsiteFormsListPage />, {
    ...routeMount(listRoute, { workspaceId: '101' }),
    initialPath,
    destinations: [{ route: newRoute, ui: <NewOnsiteFormModal /> }],
  })
}

test('Add, in the header and in the empty list, leads to the address of a new form', async () => {
  const { screen, router } = await renderForms(`${LIST}?page=2`)
  await expect.element(screen.getByText('No on-site forms yet')).toBeVisible()

  const links = screen.getByRole('link', { name: 'Add on-site form' })
  await expect.element(links.first()).toHaveAttribute('href', `${NEW}?page=2`)
  await expect.element(links.last()).toHaveAttribute('href', `${NEW}?page=2`)
  await links.last().click()

  const dialog = screen.getByRole('dialog', { name: 'Create on-site form' })
  await expect.element(dialog.getByRole('textbox', { name: 'Name' })).toBeVisible()
  expect(router.state.location.pathname).toBe(NEW)
  expect(router.state.location.search).toMatchObject({ page: 2 })
  await expectAccessible()
})

test('Cancel returns to the list as it was searched', async () => {
  const { screen, router } = await renderForms(`${NEW}?search=news&page=2`)
  await screen.getByRole('textbox', { name: 'Name' }).fill('Half typed')

  await screen.getByRole('button', { name: 'Cancel' }).click()

  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
  expect(router.state.location.pathname).toBe(LIST)
  expect(router.state.location.search).toEqual({ search: 'news', page: 2 })
})

test('a created form opens its editor, and Back does not return to the sent form', async () => {
  worker.use(
    http.post(getSiteOnsiteFormsCreateUrl('101'), () =>
      HttpResponse.json({ id: testId(9) }, { status: 201 }),
    ),
  )
  const { screen, router } = await renderForms()
  await screen.getByRole('link', { name: 'Add on-site form' }).first().click()
  await screen.getByRole('textbox', { name: 'Name' }).fill('Newsletter')
  await screen.getByRole('button', { name: 'Continue' }).click()
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(routeMount(editRoute, { workspaceId: '101', onsiteFormId: testId(9) }).initialPath)

  router.history.back()

  await expect.poll(() => router.state.location.pathname).toBe(LIST)
})

test('a success that arrives after the person left does not pull them back', async () => {
  const gate = requestGate()
  worker.use(
    http.post(getSiteOnsiteFormsCreateUrl('101'), async () => {
      await gate.hold()
      return HttpResponse.json({ id: testId(9) }, { status: 201 })
    }),
  )
  const { screen, router, queryClient } = await renderForms(NEW)
  await screen.getByRole('textbox', { name: 'Name' }).fill('Newsletter')
  await screen.getByRole('button', { name: 'Continue' }).click()
  await leaveBeforeAnswer({ gate, router, queryClient })
  expect(router.state.location.pathname).toBe('/elsewhere')
})
