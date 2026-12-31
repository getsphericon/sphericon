import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { page, userEvent } from 'vitest/browser'

import type { SiteOnsiteFormDetail, RevisionInput } from '../../generated/site-orval/models.ts'
import {
  getSiteOnsiteFormsReviewMockHandler,
  getSiteOnsiteFormsGetMockHandler,
} from '../../generated/site-orval/site-on-site-forms/site-on-site-forms.msw.ts'
import {
  getSiteOnsiteFormsReviewUrl,
  getSiteOnsiteFormsPublishUrl,
  getSiteOnsiteFormsRevertUrl,
} from '../../generated/site-orval/site-on-site-forms/site-on-site-forms.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route } from '../../routes/workspaces/$workspaceId/onsite-forms_/$onsiteFormId/index.tsx'
import { Route as privacyRoute } from '../../routes/workspaces/$workspaceId/settings/privacy.tsx'
import { inTurn } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { workspace } from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { revisioned } from '../../test/revisioned.ts'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { OnsiteFormDetailPage } from './detail.tsx'

const form: SiteOnsiteFormDetail = {
  id: '200',
  name: 'Newsletter signup',
  format: 'popup',
  purpose: 'capture',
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
    const record = revisioned(form)
    const published: unknown[] = []
    const publishResult = inTurn(
      () => siteRefusal(409, { fields: {}, form: 'The form changed. Review it again.' }),
      () => record.write(() => ({ draftVersion: null, liveVersion: 2 })),
    )
    worker.use(
      getSiteWorkspacesListMockHandler([workspace({ permissions: ['onsite_forms:publish'] })]),
      getSiteOnsiteFormsGetMockHandler(() => record.current),
      http.get<{ workspaceId: string; onsiteFormId: string }>(
        getSiteOnsiteFormsReviewUrl(':workspaceId', ':onsiteFormId'),
        () =>
          HttpResponse.json({
            revision: record.current.revision,
            authors: [
              {
                kind: 'user',
                user: { id: '102', name: 'Ann Lee' },
                firstWriteAt: '2026-12-17T12:00:00Z',
                lastWriteAt: '2026-12-17T12:00:00Z',
              },
            ],
            hosts: [{ host: 'newsletter.example.com', new: true, uses: ['link'] }],
            afterSubmit: null,
          }),
      ),
      http.post<{ workspaceId: string; onsiteFormId: string }, RevisionInput>(
        getSiteOnsiteFormsPublishUrl(':workspaceId', ':onsiteFormId'),
        recording(published, publishResult),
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
    record.changeElsewhere({})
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
    expect(published).toEqual([{ revision: 2 }, { revision: 3 }])
  },
)

test('an author can read the review and Revert without the Publish permission', async () => {
  const record = revisioned(form)
  const reverted: unknown[] = []
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: [] })]),
    getSiteOnsiteFormsGetMockHandler(() => record.current),
    getSiteOnsiteFormsReviewMockHandler({
      revision: form.revision,
      authors: [],
      hosts: [],
      afterSubmit: null,
    }),
    http.post<{ workspaceId: string; onsiteFormId: string }, RevisionInput>(
      getSiteOnsiteFormsRevertUrl(':workspaceId', ':onsiteFormId'),
      recording(reverted, () => record.write(() => ({ draftVersion: null }))),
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
  const revert = page.getByRole('dialog', { name: 'Revert form' })
  await revert.getByRole('button', { name: 'Revert', exact: true }).click()
  // The status has no unpublished changes left to open as its details.
  await expect.element(page.getByRole('button', { name: 'Active' })).not.toBeInTheDocument()
  await expect.element(page.getByText('Active', { exact: true })).toBeVisible()
  expect(reverted).toEqual([{ revision: 2 }])
})

test('a refused publication identifies the block to repair', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['onsite_forms:publish'] })]),
    getSiteOnsiteFormsGetMockHandler(form),
    getSiteOnsiteFormsReviewMockHandler({
      revision: form.revision,
      authors: [],
      hosts: [],
      afterSubmit: null,
    }),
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

async function openReview() {
  await page.getByRole('button', { name: 'Publish', exact: true }).click()
}

