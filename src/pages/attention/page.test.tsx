import { beforeEach, expect, test } from 'vitest'

import {
  getSiteAttentionItemMock,
  getSiteWorkspaceResourceMock,
} from '../../generated/site-orval/factories/index.faker.ts'
import type { Permission } from '../../generated/site-orval/models.ts'
import { getSiteAttentionGetMockHandler } from '../../generated/site-orval/site-attention/site-attention.msw.ts'
import { getSiteConnectionsCatalogMockHandler } from '../../generated/site-orval/site-connections/site-connections.msw.ts'
import { getSiteIntegrationsListMockHandler } from '../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as attentionRoute } from '../../routes/workspaces/$workspaceId/attention.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { attentionItem, siteProvider, testId } from '../../test/payloads.ts'
import { idle } from '../../test/queryClients.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { AttentionPage } from './page.tsx'

const mount = routeMount(attentionRoute, { workspaceId: '101' })

beforeEach(() => {
  worker.use(
    getSiteConnectionsCatalogMockHandler([
      siteProvider({ providerId: 'smtp', capabilities: ['emailSend'] }),
    ]),
    getSiteIntegrationsListMockHandler([]),
  )
})

// A hold for an unverified From is lifted on Domains (ADR 0233); every other hold keeps its action.
test.each([
  {
    kind: 'broadcastHeld',
    name: 'Spring launch',
    ownAction: 'Open the broadcast',
    title: 'Spring launch is on hold',
  },
  {
    kind: 'automationCannotSend',
    name: 'Welcome',
    ownAction: 'Open the automation',
    title: 'Welcome cannot send its emails',
  },
] as const)(
  'a %s item held for an unverified domain leads to Domains, any other hold keeps its action',
  async ({ kind, name, ownAction, title }) => {
    worker.use(
      getSiteAttentionGetMockHandler({
        items: [
          {
            ...attentionItem({ kind, severity: 'blocked' }, testId(1), name),
            holdReason: 'unverified_domain',
          },
        ],
      }),
    )
    const { screen } = await renderWithRouter(<AttentionPage />, mount)
    await expect.element(screen.getByText(title, { exact: true })).toBeVisible()
    await expect
      .element(screen.getByRole('link', { name: 'Open domains' }))
      .toHaveAttribute('href', '/workspaces/101/settings/domains')
    await expect.element(screen.getByRole('link', { name: ownAction })).not.toBeInTheDocument()
    await expectAccessible()
  },
)

test.each<{ who: string; permissions: Permission[]; links: string[] }>([
  {
    who: 'one who may change the rule to both settings',
    permissions: ['workspace:update'],
    links: [
      '/workspaces/101/settings/privacy#confirmation-email',
      '/workspaces/101/settings/privacy#verified-address',
    ],
  },
  { who: 'a member who may not change it nowhere', permissions: [], links: [] },
])('a rule the upgrade held back leads $who', async ({ permissions, links }) => {
  worker.use(
    getSiteWorkspacesListMockHandler([getSiteWorkspaceResourceMock({ id: '101', permissions })]),
    getSiteAttentionGetMockHandler({
      items: [
        getSiteAttentionItemMock({
          kind: 'verifiedAddressRuleHeldBack',
          severity: 'notice',
          subject: null,
          abuse: null,
        }),
      ],
    }),
  )

  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  await expect.element(screen.getByText(/no confirmation email was set up/)).toBeVisible()
  // The links wait for the Workspace's own read, which shows nothing to a member.
  await idle()
  expect(
    screen
      .getByRole('link')
      .elements()
      .map((link) => link.getAttribute('href')),
  ).toEqual(links)
  await expectAccessible()
})
