import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import type {
  SiteCreateTemplateInput,
  SiteUpdateTemplateInput,
} from '../../generated/site-orval/models.ts'
import { getSiteBrandKitGetMockHandler } from '../../generated/site-orval/site-brand-kit/site-brand-kit.msw.ts'
import { getSiteTemplatesListMockHandler } from '../../generated/site-orval/site-templates/site-templates.msw.ts'
import {
  getSiteTemplatesCreateUrl,
  getSiteTemplatesGetUrl,
  getSiteTemplatesUpdateUrl,
} from '../../generated/site-orval/site-templates/site-templates.ts'
import { Route as templatesEditRoute } from '../../routes/workspaces/$workspaceId/templates/$templateId/edit.tsx'
import { Route as templatesCreateRoute } from '../../routes/workspaces/$workspaceId/templates/new.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  emailTemplate,
  page,
  paragraphBlocks,
  testId,
  UNSAVED_BRAND_KIT,
} from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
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
  await expectAccessible()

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
