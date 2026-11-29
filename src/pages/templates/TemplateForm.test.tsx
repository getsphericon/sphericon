import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  handleSiteBrandKitGet,
  handleSiteTemplatesCreate,
  handleSiteTemplatesGet,
  handleSiteTemplatesUpdate,
} from '../../generated/site/msw.gen.ts'
import { Route as templatesEditRoute } from '../../routes/workspaces/$workspaceId/templates/$templateId/edit.tsx'
import { Route as templatesRoute } from '../../routes/workspaces/$workspaceId/templates/index.tsx'
import { Route as templatesCreateRoute } from '../../routes/workspaces/$workspaceId/templates/new.tsx'
import { hex, TIMESTAMPS, UNSAVED_BRAND_KIT, testId } from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { TemplateCreatePage, TemplateEditPage } from './resource.tsx'

const EDIT_ROUTE = routeMount(templatesEditRoute, {
  workspaceId: 'TestWs01',
  templateId: testId(7),
})

const DOC = {
  type: 'doc',
  content: [{ type: 'paragraph', content: [{ type: 'text', text: 'Hello there' }] }],
}

const WITH_DOC = {
  id: testId(7),
  name: 'Welcome',
  subject: 'Hi',
  body: '<p>Hello there</p>',
  doc: DOC,
  editorVersion: '1.7.14',
  authors: [],
  revision: 1,
  ...TIMESTAMPS,
}

const AS_HTML = {
  id: testId(7),
  name: 'Imported',
  subject: 'Hi',
  body: '<table><tr><td>Hello</td></tr></table>',
  doc: null,
  editorVersion: null,
  authors: [],
  revision: 1,
  ...TIMESTAMPS,
}

function captureUpdates(saved: object) {
  const bodies: unknown[] = []
  worker.use(
    handleSiteTemplatesUpdate(async ({ request }) => {
      bodies.push(await request.json())
      return HttpResponse.json(saved)
    }),
  )
  return bodies
}

test('Cancel links back to the templates list of the current workspace', async () => {
  const { screen } = await renderWithRouter(
    <TemplateCreatePage />,
    routeMount(templatesCreateRoute, { workspaceId: 'TestWs01' }),
  )

  await expect
    .element(screen.getByRole('link', { name: 'Cancel' }))
    .toHaveAttribute('href', routeMount(templatesRoute, { workspaceId: 'TestWs01' }).initialPath)
})

test('saving a message written in the editor sends its document and no body', async () => {
  worker.use(handleSiteTemplatesGet({ body: WITH_DOC }))
  const bodies = captureUpdates(WITH_DOC)

  const { screen } = await renderWithRouter(<TemplateEditPage />, EDIT_ROUTE)
  await expect.element(screen.getByRole('button', { name: 'Insert variable' })).toBeEnabled()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([{ name: 'Welcome', subject: 'Hi', doc: DOC, revision: 1 }])
})

test('the variable picker inserts a merge tag into the document', async () => {
  worker.use(handleSiteTemplatesGet({ body: WITH_DOC }))
  const bodies = captureUpdates(WITH_DOC)

  const { screen } = await renderWithRouter(<TemplateEditPage />, EDIT_ROUTE)
  await expect.element(screen.getByRole('button', { name: 'Insert variable' })).toBeEnabled()
  await screen.getByRole('button', { name: 'Insert variable' }).click()
  await screen.getByRole('menuitem', { name: 'first_name' }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => JSON.stringify(bodies)).toContain('{{ first_name }}')
})

test('the variable picker offers the Telegram start link', async () => {
  worker.use(handleSiteTemplatesGet({ body: WITH_DOC }))
  const bodies = captureUpdates(WITH_DOC)

  const { screen } = await renderWithRouter(<TemplateEditPage />, EDIT_ROUTE)
  await expect.element(screen.getByRole('button', { name: 'Insert variable' })).toBeEnabled()
  await screen.getByRole('button', { name: 'Insert variable' }).click()
  await screen.getByRole('menuitem', { name: 'telegram_start_url' }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => JSON.stringify(bodies)).toContain('{{ telegram_start_url }}')
})

test('a message with no document opens as editable source and saves a body only', async () => {
  worker.use(handleSiteTemplatesGet({ body: AS_HTML }))
  const bodies = captureUpdates(AS_HTML)

  const { screen } = await renderWithRouter(<TemplateEditPage />, EDIT_ROUTE)
  const source = screen.getByLabelText('Body')
  await expect.element(source).toHaveValue(AS_HTML.body)
  await source.fill('<p>Rewritten</p>')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([{ name: 'Imported', subject: 'Hi', body: '<p>Rewritten</p>', revision: 1 }])
})

test('a refused save shows the reason the server gave', async () => {
  worker.use(
    handleSiteTemplatesGet({ body: WITH_DOC }),
    handleSiteTemplatesUpdate(() => problem(422, { detail: 'heading level 9 is not allowed' })),
  )

  const { screen } = await renderWithRouter(<TemplateEditPage />, EDIT_ROUTE)
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('heading level 9 is not allowed')).toBeInTheDocument()
})

test('a new message is authored in the Brand kit and its palette is written into the document', async () => {
  worker.use(
    handleSiteBrandKitGet({
      body: {
        ...UNSAVED_BRAND_KIT,
        saved: true,
        accentColor: hex('ff5500'),
        updatedAt: TIMESTAMPS.updatedAt,
      },
    }),
  )
  const bodies: unknown[] = []
  worker.use(
    handleSiteTemplatesCreate(async ({ request }) => {
      bodies.push(await request.json())
      return HttpResponse.json(WITH_DOC, { status: 201 })
    }),
  )

  const { screen } = await renderWithRouter(
    <TemplateCreatePage />,
    routeMount(templatesCreateRoute, { workspaceId: 'TestWs01' }),
  )
  await screen.getByLabelText('Name', { exact: false }).fill('Branded')
  await expect.element(screen.getByRole('button', { name: 'Insert variable' })).toBeEnabled()
  await screen.getByRole('button', { name: 'Insert variable' }).click()
  await screen.getByRole('menuitem', { name: 'first_name' }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => JSON.stringify(bodies)).toContain('globalContent')
  expect(JSON.stringify(bodies)).toContain(hex('ff5500'))
})

test('a message already written is opened with the look it has, not the Brand kit', async () => {
  worker.use(handleSiteTemplatesGet({ body: WITH_DOC }))
  const bodies = captureUpdates(WITH_DOC)

  const { screen } = await renderWithRouter(<TemplateEditPage />, EDIT_ROUTE)
  await expect.element(screen.getByRole('button', { name: 'Insert variable' })).toBeEnabled()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([{ name: 'Welcome', subject: 'Hi', doc: DOC, revision: 1 }])
})
