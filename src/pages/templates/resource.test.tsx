import { useQuery } from '@tanstack/react-query'
import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import {
  SiteTemplatesUpdateBody as zSiteTemplatesUpdateBody,
  SiteTemplatesUpdateResponse as zSiteTemplatesUpdateResponse,
} from '../../generated/site-orval/forms.ts'
import type {
  SiteCreateTemplateInput,
  SiteUpdateTemplateInput,
} from '../../generated/site-orval/models.ts'
import { getSiteBrandKitGetMockHandler } from '../../generated/site-orval/site-brand-kit/site-brand-kit.msw.ts'
import { getSiteTemplatesListMockHandler } from '../../generated/site-orval/site-templates/site-templates.msw.ts'
import {
  getSiteTemplatesCreateUrl,
  getSiteTemplatesGetQueryOptions,
  getSiteTemplatesGetUrl,
  getSiteTemplatesListQueryOptions,
  getSiteTemplatesListUrl,
  getSiteTemplatesUpdateUrl,
} from '../../generated/site-orval/site-templates/site-templates.ts'
import { Route as templatesEditRoute } from '../../routes/workspaces/$workspaceId/templates/$templateId/edit.tsx'
import { Route as templatesCreateRoute } from '../../routes/workspaces/$workspaceId/templates/new.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  DEFAULT_STYLE,
  emailTemplate,
  page,
  paragraphBlocks,
  testId,
  DEFAULT_FOOTER,
  UNSAVED_BRAND_KIT,
} from '../../test/payloads.ts'
import { recording, requestTarget } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { TemplateCreatePage, TemplateEditPage } from './resource.tsx'

const CREATE_ROUTE = routeMount(templatesCreateRoute, { workspaceId: '101' })

const EDIT_ROUTE = routeMount(templatesEditRoute, {
  workspaceId: '101',
  templateId: testId(7),
})

// A Template as /ui reads it: its style and document, and the body the server rendered from them
// (ADR 0218).
const STORED = emailTemplate({
  body: '<p>Welcome to the course</p>',
  doc: paragraphBlocks('Welcome to the course'),
})

const LIST_REQUEST = 'GET /ui/workspaces/101/templates'
const DETAIL_REQUEST = `GET /ui/workspaces/101/templates/${testId(7)}`

function ListProbe() {
  useQuery(getSiteTemplatesListQueryOptions('101'))
  return null
}

function DetailProbe() {
  useQuery(getSiteTemplatesGetQueryOptions('101', testId(7)))
  return null
}

test('creating a template sends the form as it is, refreshes the list and opens the edit page', async () => {
  const bodies: unknown[] = []
  const listRequests: string[] = []
  worker.use(
    getSiteBrandKitGetMockHandler(UNSAVED_BRAND_KIT),
    http.post<{ workspaceId: string }, SiteCreateTemplateInput>(
      getSiteTemplatesCreateUrl(':workspaceId'),
      recording(bodies, { ...STORED, id: testId(42), name: 'Welcome' }, 201),
    ),
    http.get<{ workspaceId: string }>(getSiteTemplatesListUrl(':workspaceId'), ({ request }) => {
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

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        name: 'Welcome',
        purpose: 'marketing',
        subject: 'Hi',
        previewText: '',
        style: DEFAULT_STYLE,
        doc: DEFAULT_FOOTER,
      },
    ])
  await expect.element(screen.getByText('Template created')).toBeInTheDocument()
  await expectAccessible()
  await expect.poll(() => listRequests).toEqual([LIST_REQUEST, LIST_REQUEST])
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(
      routeMount(templatesEditRoute, { workspaceId: '101', templateId: testId(42) }).initialPath,
    )
})

// The purpose is chosen when the Template is made (ADR 0255) and goes in the create as chosen.
test('a template is created with the purpose chosen', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSiteBrandKitGetMockHandler(UNSAVED_BRAND_KIT),
    http.post<{ workspaceId: string }, SiteCreateTemplateInput>(
      getSiteTemplatesCreateUrl(':workspaceId'),
      recording(bodies, { ...STORED, id: testId(43), name: 'Receipt' }, 201),
    ),
    getSiteTemplatesListMockHandler(page([])),
  )

  const { screen } = await renderWithRouter(<TemplateCreatePage />, CREATE_ROUTE)
  await screen.getByLabelText('Name', { exact: false }).fill('Receipt')
  await screen.getByRole('radio', { name: 'Transactional' }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([expect.objectContaining({ name: 'Receipt', purpose: 'transactional', doc: null })])
})

