import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  handleSiteRulesPublish,
  handleSiteRulesDeactivate,
  handleSiteRulesDelete,
  handleSiteRulesList,
  handleSiteRulesReview,
} from '../../generated/site/msw.gen.ts'
import { HostUse } from '../../generated/site/types.gen.ts'
import type { SiteRuleResource } from '../../generated/site/types.gen.ts'
import { Route as rulesRoute } from '../../routes/workspaces/$workspaceId/rules/index.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  connectionAuthor,
  EMPTY_CONDITION,
  NO_DRAFT_REVIEW,
  page,
  testId,
  TIMESTAMPS,
} from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { confirmPublish } from '../../test/publishConfirmation.ts'
import { requestTarget } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { RulesListPage } from './list.tsx'

const LIST_ROUTE = routeMount(rulesRoute, { workspaceId: 'TestWs01' })
const LIST_REQUEST = 'GET /site/workspaces/TestWs01/rules?page=1&pageSize=10'

const PUBLISH_DIALOG = 'Publish this rule?'

const WELCOME: SiteRuleResource = {
  activatedAt: null,
  discardedAt: null,
  id: testId(1),
  name: 'Tag signups',
  status: 'inactive',
  live: null,
  draft: {
    number: 1,
    condition: EMPTY_CONDITION,
    triggerEvents: ['signed_up', 'trial_started'],
    actions: [{ type: 'apply_tag', tag: 'new' }],
  },
  revision: 1,
  ...TIMESTAMPS,
}
const LIVE: SiteRuleResource = {
  ...WELCOME,
  id: testId(2),
  name: 'Untag churned',
  status: 'active',
  live: WELCOME.draft,
  draft: null,
}

test('lists the workspace rules with their trigger events and status', async () => {
  worker.use(handleSiteRulesList({ body: page([WELCOME, LIVE], 2) }))

  const { screen } = await renderWithRouter(<RulesListPage />, LIST_ROUTE)

  await expect.element(screen.getByText('Tag signups')).toBeInTheDocument()
  await expectAccessible()
  await expect.element(screen.getByText('Untag churned')).toBeInTheDocument()
  await expect.element(screen.getByText('signed_up, trial_started').first()).toBeInTheDocument()
  await expect.element(screen.getByText('Inactive')).toBeInTheDocument()
  await expect.element(screen.getByText('Active')).toBeInTheDocument()
})

test('publishing an inactive rule calls publish and refreshes the list', async () => {
  const published: string[] = []
  const listRequests: string[] = []
  worker.use(
    handleSiteRulesList(({ request }) => {
      listRequests.push(requestTarget(request))
      return HttpResponse.json(
        page(published.length > 0 ? [{ ...WELCOME, status: 'active' }] : [WELCOME]),
      )
    }),
    handleSiteRulesReview({ body: NO_DRAFT_REVIEW }),
    handleSiteRulesPublish(({ params }) => {
      published.push(params.id)
      return HttpResponse.json({ ...WELCOME, status: 'active' })
    }),
  )

  const { screen } = await renderWithRouter(<RulesListPage />, LIST_ROUTE)
  await expect.element(screen.getByText('Inactive')).toBeInTheDocument()

  await screen.getByRole('button', { name: 'More actions' }).first().click()
  await screen.getByRole('menuitem', { name: 'Publish' }).click()
  await confirmPublish(screen, PUBLISH_DIALOG)

  await expect.poll(() => published).toEqual([testId(1)])
  await expect.element(screen.getByText('Rule published')).toBeInTheDocument()
  await expect.poll(() => listRequests).toEqual([LIST_REQUEST, LIST_REQUEST])
  await expect.element(screen.getByText('Active')).toBeInTheDocument()
})

