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
