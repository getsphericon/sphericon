import { useQuery } from '@tanstack/react-query'
import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  siteTemplatesGetOptions,
  siteTemplatesListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import {
  handleSiteTemplatesCreate,
  handleSiteTemplatesGet,
  handleSiteTemplatesList,
  handleSiteTemplatesUpdate,
} from '../../generated/site/msw.gen.ts'
import { Route as templatesEditRoute } from '../../routes/workspaces/$workspaceId/templates/$templateId/edit.tsx'
import { Route as templatesCreateRoute } from '../../routes/workspaces/$workspaceId/templates/new.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { page, testId } from '../../test/payloads.ts'
import { recording, requestTarget } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { TemplateCreatePage, TemplateEditPage } from './resource.tsx'

const CREATE_ROUTE = routeMount(templatesCreateRoute, { workspaceId: 'TestWs01' })

const EDIT_ROUTE = routeMount(templatesEditRoute, {
  workspaceId: 'TestWs01',
  templateId: testId(7),
})

const LIST_REQUEST = 'GET /site/workspaces/TestWs01/templates'
const DETAIL_REQUEST = `GET /site/workspaces/TestWs01/templates/${testId(7)}`

function ListProbe() {
  useQuery(siteTemplatesListOptions({ path: { workspaceId: 'TestWs01' } }))
  return null
}

function DetailProbe() {
  useQuery(siteTemplatesGetOptions({ path: { workspaceId: 'TestWs01', id: testId(7) } }))
  return null
}

test('creating a template sends the filled keys, refreshes the list and opens the edit page', async () => {
  const bodies: unknown[] = []
  const listRequests: string[] = []
  worker.use(
    handleSiteTemplatesCreate(recording(bodies, { id: testId(42), name: 'Welcome' }, 201)),
    handleSiteTemplatesList(({ request }) => {
      listRequests.push(requestTarget(request))
      return HttpResponse.json(page([]))
    }),
  )

  const { screen, router } = await renderWithRouter(
    <>
      <ListProbe />
      <TemplateCreatePage />
    </>,
    CREATE_ROUTE,
  )
  await expect.poll(() => listRequests).toEqual([LIST_REQUEST])

  await screen.getByLabelText('Name', { exact: false }).fill('Welcome')
  await screen.getByLabelText('Subject').fill('Hi')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => bodies).toEqual([{ name: 'Welcome', subject: 'Hi' }])
  await expect.element(screen.getByText('Template created')).toBeInTheDocument()
  await expectAccessible()
  await expect.poll(() => listRequests).toEqual([LIST_REQUEST, LIST_REQUEST])
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(
      routeMount(templatesEditRoute, { workspaceId: 'TestWs01', templateId: testId(42) })
        .initialPath,
    )
})

test('a blank required name is rejected with a readable message before anything is sent', async () => {
  const bodies: unknown[] = []
  worker.use(handleSiteTemplatesCreate(recording(bodies, { id: testId(1) }, 201)))

  const { screen } = await renderWithRouter(<TemplateCreatePage />, CREATE_ROUTE)
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('This field is required')).toBeVisible()
  expect(bodies).toEqual([])
})

test('editing shows a loader, then existing values; cleared fields are sent as empty strings', async () => {
  const bodies: unknown[] = []
  const listRequests: string[] = []
  const detailRequests: string[] = []
  const detailGate = requestGate()
  worker.use(
    handleSiteTemplatesUpdate(recording(bodies, { id: testId(7), name: 'Welcome', revision: 2 })),
    handleSiteTemplatesList(({ request }) => {
      listRequests.push(requestTarget(request))
      return HttpResponse.json(page([]))
    }),
    handleSiteTemplatesGet(async ({ request }) => {
      detailRequests.push(requestTarget(request))
      await detailGate.hold()
      return HttpResponse.json({
        id: testId(7),
        name: 'Welcome',
        subject: 'Hi',
        body: '<p>x</p>',
        revision: 1,
      })
    }),
  )

  const { screen } = await renderWithRouter(
    <>
      <ListProbe />
      <DetailProbe />
      <TemplateEditPage />
    </>,
    EDIT_ROUTE,
  )

  await expect.element(screen.getByLabelText('Name', { exact: false })).not.toBeInTheDocument()
  detailGate.release()

  await expect.element(screen.getByLabelText('Name', { exact: false })).toHaveValue('Welcome')
  await expect.element(screen.getByLabelText('Subject')).toHaveValue('Hi')

  await screen.getByLabelText('Subject').fill('')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([{ name: 'Welcome', subject: '', body: '<p>x</p>', revision: 1 }])
  await expect.element(screen.getByText('Template updated')).toBeInTheDocument()
  await expect.poll(() => listRequests).toEqual([LIST_REQUEST, LIST_REQUEST])
  await expect.poll(() => detailRequests).toEqual([DETAIL_REQUEST, DETAIL_REQUEST])
})

// The lint's warnings of a save (ADR 0040), as the server words them: never a refusal.
const missingAlt = {
  code: 'missing_alt' as const,
  message: 'Image has no alt text',
  element: '<img src="https://cdn.example.com/hero.png">',
}

test('a save shows the warnings it answers, each with its message and element', async () => {
  let saved = false
  const stored = { id: testId(7), name: 'Welcome', subject: 'Hi', body: '<p>x</p>' }
  worker.use(
    handleSiteTemplatesUpdate(() => {
      saved = true
      return HttpResponse.json({ ...stored, revision: 2, warnings: [missingAlt] })
    }),
    handleSiteTemplatesGet(() =>
      HttpResponse.json(
        saved ? { ...stored, revision: 2, warnings: [missingAlt] } : { ...stored, revision: 1 },
      ),
    ),
  )

  const { screen } = await renderWithRouter(<TemplateEditPage />, EDIT_ROUTE)
  await expect.element(screen.getByLabelText('Subject')).toHaveValue('Hi')
  await expect.element(screen.getByText('Image has no alt text')).not.toBeInTheDocument()

  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('Template updated')).toBeInTheDocument()
  await expect.element(screen.getByText('Image has no alt text')).toBeVisible()
  await expect.element(screen.getByText(missingAlt.element)).toBeVisible()
})
