import { expect, test } from 'vitest'

import {
  getSiteWorkspacesGetSendingRulesMockHandler,
  getSiteWorkspacesListMockHandler,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as sendingRulesRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-rules.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { workspace as workspacePayload } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { SendingRulesPage } from './sending-rules.tsx'

const SENDING_RULES_ROUTE = routeMount(sendingRulesRoute, { workspaceId: '101' })

const workspace = workspacePayload({ postalAddress: null, permissions: ['workspace:update'] })

const serve = (sendCap: { perDay: number; sentLast24h: number } | null) =>
  worker.use(
    getSiteWorkspacesListMockHandler([{ ...workspace, sendCap }]),
    getSiteWorkspacesGetSendingRulesMockHandler({
      frequencyCaps: [],
      sendingWindows: [],
      revision: 1,
    }),
  )

test('shows the Sending rules and the Send cap the platform set beside them', async () => {
  serve({ perDay: 5000, sentLast24h: 1200 })

  const { screen } = await renderWithRouter(<SendingRulesPage />, SENDING_RULES_ROUTE)

  await expect
    .element(screen.getByRole('heading', { level: 1, name: 'Sending rules' }))
    .toBeInTheDocument()
  await expect.element(screen.getByText('No frequency caps')).toBeInTheDocument()
  await expect.element(screen.getByRole('heading', { name: 'Send cap' })).toBeInTheDocument()
  await expect.element(screen.getByText('5,000 per 24 hours')).toBeInTheDocument()
  await expect.element(screen.getByText('Set by the platform')).toBeInTheDocument()
  await expect.element(screen.getByText('Sent in the last 24 h: 1,200 / 5,000')).toBeInTheDocument()
  await expectAccessible()
})

test('shows no Send cap when none applies', async () => {
  serve(null)

  const { screen } = await renderWithRouter(<SendingRulesPage />, SENDING_RULES_ROUTE)

  await expect.element(screen.getByText('No frequency caps')).toBeInTheDocument()
  await expect.element(screen.getByRole('heading', { name: 'Send cap' })).not.toBeInTheDocument()
  await expect.element(screen.getByText('Set by the platform')).not.toBeInTheDocument()
})
