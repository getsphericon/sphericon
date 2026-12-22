import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import {
  getSiteTopicsArchiveMockHandler,
  getSiteTopicsCreateMockHandler,
  getSiteTopicsListMockHandler,
  getSiteTopicsUnarchiveMockHandler,
  getSiteTopicsUpdateMockHandler,
} from '../../generated/site-orval/site-topics/site-topics.msw.ts'
import {
  getSiteTopicsArchiveUrl,
  getSiteTopicsCreateUrl,
  getSiteTopicsUnarchiveUrl,
} from '../../generated/site-orval/site-topics/site-topics.ts'
import { Route as topicsRoute } from '../../routes/workspaces/$workspaceId/topics.tsx'
import { Route as newTopicRoute } from '../../routes/workspaces/$workspaceId/topics/new.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { leaveBeforeAnswer } from '../../test/leaveBeforeAnswer.ts'
import { page, testId, TIMESTAMPS } from '../../test/payloads.ts'
import { idle } from '../../test/queryClients.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { TopicsListPage } from './list.tsx'
import { NewTopicModal } from './TopicModal.tsx'

const WORKSPACE_ID = '101'
const LIST_ROUTE = routeMount(topicsRoute, { workspaceId: WORKSPACE_ID })
const ARCHIVED_ROUTE = withSearch(LIST_ROUTE, { archived: 'true' })
const LIST = `/workspaces/${WORKSPACE_ID}/topics`
const NEW = `${LIST}/new`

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
const UPDATES = {
  id: testId(2),
  name: 'Product updates',
  archivedAt: null,
  automations: [],
  broadcasts: [],
  ...TIMESTAMPS,
}

test('lists the workspace topics', async () => {
  worker.use(getSiteTopicsListMockHandler(page([PROMOTIONS, UPDATES])))

  const { screen } = await renderTopics()

  await expect.element(screen.getByRole('heading', { level: 1, name: 'Topics' })).toBeVisible()
  await expectAccessible()
  await expect.element(screen.getByText('Promotions')).toBeInTheDocument()
  await expect.element(screen.getByText('Product updates')).toBeInTheDocument()
})

test('the empty state says what a topic is for and that none is needed to send', async () => {
  worker.use(getSiteTopicsListMockHandler(page([])))

  const { screen } = await renderTopics()

  await expect.element(screen.getByText('No topics yet')).toBeInTheDocument()
  await expect.element(screen.getByText(/one opt-out stops them all/)).toBeInTheDocument()
  await expect.element(screen.getByText(/You do not need a topic to send/)).toBeInTheDocument()
})

test('creates a topic from its name and refreshes the list', async () => {
  const bodies: unknown[] = []
  const listed: (typeof PROMOTIONS)[] = []
  worker.use(
    getSiteTopicsListMockHandler(() => page(listed)),
    getSiteTopicsCreateMockHandler(async ({ request }) => {
      bodies.push(await request.json())
      listed.push(PROMOTIONS)
      return { id: PROMOTIONS.id }
    }),
  )
  const { screen } = await renderTopics()

  await screen.getByRole('link', { name: 'Add topic' }).first().click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Name/).fill('Promotions')
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => bodies).toEqual([{ name: 'Promotions' }])
  await expect.element(screen.getByRole('button', { name: 'Promotions' })).toBeVisible()
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
})

test('an empty create response keeps the dialog open and reports the failure', async () => {
  worker.use(
    getSiteTopicsListMockHandler(page([])),
    http.post(getSiteTopicsCreateUrl(WORKSPACE_ID), () => new HttpResponse(null, { status: 201 })),
  )
  const { screen } = await renderTopics()

  await screen.getByRole('link', { name: 'Add topic' }).first().click()
  const dialog = screen.getByRole('dialog')
  const name = dialog.getByLabelText(/^Name/)
  await name.fill('Promotions')
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('Failed to save topic')).toBeVisible()
  await expect.element(name).toHaveValue('Promotions')
})

test('a duplicate name stays in the dialog and can be corrected', async () => {
  let listed = [PROMOTIONS]
  const taken = 'a topic named "Promotions" already exists: choose another name'
  worker.use(
    getSiteTopicsListMockHandler(() => page(listed)),
    http.post(
      getSiteTopicsCreateUrl(WORKSPACE_ID),
      () => HttpResponse.json({ fields: { name: taken } }, { status: 409 }),
      { once: true },
    ),
    getSiteTopicsCreateMockHandler(async ({ request }) => {
      const { name } = await request.json()
      listed = [...listed, { ...UPDATES, name }]
      return { id: UPDATES.id }
    }),
  )
  const { screen } = await renderTopics()

  await screen.getByRole('link', { name: 'Add topic' }).first().click()
  const dialog = screen.getByRole('dialog')
  const name = dialog.getByLabelText(/^Name/)
  const save = dialog.getByRole('button', { name: 'Save' })
  await name.fill(PROMOTIONS.name)
  await save.click()

  await expect.element(dialog.getByText(taken)).toBeVisible()
  await expect.element(name).toHaveValue(PROMOTIONS.name)
  await name.fill('Offers')
  await expect.element(dialog.getByText(taken, { exact: true })).not.toBeInTheDocument()
  await save.click()

  await expect.element(dialog).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Offers' })).toBeVisible()
})

