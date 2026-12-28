import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { page, userEvent } from 'vitest/browser'

import { getSiteInstanceGetReleaseMockHandler } from '../generated/site-orval/site-instance/site-instance.msw.ts'
import { getSitePublicInvitationsLookupUrl } from '../generated/site-orval/site-invitations/site-invitations.ts'
import { getSiteSecondFactorGetStatusMockHandler } from '../generated/site-orval/site-second-factor/site-second-factor.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { workspace } from '../test/payloads.ts'
import { renderApp } from '../test/renderWithRouter.tsx'
import { requestGate } from '../test/requestGate.ts'
import { worker } from '../test/worker.ts'

test.each([
  ['/forgot-password', 'Reset your password'],
  ['/no-such-page', 'Page not found'],
  ['/preferences', 'Message preferences'],
  ['/console/sign-in', 'Staff sign in'],
  ['/account', 'Profile'],
  ['/workspaces/1/brand-kit', 'Brand kit · Acme'],
])('%s sets the browser title', async (path, title) => {
  worker.use(
    getSiteInstanceGetReleaseMockHandler({}),
    getSiteSecondFactorGetStatusMockHandler({
      enabled: false,
      pending: false,
      recoveryCodesRemaining: 0,
      passwordSet: true,
      identityProofFresh: false,
    }),
    getSiteWorkspacesListMockHandler([workspace({ id: '1', name: 'Acme' })]),
  )
  await renderApp(path)
  await expect.poll(() => document.title).toBe(`${title} · sphericon`)
})

test('the first Tab skips navigation and a page change focuses the new heading', async () => {
  await page.viewport(1280, 800)
  const { router } = await renderApp('/forgot-password')
  const skip = page.getByRole('link', { name: 'Skip to main content' })
  await expect.element(page.getByRole('heading', { name: 'Reset your password' })).toBeVisible()
  await userEvent.tab()
  await expect.element(skip).toHaveFocus()
  await userEvent.keyboard('{Enter}')
  await expect.element(page.getByRole('main')).toHaveFocus()
  await userEvent.tab()
  await expect.element(page.getByRole('textbox', { name: 'Email' })).toHaveFocus()
  await router.navigate({ to: '/preferences' })
  await expect.poll(() => document.title).toBe('Message preferences · sphericon')
  await expect.element(page.getByRole('heading', { name: 'Invalid preference link' })).toHaveFocus()
})

test('the main landmark keeps focus while an invitation finishes loading', async () => {
  const gate = requestGate()
  worker.use(
    getSiteWorkspacesListMockHandler([]),
    http.get<{ token: string }>(getSitePublicInvitationsLookupUrl(':token'), async () => {
      await gate.hold()
      return HttpResponse.json({
        workspaces: [{ name: 'Acme', role: 'member' }],
        email: 'ada@example.com',
        billingOrganizationName: null,
      })
    }),
  )
  const { router } = await renderApp('/console/sign-in')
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
