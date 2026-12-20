import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { page, userEvent } from 'vitest/browser'

import {
  handleSiteOnsiteFormsGet,
  handleSiteOnsiteFormsPublish,
  handleSiteOnsiteFormsReview,
  handleSiteOnsiteFormsRevert,
  handleSiteWorkspacesList,
} from '../../generated/site/msw.gen.ts'
import type { SiteOnsiteFormDetail } from '../../generated/site/types.gen.ts'
import { Route } from '../../routes/workspaces/$workspaceId/onsite-forms/$onsiteFormId/index.tsx'
import { inTurn } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { workspace } from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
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
      () =>
        problem(409, {
          detail: 'The form changed. Review it again.',
          code: 'revision_changed',
        }),
      () => {
        saved = { ...saved, draftVersion: null, liveVersion: 2, revision: 4 }
        return HttpResponse.json(saved)
      },
    )
    worker.use(
      handleSiteWorkspacesList({ body: [workspace({ permissions: ['onsite_forms:publish'] })] }),
      handleSiteOnsiteFormsGet(() => HttpResponse.json(saved)),
      handleSiteOnsiteFormsReview(() =>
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
      handleSiteOnsiteFormsPublish(async ({ request }) => {
        const body = await request.json()
        published.push(body.revision)
        return publishResult()
      }),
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
    await expect.element(page.getByText('Live version 1')).toBeVisible()
    await expect.element(dialog).not.toBeInTheDocument()
    await expect.element(review).toBeEnabled()
    review.element().focus()
    await userEvent.keyboard('{Enter}')
    await expect.element(dialog.getByText('Saved revision 3')).toBeVisible()
    await dialog.getByRole('button', { name: 'Publish', exact: true }).click()
    await expect.element(page.getByText('Live version 2')).toBeVisible()
    expect(published).toEqual([2, 3])
  },
)

test('an author can read the review and Revert without the Publish permission', async () => {
  let saved = form
  const reverted: number[] = []
  worker.use(
    handleSiteWorkspacesList({ body: [workspace({ permissions: [] })] }),
    handleSiteOnsiteFormsGet(() => HttpResponse.json(saved)),
    handleSiteOnsiteFormsReview({ body: { revision: form.revision, authors: [], hosts: [] } }),
    handleSiteOnsiteFormsRevert(async ({ request }) => {
      const { revision } = await request.json()
      reverted.push(revision)
      saved = { ...saved, draftVersion: null, revision: 3 }
      return HttpResponse.json(saved)
    }),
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
  await expect.element(page.getByText('No unpublished draft')).toBeVisible()
  await expect.element(page.getByText('Live version 1')).toBeVisible()
  expect(reverted).toEqual([2])
})

test('a refused publication identifies the block to repair', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [workspace({ permissions: ['onsite_forms:publish'] })] }),
    handleSiteOnsiteFormsGet({ body: form }),
    handleSiteOnsiteFormsReview({ body: { revision: form.revision, authors: [], hosts: [] } }),
    handleSiteOnsiteFormsPublish(() =>
      problem(400, {
        errors: { 'definition.content.root.props.capture[2]': 'Use this control only once.' },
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