// Publish from a row asks first, as on the detail page, with the review of that row's draft.
test('Publish from the row menu confirms with the draft review and publishes only once confirmed', async () => {
  const published: string[] = []
  const reviewed: string[] = []
  worker.use(
    handleSiteRulesList({ body: page([WELCOME], 1) }),
    handleSiteRulesReview(({ params }) => {
      reviewed.push(params.id)
      return HttpResponse.json({
        revision: 1,
        authors: [connectionAuthor('agent.example')],
        hosts: [{ host: 'hooks.example.net', new: false, uses: [HostUse.HTTP] }],
      })
    }),
    handleSiteRulesPublish(({ params }) => {
      published.push(params.id)
      return HttpResponse.json({ ...WELCOME, status: 'active' })
    }),
  )

  const { screen } = await renderWithRouter(<RulesListPage />, LIST_ROUTE)
  await screen.getByRole('button', { name: 'More actions' }).first().click()
  await screen.getByRole('menuitem', { name: 'Publish' }).click()

  const dialog = screen.getByRole('dialog', { name: PUBLISH_DIALOG })
  await expect
    .element(
      dialog.getByRole('list', { name: 'Authors' }).getByText('Connection acting for Lena Park'),
    )
    .toBeVisible()
  await expectAccessible()
  const host = dialog.getByRole('list', { name: 'Hosts' }).getByRole('listitem')
  await expect.element(host.getByText('hooks.example.net', { exact: true })).toBeVisible()
  await expect.element(host.getByText('HTTP', { exact: true })).toBeVisible()
  expect(reviewed).toEqual([testId(1)])
  await dialog.getByRole('button', { name: 'Cancel' }).click()
  await expect.element(dialog).not.toBeInTheDocument()
  expect(published).toEqual([])

  await screen.getByRole('button', { name: 'More actions' }).first().click()
  await screen.getByRole('menuitem', { name: 'Publish' }).click()
  await confirmPublish(screen, PUBLISH_DIALOG)

  await expect.poll(() => published).toEqual([testId(1)])
  await expect.element(screen.getByText('Rule published')).toBeInTheDocument()
  // The second confirmation read the review again, not the one the first showed.
  expect(reviewed).toEqual([testId(1), testId(1)])
})

test('deactivating an active rule calls deactivate', async () => {
  const deactivated: string[] = []
  worker.use(
    handleSiteRulesList({ body: page([LIVE], 1) }),
    handleSiteRulesDeactivate(({ params }) => {
      deactivated.push(params.id)
      return HttpResponse.json({ ...LIVE, status: 'inactive' })
    }),
  )

  const { screen } = await renderWithRouter(<RulesListPage />, LIST_ROUTE)
  await expect.element(screen.getByText('Untag churned')).toBeInTheDocument()

  await screen.getByRole('button', { name: 'More actions' }).first().click()
  await screen.getByRole('menuitem', { name: 'Deactivate' }).click()

  await expect.poll(() => deactivated).toEqual([testId(2)])
  await expect.element(screen.getByText('Rule deactivated')).toBeInTheDocument()
})

test('a failed publish shows the problem', async () => {
  worker.use(
    handleSiteRulesList({ body: page([WELCOME], 1) }),
    handleSiteRulesReview({ body: NO_DRAFT_REVIEW }),
    handleSiteRulesPublish(() => problem(422, { detail: 'a Rule needs an Action' })),
  )

  const { screen } = await renderWithRouter(<RulesListPage />, LIST_ROUTE)
  await expect.element(screen.getByText('Tag signups')).toBeInTheDocument()

  await screen.getByRole('button', { name: 'More actions' }).first().click()
  await screen.getByRole('menuitem', { name: 'Publish' }).click()
  await confirmPublish(screen, PUBLISH_DIALOG)

  await expect.element(screen.getByText('Failed to change rule status')).toBeInTheDocument()
  await expect.element(screen.getByText('a Rule needs an Action')).toBeInTheDocument()
})

test('a rule is deleted, never archived, after a confirmation', async () => {
  const deleted: string[] = []
  worker.use(
    handleSiteRulesList({ body: page([WELCOME], 1) }),
    handleSiteRulesDelete(({ params }) => {
      deleted.push(params.id)
      return new HttpResponse(null, { status: 204 })
    }),
  )

  const { screen } = await renderWithRouter(<RulesListPage />, LIST_ROUTE)
  await expect.element(screen.getByText('Tag signups')).toBeInTheDocument()
  await screen.getByRole('button', { name: 'More actions' }).first().click()
  await expect.element(screen.getByRole('menuitem', { name: 'Archive' })).not.toBeInTheDocument()
  await screen.getByRole('menuitem', { name: 'Delete' }).click()
  expect(deleted).toEqual([])
  await expect.element(screen.getByRole('dialog')).toBeVisible()
  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Delete' }).click()

  await expect.poll(() => deleted).toEqual([testId(1)])
  await expect.element(screen.getByText('Rule deleted')).toBeInTheDocument()
})
