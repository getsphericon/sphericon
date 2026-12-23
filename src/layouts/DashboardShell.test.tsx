import {
  createMemoryHistory,
  createRootRoute,
  createRoute,
  createRouter,
  Link,
  RouterProvider,
} from '@tanstack/react-router'
import { expect, test } from 'vitest'
import { page, userEvent } from 'vitest/browser'

import { PageHeader } from '../components/PageHeader.tsx'
import { Route as loginRoute } from '../routes/sign-in.tsx'
import { expectAccessible } from '../test/expectAccessible.ts'
import { renderWithProviders } from '../test/renderWithProviders.tsx'
import { DashboardShell } from './DashboardShell.tsx'

const MOBILE_WIDTH = 500
const MOBILE_HEIGHT = 800
const DESKTOP_WIDTH = 1280
const DESKTOP_HEIGHT = 800
const FIRST_PATH = '/'
const SECOND_PATH = loginRoute.to
const PERSON_SLOT = 'Person slot'
const BANNER_SLOT = 'Banner slot'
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
        sidebar={<Link to={SECOND_PATH}>{'Go second'}</Link>}
        person={<span>{PERSON_SLOT}</span>}
        banner={<span>{BANNER_SLOT}</span>}
      />
    ),
  })
  const firstRoute = createRoute({
    getParentRoute: () => shellRoute,
    path: FIRST_PATH,
    component: () => <p>{FIRST_PAGE}</p>,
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

test('on a narrow viewport navigating closes the opened sidebar', async () => {
  await page.viewport(MOBILE_WIDTH, MOBILE_HEIGHT)
  const screen = await mountShell()

  const burger = screen.getByRole('banner').getByRole('button', { name: 'Toggle navigation' })
  await burger.click()
  await expect.element(screen.getByText('Go second')).toBeInViewport()

  await screen.getByText('Go second').click()

  await expect.element(screen.getByText(SECOND_PAGE)).toBeInTheDocument()
  await expect.element(screen.getByText('Go second')).not.toBeInViewport()
})

test('on a narrow viewport the opened sidebar covers the page and closes from its own button', async () => {
  await page.viewport(MOBILE_WIDTH, MOBILE_HEIGHT)
  const screen = await mountShell()
  await screen.getByRole('banner').getByRole('button', { name: 'Toggle navigation' }).click()
  await expect.element(screen.getByText(PERSON_SLOT)).toBeInViewport()

  await screen.getByRole('button', { name: 'Close navigation' }).click()

  await expect.element(screen.getByText(PERSON_SLOT)).not.toBeInViewport()
})

test('on a wide viewport the button hides the sidebar and shows it again, as the next visit finds it', async () => {
  await page.viewport(DESKTOP_WIDTH, DESKTOP_HEIGHT)
  const screen = await mountShell()
  const burger = screen.getByRole('banner').getByRole('button', { name: 'Toggle navigation' })
  await expect.element(screen.getByText('Go second')).toBeInViewport()

  await burger.click()
  await expect.element(screen.getByText('Go second')).not.toBeInViewport()

  await screen.unmount()
  const again = await mountShell()
  await expect.element(again.getByText('Go second')).not.toBeInViewport()

  await again.getByRole('banner').getByRole('button', { name: 'Toggle navigation' }).click()
  await expect.element(again.getByText('Go second')).toBeInViewport()
})

test('on a wide viewport the edge of the sidebar resizes it from the keyboard', async () => {
  await page.viewport(DESKTOP_WIDTH, DESKTOP_HEIGHT)
  const screen = await mountShell()
  const edge = screen.getByRole('separator', { name: 'Resize navigation' })
  const width = () => screen.getByRole('navigation').element().getBoundingClientRect().width

  const before = width()
  edge.element().focus()
  await userEvent.keyboard('{ArrowRight}')

  await expect.poll(width).toBeGreaterThan(before)
  await expectAccessible()
})

test('a double click on the edge puts the default width back, for the next visit too', async () => {
  await page.viewport(DESKTOP_WIDTH, DESKTOP_HEIGHT)
  const screen = await mountShell()
  const edge = screen.getByRole('separator', { name: 'Resize navigation' })
  const width = () => screen.getByRole('navigation').element().getBoundingClientRect().width
  const before = width()
  edge.element().focus()
  await userEvent.keyboard('{End}')
  await expect.poll(width).toBeGreaterThan(before)

  await edge.dblClick()
  await expect.poll(width).toBe(before)

  await screen.unmount()
  const again = await mountShell()
  await expect
    .poll(() => again.getByRole('navigation').element().getBoundingClientRect().width)
    .toBe(before)
})

test('the header shows the path to the page, and its link leads there', async () => {
  await page.viewport(DESKTOP_WIDTH, DESKTOP_HEIGHT)
  const screen = await mountShell()
  const path = screen.getByRole('banner').getByRole('navigation', { name: 'Breadcrumbs' })
  await expect.element(path).not.toBeInTheDocument()

  await screen.getByText('Go second').click()
  await expect.element(screen.getByRole('heading', { name: SECOND_PAGE })).toBeVisible()
  await expect.element(path.getByText(SECOND_PAGE)).not.toBeInTheDocument()

  await path.getByRole('link', { name: FIRST_PAGE }).click()
  await expect.element(path).not.toBeInTheDocument()
  await expect.element(screen.getByText(FIRST_PAGE)).toBeVisible()
})