test.each([
  {
    refused: 'review',
    url: getSiteOnsiteFormsReviewUrl(':workspaceId', ':onsiteFormId'),
    ask: openReview,
  },
  {
    refused: 'Publish',
    url: getSiteOnsiteFormsPublishUrl(':workspaceId', ':onsiteFormId'),
    ask: async () => {
      await openReview()
      await expect.element(page.getByRole('dialog')).toBeVisible()
      await expectAccessible()
      await page.getByRole('dialog').getByRole('button', { name: 'Publish', exact: true }).click()
    },
  },
])(
  'a $refused refused for the missing confirmation email links to that setting',
  async ({ url, ask }) => {
    worker.use(
      getSiteWorkspacesListMockHandler([
        workspace({ permissions: ['onsite_forms:publish', 'workspace:update'] }),
      ]),
      getSiteOnsiteFormsGetMockHandler(form),
      getSiteOnsiteFormsReviewMockHandler({
        revision: form.revision,
        authors: [],
        hosts: [],
        afterSubmit: null,
      }),
    )
    worker.use(
      http.all(url, () =>
        siteRefusal(409, {
          fields: {},
          form: 'set up the confirmation email first',
          code: 'confirmation_email_required',
        }),
      ),
    )
    const { router } = await renderWithRouter(
      <OnsiteFormDetailPage />,
      routeMount(Route, { workspaceId: '101', onsiteFormId: form.id }),
    )
    await ask()
    await expect.element(page.getByText(/set up the confirmation email first/)).toBeVisible()
    await expectAccessible()
    const link = page.getByRole('link', { name: 'Set up the confirmation email' })
    await expect
      .element(link)
      .toHaveAttribute('href', '/workspaces/101/settings/privacy#confirmation-email')
    await link.click()
    await expect
      .poll(() => router.state.location)
      .toMatchObject({
        pathname: routeMount(privacyRoute, { workspaceId: '101' }).initialPath,
        hash: 'confirmation-email',
      })
  },
)

test('a member who cannot open the setting reads the refusal without a link to it', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: [] })]),
    getSiteOnsiteFormsGetMockHandler(form),
    http.get(getSiteOnsiteFormsReviewUrl(':workspaceId', ':onsiteFormId'), () =>
      siteRefusal(409, {
        fields: {},
        form: 'set up the confirmation email first',
        code: 'confirmation_email_required',
      }),
    ),
  )
  await renderWithRouter(
    <OnsiteFormDetailPage />,
    routeMount(Route, { workspaceId: '101', onsiteFormId: form.id }),
  )
  await openReview()
  await expect.element(page.getByText('set up the confirmation email first')).toBeVisible()
  await expectAccessible()
  await expect
    .element(page.getByRole('link', { name: 'Set up the confirmation email' }))
    .not.toBeInTheDocument()
})

test.each([
  {
    follows: 'the confirmation email and the block',
    afterSubmit: { confirmationEmail: true, checkInbox: true },
    role: 'paragraph',
    text: 'the thank-you step shows the “Check your inbox” block',
  },
  {
    follows: 'the confirmation email the thank-you step does not mention',
    afterSubmit: { confirmationEmail: true, checkInbox: false },
    role: 'alert',
    text: 'Add the “Check your inbox” block to it.',
  },
  {
    follows: 'a request to confirm after an unsubscribe from everything alone, without the block,',
    afterSubmit: { confirmationEmail: false, checkInbox: true },
    role: 'paragraph',
    text: 'The “Check your inbox” block does not show.',
  },
  {
    follows: 'a request to confirm after an unsubscribe from everything alone',
    afterSubmit: { confirmationEmail: false, checkInbox: false },
    role: 'paragraph',
    text: /only a visitor who unsubscribed from everything is asked to confirm the address/,
  },
] as const)(
  'the review says that $follows follows a submit and leaves Publish open',
  async ({ afterSubmit, role, text }) => {
    worker.use(
      getSiteWorkspacesListMockHandler([workspace({ permissions: ['onsite_forms:publish'] })]),
      getSiteOnsiteFormsGetMockHandler(form),
      getSiteOnsiteFormsReviewMockHandler({
        revision: form.revision,
        authors: [],
        hosts: [],
        afterSubmit,
      }),
    )
    const { router } = await renderWithRouter(
      <OnsiteFormDetailPage />,
      routeMount(Route, { workspaceId: '101', onsiteFormId: form.id }),
    )
    await openReview()
    const review = page.getByRole('dialog', { name: 'Review publication' })
    await expect.element(review.getByRole(role).filter({ hasText: text })).toBeVisible()
    await expect.element(review.getByRole('button', { name: 'Publish', exact: true })).toBeEnabled()
    await expectAccessible()
    await review.getByRole('link', { name: 'Verified address setting' }).click()
    await expect
      .poll(() => router.state.location)
      .toMatchObject({
        pathname: routeMount(privacyRoute, { workspaceId: '101' }).initialPath,
        hash: 'verified-address',
      })
  },
)
