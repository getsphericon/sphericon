import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import { getSiteSchemaApplyMigrationsUrl } from '../generated/site-orval/site-schema/site-schema.ts'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { requestError } from '../test/siteRefusal.ts'
import { worker } from '../test/worker.ts'
import { AppErrorPage } from './AppErrorPage.tsx'

test('shows what the server says is wrong', async () => {
  const error = requestError(503, {
    fields: {},
    form: 'The database is 2 migration(s) behind this build. Run `mise run db:migrate`.',
  })
  const { screen } = await renderWithRouter(<AppErrorPage error={error} />)

  await expect
    .element(screen.getByRole('heading', { name: 'Something went wrong' }))
    .toBeInTheDocument()
  await expect.element(screen.getByText('503')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Copy mise run db:migrate' }))
    .toBeInTheDocument()
})

test('falls back to a plain sentence for an error with no problem body', async () => {
  const { screen } = await renderWithRouter(<AppErrorPage error={new Error('boom')} />)

  await expect.element(screen.getByText('The page could not be loaded')).toBeInTheDocument()
})

test('shows a Staff diagnostic in a development instance', async () => {
  const error = Object.assign(new Error(), {
    status: 500,
    info: {
      status: 500,
      title: 'Internal Server Error',
      code: 'internal_error',
      debug: {
        error: 'nil pointer dereference',
        stack: 'goroutine 7 [running]:\nmain.handler()',
        requestId: '01ABC',
        method: 'GET',
        path: '/ui-staff/jobs',
      },
    },
  })
  const { screen } = await renderWithRouter(<AppErrorPage error={error} />)

  await expect.element(screen.getByText('nil pointer dereference')).toBeInTheDocument()
  await expect.element(screen.getByText(/goroutine 7/)).toBeInTheDocument()
  await expect.element(screen.getByText(/GET \/ui-staff\/jobs/)).toBeInTheDocument()
})

const migrationsPending = {
  fields: {},
  code: 'migrations_pending',
  form: 'The database is 2 migration(s) behind this build. Run `mise run db:migrate`.',
}

test('a server whose migrations are pending offers to run them and says why they did not', async () => {
  const requests: string[] = []
  worker.use(
    http.post(getSiteSchemaApplyMigrationsUrl(), ({ request }) => {
      requests.push(request.method)
      return HttpResponse.json(
        {
          fields: {},
          form: 'migration 42 failed',
        },
        { status: 500 },
      )
    }),
  )
  const { screen } = await renderWithRouter(
    <AppErrorPage error={requestError(503, migrationsPending)} />,
  )

  await screen.getByRole('button', { name: 'Run pending migrations' }).click()

  await expect.poll(() => requests).toEqual(['POST'])
  await expect.element(screen.getByText('migration 42 failed')).toBeInTheDocument()
})

test('offers no migrations for any other error', async () => {
  const { screen } = await renderWithRouter(
    <AppErrorPage error={requestError(503, { ...migrationsPending, code: 'unavailable' })} />,
  )

  await expect.element(screen.getByRole('button', { name: 'Reload' })).toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Run pending migrations' }))
    .not.toBeInTheDocument()
})
