import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { page, userEvent } from 'vitest/browser'

import type { SiteOnsiteFormDetail, RevisionInput } from '../../generated/site-orval/models.ts'
import {
  getSiteOnsiteFormsReviewMockHandler,
  getSiteOnsiteFormsGetMockHandler,
} from '../../generated/site-orval/site-on-site-forms/site-on-site-forms.msw.ts'
import {
  getSiteOnsiteFormsGetUrl,
  getSiteOnsiteFormsReviewUrl,
  getSiteOnsiteFormsPublishUrl,
  getSiteOnsiteFormsRevertUrl,
} from '../../generated/site-orval/site-on-site-forms/site-on-site-forms.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route } from '../../routes/workspaces/$workspaceId/onsite-forms_/$onsiteFormId/index.tsx'
import { inTurn } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { workspace } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { OnsiteFormDetailPage } from './detail.tsx'

const form: SiteOnsiteFormDetail = {
  id: '200',
  name: 'Newsletter signup',
  format: 'popup',
  activityState: 'active',
  liveVersion: 1,
  draftVersion: 2,
  archivedAt: null,
  revision: 2,
  liveSegment: null,
}

test(
  'reviews Authors and hosts, then reads the new Revision after a stale Publish',
  { timeout: 30_000 },
  async () => {
    let saved = form
    const published: number[] = []
    const publishResult = inTurn(
      () => siteRefusal(409, { fields: {}, form: 'The form changed. Review it again.' }),
      () => {
        saved = { ...saved, draftVersion: null, liveVersion: 2, revision: 4 }
        return HttpResponse.json(saved)
      },
    )
    worker.use(
      getSiteWorkspacesListMockHandler([workspace({ permissions: ['onsite_forms:publish'] })]),
      http.get<{ workspaceId: string; onsiteFormId: string }>(
        getSiteOnsiteFormsGetUrl(':workspaceId', ':onsiteFormId'),
        () => HttpResponse.json(saved),
      ),
      http.get<{ workspaceId: string; onsiteFormId: string }>(
        getSiteOnsiteFormsReviewUrl(':workspaceId', ':onsiteFormId'),
        () =>
          HttpResponse.json({
            revision: saved.revision,
            authors: [
              {
                kind: 'user',
                user: { id: '102', name: 'Ann Lee' },
                firstWriteAt: '2026-12-17T12:00:00Z',
                lastWriteAt: '2026-12-17T12:00:00Z',
              },
            ],
            hosts: [{ host: 'newsletter.example.com', new: true, uses: ['link'] }],
          }),
      ),
      http.post<{ workspaceId: string; onsiteFormId: string }, RevisionInput>(
        getSiteOnsiteFormsPublishUrl(':workspaceId', ':onsiteFormId'),
        async ({ request }) => {
          const body = await request.json()
          published.push(body.revision)
          return publishResult()
        },
      ),
    )
    await renderWithRouter(
      <OnsiteFormDetailPage />,
      routeMount(Route, { workspaceId: '101', onsiteFormId: form.id }),
    )
    const review = page.getByRole('button', { name: 'Publish', exact: true })
    const dialog = page.getByRole('dialog', { name: 'Review publication' })
    await review.click()
    await expect.element(dialog.getByText('Saved revision 2')).toBeVisible()
    await expect.element(dialog.getByText('Ann Lee in the app')).toBeVisible()
    await expect.element(dialog.getByText('newsletter.example.com')).toBeVisible()
    await expect.element(dialog.getByText('New', { exact: true })).toBeVisible()
    await expectAccessible()
    saved = { ...saved, revision: 3 }
    await dialog.getByRole('button', { name: 'Publish', exact: true }).click()
    await expect.element(page.getByText('The form changed. Review it again.')).toBeVisible()
    // The status still opens the unpublished changes as its details.
    await expect.element(page.getByRole('button', { name: 'Active' })).toBeVisible()
    await expect.element(dialog).not.toBeInTheDocument()
    await expect.element(review).toBeEnabled()
    review.element().focus()
    await userEvent.keyboard('{Enter}')
    await expect.element(dialog.getByText('Saved revision 3')).toBeVisible()
    await dialog.getByRole('button', { name: 'Publish', exact: true }).click()
    await expect.element(page.getByRole('button', { name: 'Active' })).not.toBeInTheDocument()
    await expect.element(page.getByText('Active', { exact: true })).toBeVisible()
    expect(published).toEqual([2, 3])
  },
)

test('an author can read the review and Revert without the Publish permission', async () => {
  let saved = form
  const reverted: number[] = []
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: [] })]),
    http.get<{ workspaceId: string; onsiteFormId: string }>(
      getSiteOnsiteFormsGetUrl(':workspaceId', ':onsiteFormId'),
      () => HttpResponse.json(saved),
    ),
    getSiteOnsiteFormsReviewMockHandler({ revision: form.revision, authors: [], hosts: [] }),
    http.post<{ workspaceId: string; onsiteFormId: string }, RevisionInput>(
      getSiteOnsiteFormsRevertUrl(':workspaceId', ':onsiteFormId'),
      async ({ request }) => {
        const { revision } = await request.json()
        reverted.push(revision)
        saved = { ...saved, draftVersion: null, revision: 3 }
        return HttpResponse.json(saved)
      },
    ),
  )
  await renderWithRouter(
    <OnsiteFormDetailPage />,
    routeMount(Route, { workspaceId: '101', onsiteFormId: form.id }),
  )
  await page.getByRole('button', { name: 'Publish', exact: true }).click()
  const review = page.getByRole('dialog', { name: 'Review publication' })
  await expect.element(review.getByRole('button', { name: 'Publish', exact: true })).toBeDisabled()
  await expect
    .element(review.getByText('You need permission to publish on-site forms.'))
    .toBeVisible()
  await review.getByRole('button', { name: 'Cancel' }).click()

  await page.getByRole('button', { name: 'Revert', exact: true }).click()
  const revert = page.getByRole('dialog', { name: 'Revert to the live version?' })
  await revert.getByRole('button', { name: 'Revert', exact: true }).click()
  // The status has no unpublished changes left to open as its details.
  await expect.element(page.getByRole('button', { name: 'Active' })).not.toBeInTheDocument()
  await expect.element(page.getByText('Active', { exact: true })).toBeVisible()
  expect(reverted).toEqual([2])
})

test('a refused publication identifies the block to repair', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['onsite_forms:publish'] })]),
    getSiteOnsiteFormsGetMockHandler(form),
    getSiteOnsiteFormsReviewMockHandler({ revision: form.revision, authors: [], hosts: [] }),
    http.post<{ workspaceId: string; onsiteFormId: string }, RevisionInput>(
      getSiteOnsiteFormsPublishUrl(':workspaceId', ':onsiteFormId'),
      () =>
        siteRefusal(400, {
          fields: { 'definition.content.root.props.capture[2]': 'Use this control only once.' },
        }),
    ),
  )
  await renderWithRouter(
    <OnsiteFormDetailPage />,
    routeMount(Route, { workspaceId: '101', onsiteFormId: form.id }),
  )
  await page.getByRole('button', { name: 'Publish', exact: true }).click()
  await page.getByRole('dialog').getByRole('button', { name: 'Publish', exact: true }).click()
  const refusal = page.getByRole('alert').getByRole('listitem')
  await expect.element(refusal).toBeVisible()
  await expect.element(refusal).toMatchTextContent('Capture step, block 3')
  await expect.element(refusal).toMatchTextContent('Use this control only once.')
})
