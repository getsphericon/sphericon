import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import {
  getSiteOrganizationAuditFacetsMockHandler,
  getSiteOrganizationAuditListMockHandler,
} from '../../generated/site-orval/site-organization-audit/site-organization-audit.msw.ts'
import {
  getSiteOrganizationAuditExportUrl,
  getSiteOrganizationAuditListUrl,
} from '../../generated/site-orval/site-organization-audit/site-organization-audit.ts'
import { getSiteUserGetMeMockHandler } from '../../generated/site-orval/site-user/site-user.msw.ts'
import { Route as auditLogRoute } from '../../routes/organizations/$organizationId/audit-log.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { page, siteUser, testId } from '../../test/payloads.ts'
import { appShell, renderApp, renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { OrganizationAuditLogPage } from './audit-log.tsx'

const AUDIT_LOG = '/organizations/10/audit-log'

const owner = getSiteUserGetMeMockHandler(
  siteUser({
    organizations: [
      {
        id: '10',
        name: 'Acme Group',
        role: 'owner',
        accountLinkAvailable: false,
        deletionAvailable: false,
      },
    ],
  }),
)

const entry = {
  id: testId(2),
  occurredAt: '2026-01-02T03:04:05Z',
  actor: { kind: 'user' as const, id: testId(1), name: 'John' },
  action: 'organization.owner_appoint' as const,
  diff: { owner: { to: 'Mary' } },
}

beforeEach(() => {
  worker.use(
    owner,
    getSiteOrganizationAuditListMockHandler(page([entry])),
    getSiteOrganizationAuditFacetsMockHandler({
      actors: [{ kind: 'user', id: testId(1), name: 'John' }],
      actions: ['organization.owner_appoint'],
    }),
    // Last: the first handler of a call wins, and the shell refuses the log.
    ...appShell(),
  )
})

test('exports the log under the filter it shows', async () => {
  let exported = ''
  worker.use(
    http.get<{ organizationId: string }>(
      getSiteOrganizationAuditExportUrl(':organizationId'),
      ({ request }) => {
        exported = new URL(request.url).search
        return new HttpResponse('id\n', {
          headers: {
            'Content-Type': 'text/csv',
            'Content-Disposition': 'attachment; filename="audit.csv"',
          },
        })
      },
    ),
  )
  const { screen } = await renderWithRouter(
    <OrganizationAuditLogPage />,
    withSearch(routeMount(auditLogRoute, { organizationId: '10' }), {
      action: 'organization.owner_appoint',
    }),
  )

  const exportCsv = screen.getByRole('button', { name: 'Export CSV' })
  await expect.element(exportCsv).toBeVisible()
  await expectAccessible()
  await userEvent.click(exportCsv)

  await expect.poll(() => exported).toContain('action=organization.owner_appoint')
})

test('an installation without the license offers no link and shows no log', async () => {
  worker.use(http.get(getSiteOrganizationAuditListUrl(':organizationId'), () => siteRefusal(402)))
  const { screen } = await renderApp(AUDIT_LOG)

  await expect.element(screen.getByRole('heading', { name: 'Audit log' })).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Audit log' })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('table')).not.toBeInTheDocument()
})
