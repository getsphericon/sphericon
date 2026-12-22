import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  getSiteAuditListMockHandler,
  getSiteAuditFacetsMockHandler,
  getSiteAuditGetRetentionMockHandler,
} from '../../../generated/site-orval/site-audit/site-audit.msw.ts'
import { getSiteAuditListUrl } from '../../../generated/site-orval/site-audit/site-audit.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as auditLogRoute } from '../../../routes/workspaces/$workspaceId/settings/audit-log.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { testId, workspace as workspacePayload } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../../test/routeMount.ts'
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

// The log's pages are the route's search (ADR 0342): the page opens from a link, moves by the URL,
// and a change of the filter starts again from the first.
test("pages the log by the route's search, and a filter change returns to the first page", async () => {
  const asked: (string | null)[][] = []
  worker.use(
    getSiteWorkspacesListMockHandler([{ ...workspace, permissions: ['audit:read'] }]),
    getSiteAuditFacetsMockHandler({
      actors: [],
      actions: ['integration.update', 'membership.update'],
      targetTypes: [],
    }),
    getSiteAuditGetRetentionMockHandler({ retentionDays: 90, revision: 1 }),
    http.get<{ workspaceId: string }>(getSiteAuditListUrl(':workspaceId'), ({ request }) => {
      const query = new URL(request.url).searchParams
      asked.push([query.get('page'), query.get('pageSize'), query.get('action')])
      return HttpResponse.json({
        page: Number(query.get('page')),
        pageSize: 25,
        totalItems: 60,
        totalPages: 3,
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
      })
    }),
  )

  const { screen, router } = await renderWithRouter(
    <AuditLogPage />,
    withSearch(AUDIT_LOG_ROUTE, { page: '2' }),
  )
  await expect.element(screen.getByText('John')).toBeInTheDocument()
  expect(asked).toContainEqual(['2', '25', null])

  await screen.getByRole('button', { name: 'Next page' }).click()

  await expect.poll(() => router.state.location.search).toEqual({ page: 3 })
  await expect.poll(() => asked).toContainEqual(['3', '25', null])

  await screen.getByRole('combobox', { name: 'Action' }).click()
  await screen.getByRole('option', { name: /Changed an integration/ }).click()

  await expect.poll(() => asked).toContainEqual(['1', '25', 'integration.update'])
  expect(router.state.location.search).toEqual({ action: 'integration.update' })
})
