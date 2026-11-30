import { expect, test } from 'vitest'

import {
  handleSiteAuditFacets,
  handleSiteAuditGetRetention,
  handleSiteAuditList,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import { Route as auditLogRoute } from '../../../routes/workspaces/$workspaceId/settings/audit-log.tsx'
import { testId, workspace as workspacePayload } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { AuditLogPage } from './audit-log.tsx'

const AUDIT_LOG_ROUTE = routeMount(auditLogRoute, { workspaceId: 'TestWs01' })

const workspace = workspacePayload({
  postalAddress: null,
  mcpUrl: 'https://mcp.sphericon.test/',
})

function serveTheLog() {
  worker.use(
    handleSiteAuditList({
      body: {
        nextCursor: null,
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
      },
    }),
    handleSiteAuditFacets({ body: { actors: [], actions: [], targetTypes: [] } }),
    handleSiteAuditGetRetention({ body: { retentionDays: 90, revision: 1 } }),
  )
}

test('a member who reads the log sees it with its export', async () => {
  serveTheLog()
  worker.use(handleSiteWorkspacesList({ body: [{ ...workspace, permissions: ['audit:read'] }] }))

  const { screen } = await renderWithRouter(<AuditLogPage />, AUDIT_LOG_ROUTE)

  await expect.element(screen.getByText('John')).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Actions', exact: true }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Export CSV' })).toBeInTheDocument()
})

test('a member without audit:read sees the title and neither the log nor its export', async () => {
  serveTheLog()
  worker.use(handleSiteWorkspacesList({ body: [{ ...workspace, role: 'member' }] }))

  const { screen } = await renderWithRouter(<AuditLogPage />, AUDIT_LOG_ROUTE)

  await expect.element(screen.getByRole('heading', { name: 'Audit log' })).toBeInTheDocument()
  await expect.element(screen.getByText('John')).not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Actions', exact: true }))
    .not.toBeInTheDocument()
})
