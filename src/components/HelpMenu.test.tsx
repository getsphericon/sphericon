import { http } from 'msw'
import { expect, test } from 'vitest'

import { getSiteInstanceGetReleaseMockHandler } from '../generated/site-orval/site-instance/site-instance.msw.ts'
import { getSiteInstanceGetReleaseUrl } from '../generated/site-orval/site-instance/site-instance.ts'
import { expectAccessible } from '../test/expectAccessible.ts'
import { idle } from '../test/queryClients.ts'
import { renderWithProviders } from '../test/renderWithProviders.tsx'
import { siteRefusal } from '../test/siteRefusal.ts'
import { worker } from '../test/worker.ts'
import { HelpMenu, RunningVersion } from './HelpMenu.tsx'

const mount = async () =>
  renderWithProviders(
    <HelpMenu>
      <RunningVersion />
    </HelpMenu>,
  )

test('leads an owner to the documentation, the community and the notes of the release that runs', async () => {
  const notes = 'https://github.com/getsphericon/sphericon/releases/tag/v0.4.0'
  worker.use(
    getSiteInstanceGetReleaseMockHandler({
      runningVersion: '0.4.0',
      runningReleaseNotesUrl: notes,
    }),
  )
  const screen = await mount()
  await screen.getByRole('button', { name: 'Help' }).click()

  await expect
    .element(screen.getByRole('menuitem', { name: /^Documentation/ }))
    .toHaveAttribute('href', 'https://getsphericon.com/docs')
  await expect
    .element(screen.getByRole('menuitem', { name: /^Community/ }))
    .toHaveAttribute('href', 'https://github.com/getsphericon/sphericon/discussions')
  await expect
    .element(screen.getByRole('menuitem', { name: /^Version 0\.4\.0/ }))
    .toHaveAttribute('href', notes)
  await expectAccessible()
})

test('a build that is not a release shows its version with nowhere to go', async () => {
  worker.use(getSiteInstanceGetReleaseMockHandler({ runningVersion: 'dev' }))
  const screen = await mount()
  await screen.getByRole('button', { name: 'Help' }).click()

  await expect.element(screen.getByText('Version dev')).toBeVisible()
  await expect.element(screen.getByRole('menuitem', { name: /Version/ })).not.toBeInTheDocument()
  await expectAccessible()
})

test('someone who may not read the version sees the documentation and the community alone', async () => {
  worker.use(http.get(getSiteInstanceGetReleaseUrl(), () => siteRefusal(403)))
  const screen = await mount()
  await screen.getByRole('button', { name: 'Help' }).click()

  await expect.element(screen.getByRole('menuitem', { name: /^Documentation/ })).toBeVisible()
  await expect.element(screen.getByRole('menuitem', { name: /^Community/ })).toBeVisible()
  await idle()
  await expect.element(screen.getByText(/Version/)).not.toBeInTheDocument()
})
