import { createMemoryHistory } from '@tanstack/react-router'
import type { RequestHandler } from 'msw'
import { expect, onTestFinished, test } from 'vitest'

import {
  getSitePostalAddressMock,
  getSiteUserOrganizationMock,
  getSiteUserResourceMock,
  getSiteWorkspaceResourceMock,
} from './generated/site-orval/factories/index.faker.ts'
import { Permission } from './generated/site-orval/models.ts'
import { getSiteUserGetMeMockHandler } from './generated/site-orval/site-user/site-user.msw.ts'
import { getSiteWorkspacesListMockHandler } from './generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { StaffPermission } from './generated/staff-orval/models.ts'
import { createAppRouter } from './router.ts'
import { expectAccessible } from './test/expectAccessible.ts'
import { permissionsOf } from './test/mockContract.ts'
import { idle } from './test/queryClients.ts'
import { makeQueryClient } from './test/renderWithProviders.tsx'
import { renderApp } from './test/renderWithRouter.tsx'
import { signedInStaff } from './test/staffSession.ts'
import { worker } from './test/worker.ts'

// Every operation of both contracts, answered with what its schema allows (`get<Tag>Mock`).
const contracts = import.meta.glob<Record<string, () => RequestHandler[]>>(
  './generated/{site,staff}-orval/*/*.msw.ts',
  { eager: true },
)
const answers = Object.values(contracts).flatMap((module) =>
  Object.entries(module).flatMap(([name, handlers]) =>
    /^get\w+(?<!Response)Mock$/u.test(name) ? handlers() : [],
  ),
)

const { routesByPath } = createAppRouter(makeQueryClient(), createMemoryHistory())
const PAGES = Object.keys(routesByPath)
  .map((path) => path.replace('$channel', 'email').replaceAll(/\$\w+/gu, '101'))
  .toSorted()

// The person who opens the page: an Owner holds every permission, and one without any is a Member.
function signedIn(permissions: { site: Permission[]; staff: StaffPermission[] }) {
  const role = permissions.site.length > 0 ? 'owner' : 'member'
  return [
    getSiteWorkspacesListMockHandler([
      getSiteWorkspaceResourceMock({
        id: '101',
        role,
        permissions: permissions.site,
        postalAddress: getSitePostalAddressMock({ country: 'US' }),
        suspendedAt: null,
        secondFactorWithheld: false,
      }),
    ]),
    getSiteUserGetMeMockHandler(
      getSiteUserResourceMock({
        signupSurveyDue: false,
        organizations: [
          getSiteUserOrganizationMock({ id: '101', role: 'owner', accountLinkAvailable: true }),
        ],
      }),
    ),
    signedInStaff(permissions.staff),
  ]
}

async function openPage(path: string) {
  const { router, screen } = await renderApp(path)
  await expect.poll(() => router.state.status).toBe('idle')
  await idle()
  await expect
    .element(screen.getByRole('heading', { name: 'Something went wrong' }))
    .not.toBeInTheDocument()
  return router
}

test.each(PAGES)('%s opens for who may do everything, and is accessible', async (path) => {
  worker.use(
    ...signedIn({ site: Object.values(Permission), staff: Object.values(StaffPermission) }),
    ...answers,
  )

  const router = await openPage(path)

  expect(router.state.matches.map(({ status }) => status)).not.toContain('notFound')
  await expectAccessible()
})

// Pages that are nothing without one permission: they ask, and show the server's refusal in place of
// what they are about.
const BEHIND_A_PERMISSION = new Set([
  '/console/sign-up-items/101',
  '/workspaces/101/contacts/imports/101',
  '/workspaces/101/settings/audit-log',
  '/workspaces/101/settings/webhooks',
  '/workspaces/101/settings/webhooks/101',
  '/workspaces/101/settings/webhooks/new',
])
const OPEN_TO_ALL = PAGES.filter((path) => !BEHIND_A_PERMISSION.has(path))

// What a request asks for that needs a permission: nothing for one anybody may make.
function guarded(request: Request) {
  const needed = permissionsOf(request)
  return needed.length > 0
    ? [`${request.method} ${new URL(request.url).pathname}: ${needed.join(', ')}`]
    : []
}

// The server refuses such a request, so the page would show an error where it should show less.
test.each(OPEN_TO_ALL)(
  '%s asks for nothing a person without permissions is refused',
  async (path) => {
    const refused: string[] = []
    const record = ({ request }: { request: Request }) => {
      refused.push(...guarded(request))
    }
    worker.events.on('request:start', record)
    onTestFinished(() => {
      worker.events.removeListener('request:start', record)
    })
    worker.use(...signedIn({ site: [], staff: [] }), ...answers)

    await openPage(path)

    expect(refused).toEqual([])
  },
)
