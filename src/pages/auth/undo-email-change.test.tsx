import { http, HttpResponse } from 'msw'
import type { PathParams } from 'msw'
import { StrictMode } from 'react'
import { expect, test } from 'vitest'

import type { SiteUndoEmailChangeInput } from '../../generated/site-orval/models.ts'
import { getSiteAuthEmailChangeReversalsCreateUrl } from '../../generated/site-orval/site-auth/site-auth.ts'
import { Route as forgotPasswordRoute } from '../../routes/forgot-password.tsx'
import { Route as undoEmailChangeRoute } from '../../routes/undo-email-change.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { UndoEmailChangePage } from './undo-email-change.tsx'

const mount = routeMount(undoEmailChangeRoute)
const MOUNT = withSearch(mount, { token: 'tok-n' })

test('restores the email once and offers password reset', async () => {
  const bodies: unknown[] = []
  worker.use(
    http.post<PathParams, SiteUndoEmailChangeInput>(
      getSiteAuthEmailChangeReversalsCreateUrl(),
      recording(bodies, () => new HttpResponse(null)),
    ),
  )
  const { screen } = await renderWithRouter(
    <StrictMode>
      <UndoEmailChangePage />
    </StrictMode>,
    MOUNT,
  )

  await expect.element(screen.getByText('Email address restored')).toBeInTheDocument()
  await expectAccessible()
  expect(bodies).toEqual([{ token: 'tok-n' }])
  await expect
    .element(screen.getByRole('link', { name: 'Reset your password' }))
    .toHaveAttribute('href', forgotPasswordRoute.to)
})
