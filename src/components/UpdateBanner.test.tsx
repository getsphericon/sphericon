import { http } from 'msw'
import { expect, test } from 'vitest'

import { getSiteInstanceGetReleaseMockHandler } from '../generated/site-orval/site-instance/site-instance.msw.ts'
import { getSiteInstanceGetReleaseUrl } from '../generated/site-orval/site-instance/site-instance.ts'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { siteRefusal } from '../test/siteRefusal.ts'
import { worker } from '../test/worker.ts'
import { UpdateBanner } from './UpdateBanner.tsx'

test('an owner is told which release is newer and which version runs', async () => {
  worker.use(
    getSiteInstanceGetReleaseMockHandler({ latestRelease: '0.4.0', runningVersion: '0.3.1' }),
  )
  const { screen } = await renderWithRouter(<UpdateBanner />)

  await expect.element(screen.getByText('A new version is available')).toBeInTheDocument()
  await expect.element(screen.getByText(/Version 0\.4\.0 of Sphericon/)).toBeInTheDocument()
  await expect.element(screen.getByText(/this instance runs 0\.3\.1/)).toBeInTheDocument()
})

test('no banner without a newer release', async () => {
  worker.use(getSiteInstanceGetReleaseMockHandler({}))
  const { screen } = await renderWithRouter(<UpdateBanner />)

  await expect.poll(() => screen.getByText('A new version is available').query()).toBeNull()
})

test('someone who owns no workspace sees no banner', async () => {
  worker.use(http.get(getSiteInstanceGetReleaseUrl(), () => siteRefusal(403)))
  const { screen } = await renderWithRouter(<UpdateBanner />)

  await expect.poll(() => screen.getByText('A new version is available').query()).toBeNull()
})
