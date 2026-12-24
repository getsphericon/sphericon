import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import { getSiteAgentConnectionsListMockHandler } from '../../../generated/site-orval/site-agent-connections/site-agent-connections.msw.ts'
import { getSiteAgentConnectionsDeleteUrl } from '../../../generated/site-orval/site-agent-connections/site-agent-connections.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as aiAgentsRoute } from '../../../routes/workspaces/$workspaceId/settings/ai-agents.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { testId, workspace as workspacePayload } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { AiAgentsPage } from './ai-agents.tsx'

const AI_AGENTS_ROUTE = routeMount(aiAgentsRoute, { workspaceId: '101' })

const workspace = workspacePayload({
  postalAddress: null,
  mcpUrl: 'https://mcp.sphericon.test/',
})

const agentConnection = {
  id: testId(7),
  name: 'Claude',
  scopes: ['contacts:read' as const],
  userId: testId(3),
  userName: 'Mary',
  userEmail: 'mary@acme.test',
  createdAt: '2026-01-02T00:00:00Z',
}

test('shows the MCP endpoint of the instance', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    getSiteAgentConnectionsListMockHandler([]),
  )

  const { screen } = await renderWithRouter(<AiAgentsPage />, AI_AGENTS_ROUTE)

  await expect
    .element(screen.getByRole('textbox', { name: 'Connector address' }))
    .toHaveValue('https://mcp.sphericon.test/mcp')
  await expectAccessible()
})

test('names an agent connection that sends to single addresses without asking', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    getSiteAgentConnectionsListMockHandler([
      { ...agentConnection, scopes: [...agentConnection.scopes, 'mcp:persistent_approval'] },
      { ...agentConnection, id: testId(8), name: 'Cursor' },
    ]),
  )

  const { screen } = await renderWithRouter(<AiAgentsPage />, AI_AGENTS_ROUTE)

  const row = screen.getByRole('row', { name: /Claude/ })
  await expect.element(row.getByText('Sends to single addresses without asking')).toBeVisible()
  const other = screen.getByRole('row', { name: /Cursor/ })
  await expect
    .element(other.getByText('Sends to single addresses without asking'))
    .not.toBeInTheDocument()
})

test('revoking an agent connection asks first, then removes it', async () => {
  const revoked: string[] = []
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    getSiteAgentConnectionsListMockHandler([agentConnection]),
    http.delete<{ workspaceId: string; agentConnectionId: string }>(
      getSiteAgentConnectionsDeleteUrl(':workspaceId', ':agentConnectionId'),
      ({ params }) => {
        revoked.push(params.agentConnectionId)
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )

  const { screen } = await renderWithRouter(<AiAgentsPage />, AI_AGENTS_ROUTE)
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Revoke' }).click()
  await screen.getByLabelText('Type Claude to confirm').fill('Claude')
  await screen.getByRole('button', { name: 'Revoke', exact: true }).click()

  await expect.poll(() => revoked).toEqual([testId(7)])
})
