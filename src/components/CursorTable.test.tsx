import { EmptyState } from '@mantine/core'
import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import { StaffJobState } from '../generated/staff-orval/models.ts'
import { getStaffJobsListMockHandler } from '../generated/staff-orval/staffmember-jobs/staffmember-jobs.msw.ts'
import {
  getStaffJobsListUrl,
  getStaffJobsListSuspenseInfiniteQueryOptions,
} from '../generated/staff-orval/staffmember-jobs/staffmember-jobs.ts'
import { answerOf } from '../test/answers.ts'
import { expectAccessible } from '../test/expectAccessible.ts'
import { testId } from '../test/payloads.ts'
import { renderWithProviders } from '../test/renderWithProviders.tsx'
import { worker } from '../test/worker.ts'
import { CursorTable } from './CursorTable.tsx'

function entry(n: number) {
  return {
    id: testId(n),
    kind: `kind_${n}`,
    queue: 'default',
    state: StaffJobState.discarded,
    attempt: 1,
    maxAttempts: 3,
    scheduledAt: '2026-10-31T12:00:00Z',
  }
}

function Table() {
  return (
    <CursorTable
      options={getStaffJobsListSuspenseInfiniteQueryOptions({ limit: 1 })}
      loadMoreLabel="More entries"
      loadErrorTitle="Could not load"
      rowClick="none"
      getRowId={(row) => row.id}
      emptyState={<EmptyState title="Nothing here" />}
      columns={[{ id: 'kind', header: 'Kind', cell: ({ row }) => row.original.kind }]}
    />
  )
}

test('loads each next page beneath the rows shown until the last one', async () => {
  const pages = new Map<string | null, () => Response>([
    ['', () => HttpResponse.json({ items: [entry(1)], nextCursor: 'a' })],
    ['a', () => HttpResponse.json({ items: [entry(2)], nextCursor: null })],
  ])
  worker.use(
    http.get(getStaffJobsListUrl(), ({ request }) =>
      answerOf(pages, new URL(request.url).searchParams.get('cursor'))(),
    ),
  )
  const screen = await renderWithProviders(<Table />)

  await expect.element(screen.getByText('kind_1')).toBeInTheDocument()
  await expectAccessible()
  await screen.getByRole('button', { name: 'More entries' }).click()
  await expect.element(screen.getByText('kind_2')).toBeInTheDocument()
  await expect.element(screen.getByText('kind_1')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'More entries' })).not.toBeInTheDocument()
})

test('says so when the list is empty', async () => {
  worker.use(getStaffJobsListMockHandler({ items: [], nextCursor: null }))
  const screen = await renderWithProviders(<Table />)

  await expect.element(screen.getByText('Nothing here')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'More entries' })).not.toBeInTheDocument()
})