test('a refusal shows the general and unmatched messages alongside the field error', async () => {
  const taken = 'Choose another topic name.'
  worker.use(
    getSiteTopicsListMockHandler(page([PROMOTIONS])),
    http.post(getSiteTopicsCreateUrl(WORKSPACE_ID), () =>
      HttpResponse.json(
        {
          form: 'The topic could not be saved.',
          fields: { name: taken, revision: 'The topic was changed by another user.' },
        },
        { status: 409 },
      ),
    ),
  )
  const { screen } = await renderTopics()

  await screen.getByRole('link', { name: 'Add topic' }).first().click()
  const dialog = screen.getByRole('dialog')
  const name = dialog.getByLabelText(/^Name/)
  await name.fill('Promotions')
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect.element(name).toHaveValue('Promotions')
  await expect.element(name).toHaveAccessibleDescription(/Choose another topic name/)
  await expect.element(screen.getByText(taken, { exact: true })).toBeVisible()
  await expect
    .element(
      screen.getByText(/The topic could not be saved\.\s+The topic was changed by another user/),
    )
    .toBeVisible()

  await name.fill('Offers')
  await expect.element(dialog.getByText(taken, { exact: true })).not.toBeInTheDocument()
})

test('closing a half-typed rename asks before it drops the typed name', async () => {
  worker.use(getSiteTopicsListMockHandler(page([PROMOTIONS])))
  const { screen } = await renderTopics()

  await screen.getByRole('button', { name: 'Promotions' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Rename topic' })
  const name = dialog.getByLabelText(/^Name/)
  await name.fill('Draft topic')

  await userEvent.keyboard('{Escape}')
  await screen.getByRole('button', { name: 'Keep editing' }).click()
  await expect.element(name).toHaveValue('Draft topic')

  await userEvent.keyboard('{Escape}')
  await screen.getByRole('button', { name: 'Leave' }).click()
  await expect.element(dialog).not.toBeInTheDocument()
})

test('Add, in the header and in the empty list, leads to the address of a new topic', async () => {
  worker.use(getSiteTopicsListMockHandler(page([])))
  const { screen, router } = await renderTopics()
  await expect.element(screen.getByText('No topics yet')).toBeVisible()

  const links = screen.getByRole('link', { name: 'Add topic' })
  await expect.element(links.first()).toHaveAttribute('href', NEW)
  await expect.element(links.last()).toHaveAttribute('href', NEW)
  await links.last().click()

  await expect.element(screen.getByRole('dialog', { name: 'New topic' })).toBeVisible()
  expect(router.state.location.pathname).toBe(NEW)
})

test('closing a new topic drops the typed name and returns to the list as it was searched', async () => {
  worker.use(getSiteTopicsListMockHandler(page([PROMOTIONS], 26)))
  const { screen, router } = await renderTopics(`${NEW}?search=prom&page=2`)
  const dialog = screen.getByRole('dialog', { name: 'New topic' })
  await dialog.getByLabelText(/^Name/).fill('Half typed')

  await userEvent.keyboard('{Escape}')

  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
  expect(router.state.location.pathname).toBe(LIST)
  expect(router.state.location.search).toEqual({ search: 'prom', page: 2 })
})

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

test('renames a topic outside the current search and keeps the page and filter', async () => {
  const bodies: unknown[] = []
  let listed = [PROMOTIONS]
  worker.use(
    getSiteTopicsListMockHandler(() => page(listed, 26)),
    getSiteTopicsUpdateMockHandler(async ({ request }) => {
      bodies.push(await request.json())
      listed = []
    }),
  )
  const route = withSearch(LIST_ROUTE, { page: '2', search: 'Promotions' })
  const { screen, router } = await renderWithRouter(<TopicsListPage />, route)

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Rename' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Name/).fill('Offers')
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => bodies).toEqual([{ name: 'Offers' }])
  await expect.element(dialog).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Promotions' })).not.toBeInTheDocument()
  expect(router.state.location.search).toMatchObject({ page: 2, search: 'Promotions' })
})

test('archiving a topic calls archive and refreshes the list', async () => {
  const requests: string[] = []
  let listed = [PROMOTIONS, UPDATES]
  worker.use(
    getSiteTopicsListMockHandler(() => page(listed, 2)),
    getSiteTopicsArchiveMockHandler(async ({ request, params }) => {
      requests.push(await request.text())
      expect(params.topicId).toBe(PROMOTIONS.id)
      listed = [UPDATES]
    }),
  )
  const { screen } = await renderTopics()
  await expect.element(screen.getByText('Promotions')).toBeInTheDocument()

  await screen
    .getByRole('row', { name: /Promotions/ })
    .getByRole('button', { name: 'More actions' })
    .click()
  await screen.getByRole('menuitem', { name: 'Archive' }).click()

  await expect.element(screen.getByText('Promotions')).not.toBeInTheDocument()
  await idle()
  expect(requests).toEqual([''])
})

// An archived topic is read-only until it is restored: its menu offers no rename.
test('the archived filter lists archived topics and restores one', async () => {
  const flags: (string | null)[] = []
  const requests: string[] = []
  let listed = [{ ...PROMOTIONS, archivedAt: '2026-01-01T00:00:00Z' }]
  worker.use(
    getSiteTopicsListMockHandler(({ request }) => {
      flags.push(new URL(request.url).searchParams.get('archived'))
      return page(listed)
    }),
    getSiteTopicsUnarchiveMockHandler(async ({ request, params }) => {
      requests.push(await request.text())
      expect(params.topicId).toBe(PROMOTIONS.id)
      listed = []
    }),
  )
  const { screen } = await renderWithRouter(<TopicsListPage />, ARCHIVED_ROUTE)
  await expect.poll(() => flags).toEqual(['true'])

  const row = screen.getByRole('row', { name: /Promotions/ })
  await expect.element(row).toBeVisible()
  await expect.element(row.getByRole('button', { name: 'Promotions' })).not.toBeInTheDocument()
  await row.getByRole('button', { name: 'More actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Rename' })).not.toBeInTheDocument()
  await screen.getByRole('menuitem', { name: 'Restore' }).click()

  await expect.element(row).not.toBeInTheDocument()
  await idle()
  expect(requests).toEqual([''])
  expect(flags).toEqual(['true', 'true'])
})