test('a message is offered every Email block, the button among them', async () => {
  worker.use(
    getSiteBrandKitGetMockHandler(UNSAVED_BRAND_KIT),
    getSiteTemplatesListMockHandler(page([])),
  )

  const { screen } = await renderWithRouter(<TemplateCreatePage />, CREATE_ROUTE)
  await screen.getByRole('textbox', { name: 'Message' }).click()
  await userEvent.keyboard('{Enter}/')

  await expect.element(screen.getByRole('option', { name: /^Bullet List/ })).toBeVisible()
  await expect.element(screen.getByRole('option', { name: /^Button/ })).toBeVisible()
})

// The purpose can be switched while the message is written, and only the footer comes or goes: what
// was typed stays (ADR 0255).
test('switching the purpose adds or removes the footer and keeps what was typed', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSiteBrandKitGetMockHandler(UNSAVED_BRAND_KIT),
    http.post<{ workspaceId: string }, SiteCreateTemplateInput>(
      getSiteTemplatesCreateUrl(':workspaceId'),
      recording(bodies, { ...STORED, id: testId(44), name: 'Receipt' }, 201),
    ),
    getSiteTemplatesListMockHandler(page([])),
  )
  const footer = /If you no longer wish to receive these emails/

  const { screen } = await renderWithRouter(<TemplateCreatePage />, CREATE_ROUTE)
  await screen.getByLabelText('Name', { exact: false }).fill('Receipt')
  await screen.getByRole('radio', { name: 'Transactional' }).click()
  await expect.element(screen.getByText(footer)).not.toBeInTheDocument()
  await screen.getByRole('textbox', { name: 'Message' }).click()
  await userEvent.keyboard('Thanks for your order')

  await expect.element(screen.getByText('Thanks for your order')).toBeVisible()
  await expect.element(screen.getByLabelText('Name', { exact: false })).toHaveValue('Receipt')

  await screen.getByRole('radio', { name: 'Marketing' }).click()

  await expect.element(screen.getByText(footer)).toBeVisible()
  await expect.element(screen.getByText('Thanks for your order')).toBeVisible()

  await screen.getByRole('radio', { name: 'Transactional' }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([expect.objectContaining({ name: 'Receipt', purpose: 'transactional' })])
  const sent = JSON.stringify(bodies)
  expect(sent).toContain('Thanks for your order')
  expect(sent).not.toContain('unsubscribe_url')
})

// A blank name is the server's to refuse (it trims a name first): its message shows under the field.
test('a blank name is refused under its field, and nothing is created', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSiteBrandKitGetMockHandler(UNSAVED_BRAND_KIT),
    http.post<{ workspaceId: string }, SiteCreateTemplateInput>(
      getSiteTemplatesCreateUrl(':workspaceId'),
      async ({ request }) => {
        bodies.push(await request.json())
        return siteRefusal(400, { fields: { name: 'Name is required' } })
      },
    ),
  )

  const { screen, router } = await renderWithRouter(<TemplateCreatePage />, CREATE_ROUTE)
  await screen.getByLabelText('Name', { exact: false }).fill('  ')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('Name is required')).toBeVisible()
  await expect
    .element(screen.getByLabelText('Name', { exact: false }))
    .toHaveAttribute('aria-invalid', 'true')
  expect(bodies).toEqual([
    {
      name: '  ',
      purpose: 'marketing',
      subject: '',
      previewText: '',
      style: DEFAULT_STYLE,
      doc: DEFAULT_FOOTER,
    },
  ])
  expect(router.state.location.pathname).toBe(CREATE_ROUTE.initialPath)
})

test('saving a template keeps a nested unsubscribe link usable after editing', async () => {
  const bodies: unknown[] = []
  const doc = [
    {
      ...paragraphBlocks('Edit this')[0],
      children: [
        {
          type: 'paragraph',
          content: [
            {
              type: 'link',
              href: 'https://{{ unsubscribe_url }}',
              content: [{ type: 'text', text: 'Unsubscribe', styles: {} }],
            },
          ],
        },
      ],
    },
  ]
  worker.use(
    http.get<{ workspaceId: string; templateId: string }>(
      getSiteTemplatesGetUrl(':workspaceId', ':templateId'),
      () => HttpResponse.json({ ...STORED, doc }),
    ),
    http.put<{ workspaceId: string; templateId: string }, SiteUpdateTemplateInput>(
      getSiteTemplatesUpdateUrl(':workspaceId', ':templateId'),
      recording(bodies, { ...STORED, revision: 2 }),
    ),
  )

  const { screen } = await renderWithRouter(<TemplateEditPage />, EDIT_ROUTE)
  await screen.getByText('Edit this').click()
  await userEvent.keyboard('{End}!')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('Template updated')).toBeInTheDocument()
  expect(bodies[0]).toHaveProperty('doc.0.children.0.content.0.href', '{{ unsubscribe_url }}')
})

