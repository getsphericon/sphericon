import { expect, test } from 'vitest'

import {
  getSiteAuditListMockHandler,
  getSiteAuditFacetsMockHandler,
  getSiteAuditGetRetentionMockHandler,
} from '../../../generated/site-orval/site-audit/site-audit.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as auditLogRoute } from '../../../routes/workspaces/$workspaceId/settings/audit-log.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { testId, workspace as workspacePayload } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { AuditLogPage } from './audit-log.tsx'

const AUDIT_LOG_ROUTE = routeMount(auditLogRoute, { workspaceId: '101' })

const workspace = workspacePayload({
  postalAddress: null,
  mcpUrl: 'https://mcp.sphericon.test/',
})

function serveTheLog() {
  worker.use(
    getSiteAuditListMockHandler({
      page: 1,
      pageSize: 25,
      totalItems: 1,
      totalPages: 1,
      items: [
        {
          requestId: null,
          ip: null,
          userAgent: null,
          credential: null,
          id: testId(2),
          occurredAt: '2026-01-02T03:04:05Z',
          actor: { kind: 'user', id: testId(1), name: 'John' },
          action: 'membership.update',
          target: { type: 'membership', id: testId(3), name: 'Mary' },
          diff: { role: { from: 'member', to: 'admin' } },
        },
      ],
    }),
    getSiteAuditFacetsMockHandler({ actors: [], actions: [], targetTypes: [] }),
    getSiteAuditGetRetentionMockHandler({ retentionDays: 90, revision: 1 }),
  )
}

test('a member who reads the log sees it with its export', async () => {
  serveTheLog()
  worker.use(getSiteWorkspacesListMockHandler([{ ...workspace, permissions: ['audit:read'] }]))

  const { screen } = await renderWithRouter(<AuditLogPage />, AUDIT_LOG_ROUTE)

  await expect.element(screen.getByText('John')).toBeInTheDocument()
  await expectAccessible()
  await expect.element(screen.getByRole('button', { name: 'Export CSV' })).toBeInTheDocument()
})

test('a member without audit:read sees the title and neither the log nor its export', async () => {
  serveTheLog()
  worker.use(getSiteWorkspacesListMockHandler([{ ...workspace, role: 'member' }]))

  const { screen } = await renderWithRouter(<AuditLogPage />, AUDIT_LOG_ROUTE)

  await expect.element(screen.getByRole('heading', { name: 'Audit log' })).toBeInTheDocument()
  await expect.element(screen.getByText('John')).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Export CSV' })).not.toBeInTheDocument()
})
