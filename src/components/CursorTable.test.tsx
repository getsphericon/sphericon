import { EmptyState } from '@mantine/core'
import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import { staffInstanceListAuditEntriesInfiniteOptions } from '../generated/staff/@tanstack/react-query.gen.ts'
import { handleStaffInstanceListAuditEntries } from '../generated/staff/msw.gen.ts'
import { answerOf } from '../test/answers.ts'
import { expectAccessible } from '../test/expectAccessible.ts'
import { testId } from '../test/payloads.ts'
import { renderWithProviders } from '../test/renderWithProviders.tsx'
import { worker } from '../test/worker.ts'
import { CursorTable } from './CursorTable.tsx'

function entry(n: number) {
  return {
    id: testId(n),
    occurredAt: '2026-10-31T12:00:00Z',
    actor: { id: testId(7), email: `ops${n}@example.com` },
    action: 'instance.default_send_cap_change' as const,
    diff: {},
  }
}

function Table() {
  return (
    <CursorTable
      options={staffInstanceListAuditEntriesInfiniteOptions({ query: { limit: 1 } })}
      loadMoreLabel="More entries"
      loadErrorTitle="Could not load"
      rowClick="none"
      getRowId={(row) => row.id}
      emptyState={<EmptyState title="Nothing here" />}
      columns={[{ id: 'actor', header: 'Actor', cell: ({ row }) => row.original.actor?.email }]}
    />
  )
}

test('loads each next page beneath the rows shown until the last one', async () => {
  const pages = new Map<string | null, () => Response>([
    ['', () => HttpResponse.json({ items: [entry(1)], nextCursor: 'a' })],
    ['a', () => HttpResponse.json({ items: [entry(2)] })],
  ])
  worker.use(
    handleStaffInstanceListAuditEntries(({ request }) =>
      answerOf(pages, new URL(request.url).searchParams.get('cursor'))(),
    ),
  )
  const screen = await renderWithProviders(<Table />)

  await expect.element(screen.getByText('ops1@example.com')).toBeInTheDocument()
  await expectAccessible()
  await screen.getByRole('button', { name: 'More entries' }).click()
  await expect.element(screen.getByText('ops2@example.com')).toBeInTheDocument()
  await expect.element(screen.getByText('ops1@example.com')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'More entries' })).not.toBeInTheDocument()
})

test('says so when the list is empty', async () => {
  worker.use(handleStaffInstanceListAuditEntries({ body: { items: [], nextCursor: null } }))
  const screen = await renderWithProviders(<Table />)

  await expect.element(screen.getByText('Nothing here')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'More entries' })).not.toBeInTheDocument()
})
