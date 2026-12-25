import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { page } from 'vitest/browser'

import { StaffJobState, StaffPermission } from '../generated/staff-orval/models.ts'
import type { StaffJob } from '../generated/staff-orval/models.ts'
import { getStaffMeGetUrl } from '../generated/staff-orval/staff-member/staff-member.ts'
import { getStaffInstanceGetLicenseMockHandler } from '../generated/staff-orval/staffmember-instance/staffmember-instance.msw.ts'
import {
  getStaffJobsListMockHandler,
  getStaffJobsGetMockHandler,
} from '../generated/staff-orval/staffmember-jobs/staffmember-jobs.msw.ts'
import {
  getStaffJobsGetUrl,
  getStaffJobsRetryUrl,
  getStaffJobsCancelUrl,
  getStaffJobsListUrl,
  getStaffJobsListInfiniteQueryKey,
} from '../generated/staff-orval/staffmember-jobs/staffmember-jobs.ts'
import { Route } from '../routes/console/_authed/jobs.tsx'
import { answerOf } from '../test/answers.ts'
import { expectAccessible } from '../test/expectAccessible.ts'
import { staffLicense, staffMe, testId } from '../test/payloads.ts'
import { staffProblem as problem } from '../test/problem.ts'
import { readAgain } from '../test/queryClients.ts'
import { requestTarget } from '../test/recording.ts'
import { renderApp, renderWithRouter } from '../test/renderWithRouter.tsx'
import { routeMount } from '../test/routeMount.ts'
import { signedInStaff } from '../test/staffSession.ts'
import { worker } from '../test/worker.ts'
import { ConsoleJobsPage } from './jobs.tsx'

const job: StaffJob = {
  id: testId(741),
  kind: 'release_check',
  queue: 'default',
  state: StaffJobState.discarded,
  attempt: 3,
  maxAttempts: 3,
  scheduledAt: '2026-12-09T00:00:00Z',
}

async function openJob(permissions: StaffPermission[]) {
  worker.use(
    signedInStaff(permissions),
    getStaffJobsListMockHandler({ items: [job], nextCursor: null }),
  )
  const { screen } = await renderWithRouter(<ConsoleJobsPage />, routeMount(Route))
  await screen.getByRole('button', { name: job.id }).click()
  return screen.getByRole('dialog', { name: `Job ${job.id}` })
}

test('a job reader can inspect a job without its action controls', async () => {
  worker.use(getStaffJobsGetMockHandler(job))
  const detail = await openJob([StaffPermission.jobsread])
  await expect.element(detail.getByText(job.kind)).toBeInTheDocument()
  await expectAccessible()
  await expect.element(detail.getByRole('button', { name: 'Retry job' })).not.toBeInTheDocument()
  await expect.element(detail.getByRole('button', { name: 'Delete job' })).not.toBeInTheDocument()
})

test('a Staff member with retry receives the new job state after retrying', async () => {
  let state = job.state
  worker.use(
    http.get<{ jobId: string }>(getStaffJobsGetUrl(':jobId'), () =>
      HttpResponse.json({ ...job, state }),
    ),
    http.post<{ jobId: string }>(getStaffJobsRetryUrl(':jobId'), () => {
      state = StaffJobState.available
      return new HttpResponse(null, { status: 204 })
    }),
  )
  const detail = await openJob([StaffPermission.jobsread, StaffPermission.jobsretry])
  await detail.getByRole('button', { name: 'Retry job' }).click()
  await expect.element(detail.getByText('Available')).toBeInTheDocument()
  await expect.element(detail.getByRole('button', { name: 'Cancel job' })).not.toBeInTheDocument()
})

test('a Staff member confirms a job cancellation before it is requested', async () => {
  const cancellations: string[] = []
  worker.use(
    getStaffJobsGetMockHandler({ ...job, state: StaffJobState.running }),
    http.post<{ jobId: string }>(getStaffJobsCancelUrl(':jobId'), ({ request }) => {
      cancellations.push(requestTarget(request))
      return new HttpResponse(null, { status: 204 })
    }),
  )
  const detail = await openJob([StaffPermission.jobsread, StaffPermission.jobscancel])
  await detail.getByRole('button', { name: 'Cancel job' }).click()
  const confirmation = page.getByRole('dialog', { name: 'Cancel job' })
  const confirm = confirmation.getByRole('button', { name: 'Cancel job' })
  await expect.element(confirm).toBeVisible()
  expect(cancellations).toEqual([])
  await confirm.click()
  await expect.poll(() => cancellations).toEqual([`POST /ui-staff/job-queue/jobs/${job.id}/cancel`])
})

test('the job list loads its second page with Load more and a click on a row opens its job', async () => {
  const nextJob = { ...job, id: testId(742), kind: 'telemetry_report' }
  worker.use(
    signedInStaff([StaffPermission.jobsread]),
    getStaffInstanceGetLicenseMockHandler(staffLicense()),
    http.get(getStaffJobsListUrl(), ({ request }) => {
      const cursor = new URL(request.url).searchParams.get('cursor')
      const pages = new Map([
        ['', { items: [job], nextCursor: 'next' }],
        ['next', { items: [nextJob], nextCursor: null }],
      ])
      return HttpResponse.json(answerOf(pages, cursor))
    }),
    http.get<{ jobId: string }>(getStaffJobsGetUrl(':jobId'), ({ params }) =>
      HttpResponse.json(
        answerOf(
          new Map([
            [job.id, job],
            [nextJob.id, nextJob],
          ]),
          params['jobId'],
        ),
      ),
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleJobsPage />, routeMount(Route))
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
const signedIn = () => HttpResponse.json(staffMe([StaffPermission.jobsread]))
const jobsPage = () => HttpResponse.json({ items: [job], nextCursor: null })

test('a Staff console whose session became invalid leads to the login on the next read', async () => {
  let session = signedIn
  let jobs = jobsPage
  worker.use(
    http.get(getStaffMeGetUrl(), () => session()),
    getStaffInstanceGetLicenseMockHandler(staffLicense()),
    http.get(getStaffJobsListUrl(), () => jobs()),
  )
  const { screen, router } = await renderApp('/console/jobs')
  await expect.element(screen.getByRole('button', { name: job.id })).toBeVisible()
  session = () => problem(401)
  jobs = () => new HttpResponse('Unauthorized', { status: 401 })
  await readAgain()
  await expect.element(screen.getByRole('heading', { name: 'Staff sign in' })).toBeVisible()
  await expect
    .poll(() => router.options.context.queryClient.getQueryData(getStaffJobsListInfiniteQueryKey()))
    .toBeUndefined()
})

test('the job list and the details name a job state in words', async () => {
  worker.use(getStaffJobsGetMockHandler(job))
  const detail = await openJob([StaffPermission.jobsread])
  await expect.element(detail.getByText('Discarded')).toBeVisible()
  await expect.element(page.getByRole('cell', { name: 'Discarded' })).toBeInTheDocument()
})
