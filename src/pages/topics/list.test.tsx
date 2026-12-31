import { http } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import {
  getSiteTopicsCreateMockHandler,
  getSiteTopicsListMockHandler,
} from '../../generated/site-orval/site-topics/site-topics.msw.ts'
import { getSiteTopicsArchiveUrl } from '../../generated/site-orval/site-topics/site-topics.ts'
import { Route as topicsRoute } from '../../routes/workspaces/$workspaceId/settings/topics.tsx'
import { Route as newTopicRoute } from '../../routes/workspaces/$workspaceId/settings/topics/new.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { page, testId, TIMESTAMPS } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { TopicsListPage } from './list.tsx'
import { NewTopicModal } from './TopicModal.tsx'

const WORKSPACE_ID = '101'
const LIST_ROUTE = routeMount(topicsRoute, { workspaceId: WORKSPACE_ID })
const LIST = `/workspaces/${WORKSPACE_ID}/settings/topics`

const renderTopics = async (initialPath = LIST) =>
  renderWithRouter(<TopicsListPage />, {
    ...LIST_ROUTE,
    initialPath,
    destinations: [{ route: newTopicRoute, ui: <NewTopicModal /> }],
  })

const PROMOTIONS = {
  id: testId(1),
  name: 'Promotions',
  archivedAt: null,
  automations: [],
  broadcasts: [],
  ...TIMESTAMPS,
}

test('a pending topic save ignores a second submit', async () => {
  const gate = requestGate()
  const bodies: unknown[] = []
  worker.use(
    getSiteTopicsListMockHandler(page([])),
    getSiteTopicsCreateMockHandler(async ({ request }) => {
      bodies.push(await request.json())
      await gate.hold()
      return { id: PROMOTIONS.id }
    }),
  )
  const { screen } = await renderTopics()

  await screen.getByRole('link', { name: 'Add topic' }).first().click()
  const dialog = screen.getByRole('dialog')
  const name = dialog.getByLabelText(/^Name/)
  const save = dialog.getByRole('button', { name: 'Save' })
  await name.fill('Promotions')
  await expectAccessible()
  await save.click()
  await gate.received
  try {
    await expect.element(save).toBeDisabled()
    await expect.element(name).toBeDisabled()
    await userEvent.keyboard('{Escape}')
    await expect.element(dialog).toBeVisible()
    // A form can receive a submit even when its controls are disabled.
    name.element().closest('form')?.requestSubmit()
  } finally {
    gate.release()
  }

  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
  expect(bodies).toEqual([{ name: 'Promotions' }])
})

test('a live sender prevents archive and the reason appears once', async () => {
  worker.use(
    getSiteTopicsListMockHandler(page([PROMOTIONS])),
    http.post(getSiteTopicsArchiveUrl(WORKSPACE_ID, PROMOTIONS.id), () =>
      siteRefusal(409, {
        fields: {},
        form: 'The topic is in use.',
        usedBy: [{ kind: 'broadcast', name: 'December newsletter', id: testId(5) }],
      }),
    ),
  )
  const { screen } = await renderTopics()
  const row = screen.getByRole('row', { name: /Promotions/ })

  await row.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Archive' }).click()

  await expect.element(screen.getByText('Failed to archive topic', { exact: true })).toBeVisible()
  await expect
    .element(
      screen.getByText(
        'Still in use by: Broadcast "December newsletter". Change or finish those first.',
      ),
    )
    .toBeVisible()
  await expect.element(screen.getByText('The topic is in use.')).not.toBeInTheDocument()
  await expect.element(row).toBeVisible()
})
