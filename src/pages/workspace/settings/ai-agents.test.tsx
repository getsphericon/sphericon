import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  handleSiteAgentConnectionsDelete,
  handleSiteAgentConnectionsList,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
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
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteAgentConnectionsList({ body: [] }),
  )

  const { screen } = await renderWithRouter(<AiAgentsPage />, AI_AGENTS_ROUTE)

  await expect
    .element(screen.getByRole('textbox', { name: 'Connector address' }))
    .toHaveValue('https://mcp.sphericon.test/mcp')
  await expectAccessible()
})

test('lists the Agent connections with the member each belongs to', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteAgentConnectionsList({ body: [agentConnection] }),
  )

  const { screen } = await renderWithRouter(<AiAgentsPage />, AI_AGENTS_ROUTE)

  await expect.element(screen.getByText('Claude', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Mary (mary@acme.test)')).toBeInTheDocument()
})

test('revoking an agent connection asks first, then removes it', async () => {
  const revoked: string[] = []
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteAgentConnectionsList({ body: [agentConnection] }),
    handleSiteAgentConnectionsDelete(({ params }) => {
      revoked.push(params.agentConnectionId)
      return new HttpResponse(null, { status: 204 })
    }),
  )

  const { screen } = await renderWithRouter(<AiAgentsPage />, AI_AGENTS_ROUTE)
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Revoke' }).click()
  await screen.getByLabelText('Type Claude to confirm').fill('Claude')
  await screen.getByRole('button', { name: 'Revoke', exact: true }).click()

  await expect.poll(() => revoked).toEqual([testId(7)])
})
