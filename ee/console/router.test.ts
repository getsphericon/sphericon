import { QueryClient } from '@tanstack/react-query'
import { createMemoryHistory } from '@tanstack/react-router'
import { expect, test } from 'vitest'

import { StaffLicenseFeature, StaffPermission } from '#core/generated/staff-orval/models.ts'
import { getStaffInstanceGetLicenseMockHandler } from '#core/generated/staff-orval/staffmember-instance/staffmember-instance.msw.ts'
import { createAppRouter } from '#core/router.ts'
import { Route as consoleHomeRoute } from '#core/routes/console/_authed/index.tsx'
import { page, staffLicense } from '#core/test/payloads.ts'
import { signedInStaff } from '#core/test/staffSession.ts'
import { worker } from '#core/test/worker.ts'

import { getStaffWorkspacesListMockHandler } from './generated/staffee-orval/staffmember-workspaces/staffmember-workspaces.msw.ts'
import { Route as consoleWorkspacesRoute } from './routes/console/_authed/_enterprise/workspaces.index.tsx'

const newRouter = () =>
  createAppRouter(
    new QueryClient({ defaultOptions: { queries: { retry: false } } }),
    createMemoryHistory(),
  )

// The License with its features in effect.
const instanceWith = (...features: StaffLicenseFeature[]) =>
  getStaffInstanceGetLicenseMockHandler(staffLicense({ features }))

test('the console sends an Enterprise section of an Instance without the staff feature to the console home', async () => {
  const router = newRouter()
  worker.use(signedInStaff(), instanceWith(StaffLicenseFeature.audit))

  await router.navigate({ to: consoleWorkspacesRoute.to })

  expect(router.state.location.pathname).toBe('/console')
})

test('the console opens an Enterprise section of an Instance with the staff feature', async () => {
  const router = newRouter()
  worker.use(
    signedInStaff(),
    instanceWith(StaffLicenseFeature.staff),
    getStaffWorkspacesListMockHandler(page([])),
  )

  await router.navigate({ to: consoleWorkspacesRoute.to })

  expect(router.state.location.pathname).toBe(consoleWorkspacesRoute.to)
})

test('a Staff member without the section permission cannot open the Enterprise section of a licensed Instance', async () => {
  const router = newRouter()
  worker.use(signedInStaff([]), instanceWith(StaffLicenseFeature.staff))

  await router.navigate({ to: consoleHomeRoute.to })
  expect(router.state.location.pathname).toBe('/console')

  await router.navigate({ to: consoleWorkspacesRoute.to })
  expect(router.state.location.pathname).toBe('/console')
})

test('a Staff member without the Instance settings read grant opens the Enterprise section they may use', async () => {
  const router = newRouter()
  worker.use(
    signedInStaff([StaffPermission.workspacesread]),
    instanceWith(StaffLicenseFeature.staff),
    getStaffWorkspacesListMockHandler(page([])),
  )

  await router.navigate({ to: consoleWorkspacesRoute.to })

  expect(router.state.location.pathname).toBe(consoleWorkspacesRoute.to)
})

test('a console of an Instance with the staff feature opens on the Workspaces, as before the core home', async () => {
  const router = newRouter()
  worker.use(
    signedInStaff(),
    instanceWith(StaffLicenseFeature.staff),
    getStaffWorkspacesListMockHandler(page([])),
  )

  await router.navigate({ to: consoleHomeRoute.to })

  expect(router.state.location.pathname).toBe(consoleWorkspacesRoute.to)
})