test('editing shows a loader, then the Template as read; a cleared field is sent as an empty text', async () => {
  const bodies: unknown[] = []
  const listRequests: string[] = []
  const detailRequests: string[] = []
  const detailGate = requestGate()
  worker.use(
    http.put<{ workspaceId: string; templateId: string }, SiteUpdateTemplateInput>(
      getSiteTemplatesUpdateUrl(':workspaceId', ':templateId'),
      recording(bodies, { ...STORED, subject: '', revision: 2 }),
    ),
    http.get<{ workspaceId: string }>(getSiteTemplatesListUrl(':workspaceId'), ({ request }) => {
      listRequests.push(requestTarget(request))
      return HttpResponse.json(page([]))
    }),
    http.get<{ workspaceId: string; templateId: string }>(
      getSiteTemplatesGetUrl(':workspaceId', ':templateId'),
      async ({ request }) => {
        detailRequests.push(requestTarget(request))
        await detailGate.hold()
        return HttpResponse.json(STORED)
      },
    ),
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

  await expect.poll(() => bodies).toEqual([{ ...STORED, subject: '' }])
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
  const before = STORED
  const after = { ...STORED, revision: 2, warnings: [missingAlt] }
  let current: typeof before | typeof after = before
  worker.use(
    http.put<{ workspaceId: string; templateId: string }, SiteUpdateTemplateInput>(
      getSiteTemplatesUpdateUrl(':workspaceId', ':templateId'),
      () => {
        current = after
        return HttpResponse.json(after)
      },
    ),
    http.get<{ workspaceId: string; templateId: string }>(
      getSiteTemplatesGetUrl(':workspaceId', ':templateId'),
      () => HttpResponse.json(current),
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

// A transactional Template has no footer, so the server refuses a footer tag in it on the field that
// holds it (ADR 0255): the message shows under the message's editor and the Template stays as read.
test('a footer tag in a transactional template is refused under the document, and nothing is saved', async () => {
  const refusal = 'A transactional template has no footer, so it cannot use the footer tags'
  worker.use(
    http.get<{ workspaceId: string; templateId: string }>(
      getSiteTemplatesGetUrl(':workspaceId', ':templateId'),
      () => HttpResponse.json({ ...STORED, purpose: 'transactional' }),
    ),
    http.put<{ workspaceId: string; templateId: string }, SiteUpdateTemplateInput>(
      getSiteTemplatesUpdateUrl(':workspaceId', ':templateId'),
      () => siteRefusal(400, { fields: { doc: refusal } }),
    ),
  )

  const { screen } = await renderWithRouter(<TemplateEditPage />, EDIT_ROUTE)
  await screen.getByText('Welcome to the course').click()
  await userEvent.keyboard('{End} {{ unsubscribe_url }}')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText(refusal)).toBeVisible()
  await expect.element(screen.getByText('Template updated')).not.toBeInTheDocument()
})

test('leaving with changes asks, and after a Save leaving asks nothing', async () => {
  let current = STORED
  worker.use(
    http.get<{ workspaceId: string; templateId: string }>(
      getSiteTemplatesGetUrl(':workspaceId', ':templateId'),
      () => HttpResponse.json(current),
    ),
    http.put<{ workspaceId: string; templateId: string }, SiteUpdateTemplateInput>(
      getSiteTemplatesUpdateUrl(':workspaceId', ':templateId'),
      async ({ request }) => {
        const body = zSiteTemplatesUpdateBody.parse(await request.json())
        current = zSiteTemplatesUpdateResponse.parse({ ...STORED, ...body, revision: 2 })
        return HttpResponse.json(current)
      },
    ),
  )
  const { screen, router } = await renderWithRouter(<TemplateEditPage />, EDIT_ROUTE)
  await screen.getByText('Welcome to the course').click()
  await userEvent.keyboard('{End}, rewritten')
  await screen.getByRole('link', { name: 'Cancel' }).click()

  await expect.element(screen.getByRole('dialog', { name: 'Leave without saving?' })).toBeVisible()
  await screen.getByRole('button', { name: 'Keep editing' }).click()
  await screen.getByRole('button', { name: 'Save' }).click()
  await expect.element(screen.getByText('Template updated')).toBeInTheDocument()
  await screen.getByRole('link', { name: 'Cancel' }).click()

  await expect.poll(() => router.state.location.pathname).toBe('/workspaces/101/templates')
})
