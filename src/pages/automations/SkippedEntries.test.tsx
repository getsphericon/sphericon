import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import { getSiteSkippedEntriesListUrl } from '../../generated/site-orval/site-automations/site-automations.ts'
import { Route as skippedEntriesRoute } from '../../routes/workspaces/$workspaceId/automations_/$automationId/skipped-entries.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { page, testId } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { SkippedEntriesPage } from './SkippedEntries.tsx'

const ROUTE = routeMount(skippedEntriesRoute, { workspaceId: '101', automationId: testId(1) })

// Two skipped entries of two contacts; the API filters them by the contactId it is asked for.
const ENTRIES = [
  {
    id: testId(1),
    automationId: testId(1),
    contactId: testId(7),
    reason: 'once' as const,
    eventSourceId: 'evt-7',
    occurredAt: '2026-03-16T10:00:00Z',
    createdAt: '2026-03-16T10:00:01Z',
  },
  {
    id: testId(2),
    automationId: testId(1),
    contactId: testId(8),
    reason: 'active_enrollment' as const,
    eventSourceId: 'evt-8',
    occurredAt: '2026-03-15T10:00:00Z',
    createdAt: '2026-03-15T10:00:01Z',
  },
]

function serveEntries() {
  worker.use(
    http.get<{ workspaceId: string; automationId: string }>(
      getSiteSkippedEntriesListUrl(':workspaceId', ':automationId'),
      ({ request }) => {
        const contactId = new URL(request.url).searchParams.get('contactId')
        const items = ENTRIES.filter((e) => contactId === null || e.contactId === contactId)
        return HttpResponse.json(page(items))
      },
    ),
  )
}

test('lists the skipped entries with their reasons, each contact a link to the contact', async () => {
  serveEntries()

  const { screen } = await renderWithRouter(<SkippedEntriesPage />, ROUTE)

  await expect.element(screen.getByText('Enrolled before')).toBeInTheDocument()
  await expectAccessible()
  await expect.element(screen.getByText('An enrollment was active')).toBeInTheDocument()
  await expect.element(screen.getByText('2 rows')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: testId(7) }))
    .toHaveAttribute('href', `/workspaces/101/contacts/${testId(7)}`)
})

test('the contact in the URL search filters the list', async () => {
  serveEntries()

  const { screen } = await renderWithRouter(
    <SkippedEntriesPage />,
    withSearch(ROUTE, { search: testId(8) }),
  )

  await expect.element(screen.getByText('An enrollment was active')).toBeInTheDocument()
  await expect.element(screen.getByText('Enrolled before')).not.toBeInTheDocument()
  await expect.element(screen.getByRole('textbox', { name: 'Contact ID' })).toHaveValue(testId(8))
})

test('typing a contact id puts it in the URL search, from the first page', async () => {
  serveEntries()

  const { screen, router } = await renderWithRouter(
    <SkippedEntriesPage />,
    withSearch(ROUTE, { page: '2' }),
  )
  await expect.element(screen.getByText('Enrolled before')).toBeInTheDocument()
  await screen.getByRole('textbox', { name: 'Contact ID' }).fill(` ${testId(8)} `)

  await expect.poll(() => router.state.location.search).toEqual({ search: testId(8) })
})

test('Clear filter empties the field and drops the contact from the URL search', async () => {
  serveEntries()

  const { screen, router } = await renderWithRouter(
    <SkippedEntriesPage />,
    withSearch(ROUTE, { search: testId(9), page: '2' }),
  )
  await screen.getByRole('button', { name: 'Clear filter', exact: true }).click()

  await expect.element(screen.getByRole('textbox', { name: 'Contact ID' })).toHaveValue('')
  await expect.poll(() => router.state.location.search).toEqual({})
})
