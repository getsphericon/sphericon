import {
  createMemoryHistory,
  createRootRoute,
  createRoute,
  createRouter,
  Link,
  RouterProvider,
} from '@tanstack/react-router'
import { expect, test } from 'vitest'
import { page } from 'vitest/browser'

import { PageHeader } from '../components/PageHeader.tsx'
import { Route as loginRoute } from '../routes/sign-in.tsx'
import { expectAccessible } from '../test/expectAccessible.ts'
import { renderWithProviders } from '../test/renderWithProviders.tsx'
import { DashboardShell } from './DashboardShell.tsx'

const MOBILE_WIDTH = 500
const MOBILE_HEIGHT = 800
const FIRST_PATH = '/'
const SECOND_PATH = loginRoute.to
const PERSON_SLOT = 'Person slot'
const BANNER_SLOT = 'Banner slot'
const HOME = 'Home'
const FIRST_PAGE = 'First page'
const SECOND_PAGE = 'Second page'

// A real in-memory router (renderWithRouter stubs navigation) so the shell sees a genuine
// route change: the sidebar links to a second page, and the drawer must close when it opens.
async function mountShell() {
  const rootRoute = createRootRoute()
  const shellRoute = createRoute({
    getParentRoute: () => rootRoute,
    id: 'shell',
    component: () => (
      <DashboardShell
        home={<Link to={FIRST_PATH}>{HOME}</Link>}
        sidebar={<Link to={SECOND_PATH}>{'Go second'}</Link>}
        person={<span>{PERSON_SLOT}</span>}
        banner={<span>{BANNER_SLOT}</span>}
      />
    ),
  })
  const firstRoute = createRoute({
    getParentRoute: () => shellRoute,
    path: FIRST_PATH,
    component: () => <PageHeader title={FIRST_PAGE} />,
  })
  const secondRoute = createRoute({
    getParentRoute: () => shellRoute,
    path: SECOND_PATH,
    component: () => (
      <PageHeader title={SECOND_PAGE} trail={<Link to={FIRST_PATH}>{FIRST_PAGE}</Link>} />
    ),
  })
  const router = createRouter({
    routeTree: rootRoute.addChildren([shellRoute.addChildren([firstRoute, secondRoute])]),
    history: createMemoryHistory({ initialEntries: [FIRST_PATH] }),
  })
  return renderWithProviders(<RouterProvider router={router} />)
}

type Screen = Awaited<ReturnType<typeof mountShell>>

const toggleOf = (screen: Screen) =>
  screen.getByRole('banner').getByRole('button', { name: 'Toggle navigation' })

test('on a narrow viewport navigating closes the opened sidebar', async () => {
  await page.viewport(MOBILE_WIDTH, MOBILE_HEIGHT)
  const screen = await mountShell()

  const burger = toggleOf(screen)
  await burger.click()
  await expect.element(screen.getByText('Go second')).toBeInViewport()

  await screen.getByText('Go second').click()

  await expect.element(screen.getByRole('heading', { name: SECOND_PAGE })).toBeInTheDocument()
  await expect.element(screen.getByText('Go second')).not.toBeInViewport()
  await expectAccessible()
})
