import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  handleSiteTopicsArchive,
  handleSiteTopicsCreate,
  handleSiteTopicsList,
  handleSiteTopicsUnarchive,
  handleSiteTopicsUpdate,
} from '../../generated/site/msw.gen.ts'
import { Route as topicsRoute } from '../../routes/workspaces/$workspaceId/topics/index.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { page, testId, TIMESTAMPS } from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { TopicsListPage } from './list.tsx'

const LIST_ROUTE = routeMount(topicsRoute, { workspaceId: '101' })
const ARCHIVED_ROUTE = withSearch(LIST_ROUTE, { archived: 'true' })

const PROMOTIONS = {
  id: testId(1),
  name: 'Promotions',
  archivedAt: null,
  automations: [],
  broadcasts: [],
  revision: 1,
  ...TIMESTAMPS,
}
const UPDATES = {
  id: testId(2),
  name: 'Product updates',
  archivedAt: null,
  automations: [],
  broadcasts: [],
  revision: 1,
  ...TIMESTAMPS,
}

test('lists the workspace topics', async () => {
  worker.use(handleSiteTopicsList({ body: page([PROMOTIONS, UPDATES]) }))

  const { screen } = await renderWithRouter(<TopicsListPage />, LIST_ROUTE)

  await expect.element(screen.getByRole('heading', { level: 1, name: 'Topics' })).toBeVisible()
  await expectAccessible()
  await expect.element(screen.getByText('Promotions')).toBeInTheDocument()
  await expect.element(screen.getByText('Product updates')).toBeInTheDocument()
})

test('the empty state says what a topic is for and that none is needed to send', async () => {
  worker.use(handleSiteTopicsList({ body: page([]) }))

  const { screen } = await renderWithRouter(<TopicsListPage />, LIST_ROUTE)

  await expect.element(screen.getByText('No topics yet')).toBeInTheDocument()
  await expect.element(screen.getByText(/one opt-out stops them all/)).toBeInTheDocument()
  await expect.element(screen.getByText(/You do not need a topic to send/)).toBeInTheDocument()
})

test('creates a topic from its name', async () => {
  const bodies: unknown[] = []
  worker.use(
    handleSiteTopicsList({ body: page([]) }),
    handleSiteTopicsCreate(recording(bodies, PROMOTIONS, 201)),
  )
  const { screen } = await renderWithRouter(<TopicsListPage />, LIST_ROUTE)

  await screen.getByRole('button', { name: 'Add topic' }).first().click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Name/).fill('Promotions')
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => bodies).toEqual([{ name: 'Promotions' }])
  await expect.element(screen.getByText('Topic created')).toBeInTheDocument()
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
})

// A name another topic that is not archived has is refused: the modal stays open, the refusal under
// the name.
test('a name that is taken is refused under the name field', async () => {
  worker.use(
    handleSiteTopicsList({ body: page([PROMOTIONS]) }),
    handleSiteTopicsCreate(() =>
      HttpResponse.json(
        { fields: { name: 'a topic named "Promotions" already exists: choose another name' } },
        { status: 409 },
      ),
    ),
  )
  const { screen } = await renderWithRouter(<TopicsListPage />, LIST_ROUTE)

  await screen.getByRole('button', { name: 'Add topic' }).first().click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Name/).fill('Promotions')
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect
    .element(dialog.getByText('a topic named "Promotions" already exists: choose another name'))
    .toBeInTheDocument()
})

test('a refusal shows the general and unmatched messages alongside the field error', async () => {
  const taken = 'Choose another topic name.'
  worker.use(
    handleSiteTopicsList({ body: page([PROMOTIONS]) }),
    handleSiteTopicsCreate(() =>
      HttpResponse.json(
        {
          form: 'The topic could not be saved.',
          fields: { name: taken, revision: 'The topic was changed by another user.' },
        },
        { status: 409 },
      ),
    ),
  )
  const { screen } = await renderWithRouter(<TopicsListPage />, LIST_ROUTE)

  await screen.getByRole('button', { name: 'Add topic' }).first().click()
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
  await expect.element(name).not.toHaveAttribute('aria-invalid')
})

test('a pending topic save ignores a second submit', async () => {
  const gate = requestGate()
  const bodies: unknown[] = []
  worker.use(
    handleSiteTopicsList({ body: page([]) }),
    handleSiteTopicsCreate(async ({ request }) => {
      bodies.push(await request.json())
      await gate.hold()
      return HttpResponse.json(PROMOTIONS, { status: 201 })
    }),
  )
  const { screen } = await renderWithRouter(<TopicsListPage />, LIST_ROUTE)

  await screen.getByRole('button', { name: 'Add topic' }).first().click()
  const dialog = screen.getByRole('dialog')
  const name = dialog.getByLabelText(/^Name/)
  const save = dialog.getByRole('button', { name: 'Save' })
  await name.fill('Promotions')
  await save.click()
  await gate.received
  try {
    await expect.element(save).toBeDisabled()
    // A form can receive a submit even when its controls are disabled.
    name.element().closest('form')?.requestSubmit()
  } finally {
    gate.release()
  }

  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
  expect(bodies).toEqual([{ name: 'Promotions' }])
})

