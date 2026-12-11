import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { page } from 'vitest/browser'

import { staffJobsListInfiniteOptions } from '../generated/staff/@tanstack/react-query.gen.ts'
import {
  handleStaffJobsCancel,
  handleStaffJobsGet,
  handleStaffJobsList,
  handleStaffJobsRetry,
  handleStaffInstanceGetState,
  handleStaffMeGet,
} from '../generated/staff/msw.gen.ts'
import type { StaffJob } from '../generated/staff/types.gen.ts'
import { StaffJobState, StaffPermission } from '../generated/staff/types.gen.ts'
import { Route } from '../routes/console/_authed/jobs.tsx'
import { answerOf } from '../test/answers.ts'
import { expectAccessible } from '../test/expectAccessible.ts'
import { staffInstanceState, testId } from '../test/payloads.ts'
import { problem } from '../test/problem.ts'
import { readAgain } from '../test/queryClients.ts'
import { requestTarget } from '../test/recording.ts'
import { renderApp, renderWithRouter } from '../test/renderWithRouter.tsx'
import { routeMount } from '../test/routeMount.ts'
import { worker } from '../test/worker.ts'
import { ConsoleJobsPage } from './jobs.tsx'

const job: StaffJob = {
  id: testId(741),
  kind: 'release_check',
  queue: 'default',
  state: StaffJobState.DISCARDED,
  attempt: 3,
  maxAttempts: 3,
  scheduledAt: '2026-12-09T00:00:00Z',
}

async function openJob(permissions: StaffPermission[]) {
  worker.use(
    handleStaffMeGet({ body: { id: testId(1), email: 'staff@example.test', permissions } }),
    handleStaffJobsList({ body: { items: [job], nextCursor: null } }),
  )
  const { screen } = await renderWithRouter(<ConsoleJobsPage />, routeMount(Route))
  await screen.getByRole('button', { name: job.id }).click()
  return screen.getByRole('dialog', { name: `Job ${job.id}` })
}

test('a job reader can inspect a job without its action controls', async () => {
  worker.use(handleStaffJobsGet({ body: job }))
  const detail = await openJob([StaffPermission.JOBS_READ])
  await expect.element(detail.getByText(job.kind)).toBeInTheDocument()
  await expectAccessible()
  await expect.element(detail.getByRole('button', { name: 'Retry job' })).not.toBeInTheDocument()
  await expect.element(detail.getByRole('button', { name: 'Delete job' })).not.toBeInTheDocument()
})

test('a Staff member with retry receives the new job state after retrying', async () => {
  let state = job.state
  worker.use(
    handleStaffJobsGet(() => HttpResponse.json({ ...job, state })),
    handleStaffJobsRetry(() => {
      state = StaffJobState.AVAILABLE
      return new HttpResponse(null, { status: 204 })
    }),
  )
  const detail = await openJob([StaffPermission.JOBS_READ, StaffPermission.JOBS_RETRY])
  await detail.getByRole('button', { name: 'Retry job' }).click()
  await expect.element(detail.getByText('available')).toBeInTheDocument()
  await expect.element(detail.getByRole('button', { name: 'Cancel job' })).not.toBeInTheDocument()
})

test('a Staff member confirms a job cancellation before it is requested', async () => {
  const cancellations: string[] = []
  worker.use(
    handleStaffJobsGet({ body: { ...job, state: StaffJobState.RUNNING } }),
    handleStaffJobsCancel(({ request }) => {
      cancellations.push(requestTarget(request))
      return new HttpResponse(null, { status: 204 })
    }),
  )
  const detail = await openJob([StaffPermission.JOBS_READ, StaffPermission.JOBS_CANCEL])
  await detail.getByRole('button', { name: 'Cancel job' }).click()
  const confirmation = page.getByRole('dialog', { name: `Cancel job ${job.id}?` })
  const confirm = confirmation.getByRole('button', { name: 'Cancel job' })
  await expect.element(confirm).toBeVisible()
  expect(cancellations).toEqual([])
  await confirm.click()
  await expect.poll(() => cancellations).toEqual([`POST /staff/job-queue/jobs/${job.id}/cancel`])
})

test('the job list loads its second page with Load more and a click on a row opens its job', async () => {
  const nextJob = { ...job, id: testId(742), kind: 'telemetry_report' }
  worker.use(
    handleStaffMeGet({
      body: {
        id: testId(1),
        email: 'staff@example.test',
        permissions: [StaffPermission.JOBS_READ],
      },
    }),
    handleStaffInstanceGetState({ body: staffInstanceState() }),
    handleStaffJobsList(({ request }) => {
      const cursor = new URL(request.url).searchParams.get('cursor')
      const pages = new Map([
        ['', { items: [job], nextCursor: 'next' }],
        ['next', { items: [nextJob], nextCursor: null }],
      ])
      return HttpResponse.json(answerOf(pages, cursor))
    }),
    handleStaffJobsGet(({ params }) =>
      HttpResponse.json(
        answerOf(
          new Map([
            [job.id, job],
            [nextJob.id, nextJob],
          ]),
          params['id'],
        ),
      ),
    ),
  )
  const { screen } = await renderApp('/console/jobs')
  await expect.element(screen.getByRole('button', { name: job.id })).toBeVisible()
  await screen.getByRole('button', { name: 'Load more' }).click()
  await expect.element(screen.getByRole('button', { name: nextJob.id })).toBeVisible()
  await expect.element(screen.getByRole('button', { name: job.id })).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Load more' })).not.toBeInTheDocument()

  await screen.getByRole('cell', { name: 'telemetry_report' }).click()
  const detail = screen.getByRole('dialog', { name: `Job ${nextJob.id}` })
  await expect.element(detail.getByText('telemetry_report')).toBeVisible()
})

// Each answer is built per request: a Response body is read once.
const signedIn = () =>
  HttpResponse.json({
    id: testId(1),
    email: 'staff@example.test',
    permissions: [StaffPermission.JOBS_READ],
  })
const jobsPage = () => HttpResponse.json({ items: [job], nextCursor: null })

test('a Staff console whose session became invalid leads to the login on the next read', async () => {
  let session = signedIn
  let jobs = jobsPage
  worker.use(
    handleStaffMeGet(() => session()),
    handleStaffInstanceGetState({ body: staffInstanceState() }),
    handleStaffJobsList(() => jobs()),
  )
  const { screen, router } = await renderApp('/console/jobs')
  await expect.element(screen.getByRole('button', { name: job.id })).toBeVisible()
  session = () => problem(401)
  jobs = () => problem(401)
  await readAgain()
  await expect.element(screen.getByRole('heading', { name: 'Staff sign in' })).toBeVisible()
  await expect
    .poll(() =>
      router.options.context.queryClient.getQueryData(staffJobsListInfiniteOptions().queryKey),
    )
    .toBeUndefined()
})
