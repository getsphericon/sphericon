import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { page as browser } from 'vitest/browser'

import type {
  SiteOnsiteFormDetail,
  SiteOnsiteFormInput,
} from '../../generated/site-orval/models.ts'
import {
  getSiteOnsiteFormsGetUrl,
  getSiteOnsiteFormsUpdateUrl,
} from '../../generated/site-orval/site-on-site-forms/site-on-site-forms.ts'
import { Route as editRoute } from '../../routes/workspaces/$workspaceId/onsite-forms_/$onsiteFormId/edit.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { UNSAVED_BRAND_KIT } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { OnsiteFormEditorPage } from './editor.tsx'

test('edits the first name label and engagement permission statement in the popup', async () => {
  await browser.viewport(1280, 900)
  const draft: SiteOnsiteFormDetail = {
    id: '200',
    name: 'Email signup',
    format: 'popup',
    purpose: 'capture',
    activityState: 'inactive',
    liveVersion: null,
    draftVersion: 1,
    archivedAt: null,
    revision: 1,
    liveSegment: null,
    definition: {
      segmentVersion: null,
      audience: 'everyone',
      content: {
        content: [],
        root: {
          props: {
            theme: {
              background: UNSAVED_BRAND_KIT.backgroundColor,
              text: UNSAVED_BRAND_KIT.textColor,
              accent: UNSAVED_BRAND_KIT.accentColor,
              accentText: UNSAVED_BRAND_KIT.buttonTextColor,
            },
            capture: [
              { type: 'Email', props: { id: 'email', label: 'Email' } },
              { type: 'FirstName', props: { id: 'first-name', label: 'First name' } },
              { type: 'Permission', props: { id: 'permission', label: 'Allow tracking' } },
              { type: 'Button', props: { id: 'submit', label: 'Sign up', action: 'submit' } },
            ],
            success: [{ type: 'Heading', props: { id: 'thanks', text: 'Thank you' } }],
          },
        },
      },
    },
  }
  worker.use(
    http.get<{ workspaceId: string; onsiteFormId: string }>(
      getSiteOnsiteFormsGetUrl(':workspaceId', ':onsiteFormId'),
      () => HttpResponse.json(draft),
    ),
    http.put<{ workspaceId: string; onsiteFormId: string }, SiteOnsiteFormInput>(
      getSiteOnsiteFormsUpdateUrl(':workspaceId', ':onsiteFormId'),
      async ({ request }) => {
        const saved = await request.json()
        draft.definition = { ...saved.definition, segmentVersion: null }
        draft.revision += 1
        return HttpResponse.json(draft)
      },
    ),
  )

  const mount = async () =>
    renderWithRouter(
      <OnsiteFormEditorPage />,
      routeMount(editRoute, { workspaceId: '101', onsiteFormId: draft.id }),
    )
  const editor = await mount()
  const canvas = browser.frameLocator(browser.getByTitle('Form canvas'))
  const label = browser.getByRole('textbox', { name: 'Label' })
  await expect.element(canvas.getByText('Allow tracking', { exact: true })).toBeVisible()
  await expectAccessible()
  await browser.getByRole('button', { name: 'First name', exact: true }).last().click()
  await label.fill('What should we call you?')
  await expect.element(canvas.getByText('What should we call you?')).toBeVisible()

  await browser.getByRole('button', { name: 'Permission', exact: true }).last().click()
  await label.fill('')
  await browser.getByRole('button', { name: 'Save draft' }).click()
  await expect
    .element(
      browser.getByRole('alert').filter({
        hasText:
          'Enter plain text in the Permission block on the capture step (up to 2000 characters).',
      }),
    )
    .toBeVisible()
  await expect.element(label).toBeInvalid()
  await label.fill('Allow tracking of opens and clicks')
  await expect.element(canvas.getByText('Allow tracking of opens and clicks')).toBeVisible()
  await browser.getByRole('button', { name: 'Save draft' }).click()
  await expect.element(browser.getByText('On-site form draft saved')).toBeVisible()

  await editor.screen.unmount()
  await mount()
  await expect.element(canvas.getByText('What should we call you?')).toBeVisible()
  await expect.element(canvas.getByText('Allow tracking of opens and clicks')).toBeVisible()
})
