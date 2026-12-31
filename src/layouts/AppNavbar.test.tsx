import { expect, test } from 'vitest'

import { Route as newPeopleRoute } from '../routes/workspaces/$workspaceId/analytics/new-people.tsx'
import { expectAccessible } from '../test/expectAccessible.ts'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../test/routeMount.ts'
import { AppNavbar } from './AppNavbar.tsx'

const render = async (mount: ReturnType<typeof routeMount>) =>
  renderWithRouter(<AppNavbar workspaceId="1" />, mount)

test('a report keeps the chosen window in the links of the section', async () => {
  const { screen } = await render(
    withSearch(routeMount(newPeopleRoute, { workspaceId: '1' }), { range: '90d' }),
  )

  await expect
    .element(screen.getByRole('link', { name: 'Channels', exact: true }))
    .toHaveAttribute('href', '/workspaces/1/analytics/email?range=90d')
  await expectAccessible()
})