test('renames a topic', async () => {
  const bodies: unknown[] = []
  worker.use(
    handleSiteTopicsList({ body: page([PROMOTIONS]) }),
    handleSiteTopicsUpdate(recording(bodies, { ...PROMOTIONS, name: 'Offers', revision: 2 })),
  )
  const { screen } = await renderWithRouter(<TopicsListPage />, LIST_ROUTE)

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Rename' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Name/).fill('Offers')
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => bodies).toEqual([{ name: 'Offers' }])
  await expect.element(screen.getByText('Topic updated')).toBeInTheDocument()
})

test('archiving a topic calls archive and refreshes the list', async () => {
  const archived: string[] = []
  let listed = [PROMOTIONS, UPDATES]
  worker.use(
    handleSiteTopicsList(() => HttpResponse.json(page(listed, 2))),
    handleSiteTopicsArchive(({ params }) => {
      archived.push(params.topicId)
      listed = [UPDATES]
      return HttpResponse.json({ ...PROMOTIONS, archivedAt: '2026-01-01T00:00:00Z' })
    }),
  )
  const { screen } = await renderWithRouter(<TopicsListPage />, LIST_ROUTE)
  await expect.element(screen.getByText('Promotions')).toBeInTheDocument()

  await screen
    .getByRole('row', { name: /Promotions/ })
    .getByRole('button', { name: 'More actions' })
    .click()
  await screen.getByRole('menuitem', { name: 'Archive' }).click()

  await expect.poll(() => archived).toEqual([testId(1)])
  await expect.element(screen.getByText('Topic archived')).toBeInTheDocument()
  await expect.element(screen.getByText('Promotions')).not.toBeInTheDocument()
})

// An archived topic is read-only until it is restored: its menu offers no rename.
test('the archived filter lists archived topics and restores one', async () => {
  const flags: (string | null)[] = []
  const restored: string[] = []
  worker.use(
    handleSiteTopicsList(({ request }) => {
      flags.push(new URL(request.url).searchParams.get('archived'))
      return HttpResponse.json(page([{ ...PROMOTIONS, archivedAt: '2026-01-01T00:00:00Z' }]))
    }),
    handleSiteTopicsUnarchive(({ params }) => {
      restored.push(params.topicId)
      return HttpResponse.json(PROMOTIONS)
    }),
  )
  const { screen } = await renderWithRouter(<TopicsListPage />, ARCHIVED_ROUTE)
  await expect.poll(() => flags).toEqual(['true'])

  await screen.getByRole('button', { name: 'More actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Rename' })).not.toBeInTheDocument()
  await screen.getByRole('menuitem', { name: 'Restore' }).click()

  await expect.poll(() => restored).toEqual([testId(1)])
  await expect.element(screen.getByText('Topic restored')).toBeInTheDocument()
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
      handleSiteTopicsList(() => HttpResponse.json(page(listed))),
      handleSiteTopicsUnarchive(() => {
        listed = [archived, { ...UPDATES, archivedAt: archived.archivedAt }]
        return HttpResponse.json(body, { status: 409 })
      }),
    )
    const { screen } = await renderWithRouter(<TopicsListPage />, ARCHIVED_ROUTE)

    await screen.getByRole('button', { name: 'More actions' }).click()
    await screen.getByRole('menuitem', { name: 'Restore' }).click()

    await expect.element(screen.getByText('Failed to restore topic', { exact: true })).toBeVisible()
    await expect.element(screen.getByText(restoreRefusal, { exact: true })).toBeVisible()
    await expect
      .element(screen.getByText('Topic restored', { exact: true }))
      .not.toBeInTheDocument()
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
    handleSiteTopicsList({ body: page([{ ...PROMOTIONS, archivedAt: '2026-01-01T00:00:00Z' }]) }),
    handleSiteTopicsUnarchive(response),
  )
  const { screen } = await renderWithRouter(<TopicsListPage />, ARCHIVED_ROUTE)

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Restore' }).click()

  await expect.element(screen.getByText('Failed to restore topic', { exact: true })).toBeVisible()
  await expect.element(screen.getByText('Something went wrong. Please try again.')).toBeVisible()
  await expect.element(screen.getByText('Topic restored', { exact: true })).not.toBeInTheDocument()
  await expect.element(screen.getByText('Promotions')).toBeVisible()
})
