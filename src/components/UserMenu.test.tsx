import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import { getSiteAuthSessionDeleteUrl } from '../generated/site-orval/site-auth/site-auth.ts'
import { Route as profileRoute } from '../routes/account/index.tsx'
import { Route as securityRoute } from '../routes/account/security.tsx'
import { expectAccessible } from '../test/expectAccessible.ts'
import { requestTarget } from '../test/recording.ts'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { worker } from '../test/worker.ts'
import { UserMenu } from './UserMenu.tsx'

test('logout calls the site logout operation and navigates to login', async () => {
  const requests: string[] = []
  worker.use(
    http.delete(getSiteAuthSessionDeleteUrl(), ({ request }) => {
      requests.push(requestTarget(request))
      return new HttpResponse(null, { status: 204 })
    }),
  )
  const { screen, router } = await renderWithRouter(<UserMenu />)

  await screen.getByRole('button').click()
  await screen.getByText('Sign out').click()

  await expect.poll(() => requests).toEqual(['DELETE /ui/session'])
  await expect.poll(() => router.state.location.pathname).toBe('/sign-in')
})

test('a failed logout shows an error and stays put', async () => {
  worker.use(http.delete(getSiteAuthSessionDeleteUrl(), () => HttpResponse.error()))
  const { screen, router } = await renderWithRouter(<UserMenu />)
  await screen.getByRole('button').click()
  await screen.getByText('Sign out').click()

  await expect.element(screen.getByText('Sign out failed')).toBeInTheDocument()
  expect(router.state.location.pathname).toBe('/workspaces/101')
})

test('leads to the profile and the security of the account', async () => {
  const { screen } = await renderWithRouter(<UserMenu />)
  await screen.getByRole('button', { name: /^Account menu/ }).click()

  await expect
    .element(screen.getByRole('menuitem', { name: 'Profile' }))
    .toHaveAttribute('href', profileRoute.to)
  await expect
    .element(screen.getByRole('menuitem', { name: 'Security' }))
    .toHaveAttribute('href', securityRoute.to)
  await expectAccessible()
})

const scheme = () => document.documentElement.dataset['mantineColorScheme']

test('the color scheme switches to the other one and back', async () => {
  const { screen } = await renderWithRouter(<UserMenu />)
  const toggle = async () => {
    await screen.getByRole('button', { name: /^Account menu/ }).click()
    await screen.getByRole('menuitem', { name: 'Toggle color scheme' }).click()
  }
  await expect.poll(scheme).toBe('light')

  await toggle()
  await expect.poll(scheme).toBe('dark')

  await toggle()
  await expect.poll(scheme).toBe('light')
})