test('a live sender prevents archive and the reason appears once', async () => {
  worker.use(
    getSiteTopicsListMockHandler(page([PROMOTIONS])),
    http.post(getSiteTopicsArchiveUrl(WORKSPACE_ID, PROMOTIONS.id), () =>
      HttpResponse.json(
        {
          fields: {},
          form: 'The topic is in use.',
          usedBy: [{ kind: 'broadcast', name: 'December newsletter', id: testId(5) }],
        },
        { status: 409 },
      ),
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

const restoreRefusal = 'A topic with this name already exists. Rename it before restoring.'

test.each([
  { kind: 'general', body: { fields: {}, form: restoreRefusal } },
  { kind: 'field', body: { fields: { name: restoreRefusal } } },
])(
  'a blocked restore shows its $kind reason once and refreshes the archived list',
  async ({ body }) => {
    const archived = { ...PROMOTIONS, archivedAt: '2026-01-01T00:00:00Z' }
    let listed = [archived]
    worker.use(
      getSiteTopicsListMockHandler(() => page(listed)),
      http.post(getSiteTopicsUnarchiveUrl(WORKSPACE_ID, archived.id), () => {
        listed = [archived, { ...UPDATES, archivedAt: archived.archivedAt }]
        return HttpResponse.json(body, { status: 409 })
      }),
    )
    const { screen } = await renderWithRouter(<TopicsListPage />, ARCHIVED_ROUTE)

    await screen.getByRole('button', { name: 'More actions' }).click()
    await screen.getByRole('menuitem', { name: 'Restore' }).click()

    await expect.element(screen.getByText('Failed to restore topic', { exact: true })).toBeVisible()
    await expect.element(screen.getByText(restoreRefusal, { exact: true })).toBeVisible()
    await expect.element(screen.getByText('Promotions')).toBeVisible()
    await expect.element(screen.getByText('Product updates')).toBeVisible()
  },
)

test.each([
  {
    reason: 'an unreadable response',
    response: () => HttpResponse.text('Unavailable', { status: 502 }),
  },
  { reason: 'a network failure', response: () => HttpResponse.error() },
])('a restore receiving $reason shows an error and keeps the row', async ({ response }) => {
  worker.use(
    getSiteTopicsListMockHandler(page([{ ...PROMOTIONS, archivedAt: '2026-01-01T00:00:00Z' }])),
    http.post(getSiteTopicsUnarchiveUrl(WORKSPACE_ID, PROMOTIONS.id), response),
  )
  const { screen } = await renderWithRouter(<TopicsListPage />, ARCHIVED_ROUTE)

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Restore' }).click()

  await expect.element(screen.getByText('Failed to restore topic', { exact: true })).toBeVisible()
  await expect.element(screen.getByText('Something went wrong. Please try again.')).toBeVisible()
  await expect.element(screen.getByText('Promotions')).toBeVisible()
})

test('a success that arrives after the person left does not pull them back', async () => {
  worker.use(getSiteTopicsListMockHandler(page([])))
  const gate = requestGate()
  worker.use(
    http.post(getSiteTopicsCreateUrl(WORKSPACE_ID), async () => {
      await gate.hold()
      return HttpResponse.json({ id: testId(1) }, { status: 201 })
    }),
  )
  const { screen, router, queryClient } = await renderTopics(NEW)
  await screen.getByRole('dialog').getByLabelText(/^Name/).fill('Promotions')
  await screen.getByRole('dialog').getByRole('button', { name: 'Save' }).click()
  await leaveBeforeAnswer({ gate, router, queryClient })
  expect(router.state.location.pathname).toBe('/elsewhere')
})
