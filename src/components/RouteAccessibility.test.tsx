import { QueryClient } from '@tanstack/react-query'
import { createMemoryHistory, RouterProvider } from '@tanstack/react-router'
import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { page, userEvent } from 'vitest/browser'

import {
  handleSiteInstanceGetRelease,
  handleSitePublicInvitationsLookup,
  handleSiteWorkspacesList,
  handleSiteSecondFactorGetStatus,
} from '../generated/site/msw.gen.ts'
import { createAppRouter } from '../router.ts'
import { workspace } from '../test/payloads.ts'
import { renderWithProviders } from '../test/renderWithProviders.tsx'
import { requestGate } from '../test/requestGate.ts'
import { worker } from '../test/worker.ts'

async function openPage(path: string) {
  const router = createAppRouter(new QueryClient({ defaultOptions: { queries: { retry: false } } }))
  router.update({ ...router.options, history: createMemoryHistory({ initialEntries: [path] }) })
  await renderWithProviders(<RouterProvider router={router} />)
  return router
}

test.each([
  ['/forgot-password', 'Reset your password'],
  ['/no-such-page', 'Page not found'],
  ['/link-expired', 'This link is no longer available'],
  ['/console/login', 'Staff sign in'],
  ['/account', 'Profile'],
  ['/workspaces/AcmeWs01/brand-kit', 'Brand kit · Acme'],
])('%s sets the browser title', async (path, title) => {
  worker.use(
    handleSiteInstanceGetRelease({ body: {} }),
    handleSiteSecondFactorGetStatus({
      body: {
        enabled: false,
        pending: false,
        recoveryCodesRemaining: 0,
        passwordSet: true,
        identityProofFresh: false,
      },
    }),
    handleSiteWorkspacesList({ body: [workspace({ id: 'AcmeWs01', name: 'Acme' })] }),
  )
  await openPage(path)
  await expect.poll(() => document.title).toBe(`${title} · sphericon`)
})

test('the first Tab skips navigation and a page change focuses the new heading', async () => {
  await page.viewport(1280, 800)
  const router = await openPage('/forgot-password')
  const skip = page.getByRole('link', { name: 'Skip to main content' })
  await expect.element(page.getByRole('heading', { name: 'Reset your password' })).toBeVisible()
  await userEvent.tab()
  await expect.element(skip).toHaveFocus()
  await userEvent.keyboard('{Enter}')
  await expect.element(page.getByRole('main')).toHaveFocus()
  await userEvent.tab()
  await expect.element(page.getByRole('textbox', { name: 'Email' })).toHaveFocus()
  await router.navigate({ to: '/link-expired' })
  await expect.poll(() => document.title).toBe('This link is no longer available · sphericon')
  await expect
    .element(page.getByRole('heading', { name: 'This link is no longer available' }))
    .toHaveFocus()
})

test('the main landmark keeps focus while an invitation finishes loading', async () => {
  const gate = requestGate()
  worker.use(
    handleSiteWorkspacesList({ body: [] }),
    handleSitePublicInvitationsLookup(
      async () => {
        await gate.hold()
        return HttpResponse.json({ workspaceName: 'Acme', email: 'ada@example.com' })
      },
      { baseUrl: '/site' },
    ),
  )
  const router = await openPage('/console/login')
  await expect.element(page.getByRole('heading', { name: 'Staff sign in' })).toBeVisible()
  const navigation = router.navigate({ to: '/invitations/$token', params: { token: 'inv-1' } })
  await gate.received
  try {
    await expect.element(page.getByRole('main')).toHaveFocus()
  } finally {
    gate.release()
  }
  await navigation
  await expect.element(page.getByRole('button', { name: 'Join workspace' })).toBeVisible()
  await expect
    .poll(() => document.activeElement?.closest('main'))
    .toBe(page.getByRole('main').element())
})
