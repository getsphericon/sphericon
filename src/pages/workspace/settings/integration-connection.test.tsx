import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test, vi } from 'vitest'
import { page as browser, userEvent } from 'vitest/browser'

import { BusinessOperationLeftOut } from '../../../generated/site-orval/models.ts'
import type {
  ConnectionCheck,
  ConnectionDetails,
  Permission,
  SiteAdAudienceResource,
  SiteConnectionAdAudience,
  SiteDataSourceSummary,
  SiteStartConnectionOAuthInput,
  SiteProviderCatalogEntry,
  SiteReception,
  SiteTopicSubscription,
  SiteWarehouseFeedSettings,
  StreamImport,
} from '../../../generated/site-orval/models.ts'
import { getSiteAdAudiencesListOfConnectionMockHandler } from '../../../generated/site-orval/site-ad-audiences/site-ad-audiences.msw.ts'
import {
  getSiteAdSpendReadingsGetMockHandler,
  getSiteAdSpendReadingsListSyncRunsMockHandler,
} from '../../../generated/site-orval/site-ad-spend/site-ad-spend.msw.ts'
import { getSiteAdSpendReadingsGetUrl } from '../../../generated/site-orval/site-ad-spend/site-ad-spend.ts'
import {
  getSiteConnectionsCatalogMockHandler,
  getSiteConnectionsListMockHandler,
  getSiteConnectionsGetMockHandler,
  getSiteConnectionsGetReceptionMockHandler,
  getSiteConnectionsUpdateMockHandler,
  getSiteConnectionsPutReceptionMockHandler,
  getSiteConnectionsListConsentFormsMockHandler,
  getSiteConnectionsListTopicSubscriptionsMockHandler,
  getSiteConnectionsPutTopicSubscriptionMockHandler,
  getSiteConnectionsListBusinessEventDeliveriesMockHandler,
  getSiteConnectionsDeleteMockHandler,
  getSiteConnectionsDependenciesMockHandler,
  getSiteConnectionsCheckMockHandler,
  getSiteStreamImportsGetMockHandler,
  getSiteStreamImportsListSyncRunsMockHandler,
  getSiteStreamImportsResumeMockHandler,
} from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import {
  getSiteConnectionsCheckUrl,
  getSiteConnectionsListConsentFormsUrl,
  getSiteConnectionsPutTopicSubscriptionUrl,
  getSiteConnectionsPauseUrl,
  getSiteConnectionsCreateOAuthAttemptUrl,
  getSiteConnectionsDiscardBusinessEventDeliveryUrl,
  getSiteConnectionsListBusinessEventDeliveriesUrl,
  getSiteConnectionsRetryBusinessEventDeliveryUrl,
  getSiteConnectionsAcknowledgeBusinessEventDeliveryUrl,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { getSiteDataSourcesListMockHandler } from '../../../generated/site-orval/site-data-sources/site-data-sources.msw.ts'
import { getSiteIntegrationsListMockHandler } from '../../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteWarehouseFeedsGetMockHandler } from '../../../generated/site-orval/site-warehouse-feeds/site-warehouse-feeds.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as connectionRoute } from '../../../routes/workspaces/$workspaceId/settings/integrations_/$providerId_/connections/$connectionId.tsx'
import { answerOf, inTurn } from '../../../test/answers.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  SHOPIFY_DATA_SOURCE,
  SHOPIFY_SETUP_PROVIDER,
  emailIntegration,
  genericEmailConfig,
  noProviderLimit,
  page,
  siteProvider,
  standing,
  testId,
  workspace,
} from '../../../test/payloads.ts'
import { idle } from '../../../test/queryClients.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { requestGate } from '../../../test/requestGate.ts'
import { routeMount, withSearch } from '../../../test/routeMount.ts'
import { refusedStanding } from '../../../test/sendingProviders.ts'
import { settingOf } from '../../../test/settings.ts'
import { siteRefusal } from '../../../test/siteRefusal.ts'
import { worker } from '../../../test/worker.ts'
import { IntegrationConnectionPage } from './integration-connection.tsx'

const store: ConnectionDetails = {
  id: testId(45),
  name: 'Test store',
  providerId: 'shopify',
  settingsVersion: 1,
  paused: false,
  managed: false,
  canChangeAuthorization: true,
  canSetPause: true,
  canDelete: true,
  canCheck: true,
  senderChannels: [],
  senderBlockedBy: null,
  troubles: [],
  revision: 1,

  ...noProviderLimit(),
  standing: standing(),
  waitingDeliveries: 0,
  wonDealsCountedSince: null,
  subscribersVouchedSince: null,
  subscribersUnread: false,
  status: 'working',
  oauthMetadata: {
    account: 'example-store.myshopify.com',
    hasAuthorization: true,
    grantedScopes: ['read_orders'],
  },
}

const activeOrderTopic: SiteTopicSubscription = {
  id: 'orders',
  displayName: 'Orders',
  parametersSchema: '',
  parameters: {},
  state: 'active',
  active: true,
  desiredActive: true,
  canActivate: true,
  canRemove: true,
  offered: true,
}

const inactiveOrderTopic: SiteTopicSubscription = {
  ...activeOrderTopic,
  state: 'inactive',
  active: false,
  desiredActive: false,
  canRemove: false,
  offered: true,
}

beforeEach(() => {
  worker.use(getSiteAdAudiencesListOfConnectionMockHandler([]))
  worker.use(
    getSiteStreamImportsListSyncRunsMockHandler({
      items: [],
      page: 1,
      pageSize: 10,
      totalItems: 0,
      totalPages: 0,
    }),
  )
  worker.use(
    getSiteConnectionsGetReceptionMockHandler({
      address: null,
      configured: false,
      settings: {},
      consentQuestions: {},
    }),
  )
})

test('a paused store says how many deliveries wait for its resume', async () => {
  worker.use(
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteConnectionsListTopicSubscriptionsMockHandler([activeOrderTopic]),
    getSiteWorkspacesListMockHandler([workspace({ role: 'member' })]),
    getSiteConnectionsListMockHandler([store]),
    getSiteConnectionsGetMockHandler({ ...store, paused: true, waitingDeliveries: 3 }),
  )

  const { screen } = await openStore()
  await expect
    .element(screen.getByText('3 deliveries are waiting for the connection to resume.'))
    .toBeVisible()
})

async function openStore(providerId = store.providerId, urlPage?: string) {
  const mount = routeMount(connectionRoute, {
    workspaceId: '101',
    providerId,
    connectionId: store.id,
  })
  return renderWithRouter(
    <IntegrationConnectionPage />,
    urlPage ? withSearch(mount, { page: urlPage }) : mount,
  )
}

async function openStoreActions(screen: Awaited<ReturnType<typeof openStore>>['screen']) {
  await screen.getByRole('button', { name: 'Account actions' }).click()
}

// A service that supplies leads and takes audiences: one account, one page (ADR 0422).
const leadAds: SiteProviderCatalogEntry = {
  ...SHOPIFY_SETUP_PROVIDER,
  providerId: 'example-lead-ads',
  displayName: 'Example Lead Ads',
  adAudiences: { minimumMembers: 100 },
  dataSource: {
    receiveEvents: { mode: 'direct', accountConsentForms: false, settingsSchema: '' },
    subscriptionTopics: [{ id: 'orders', displayName: 'Leads', parametersSchema: '' }],
    importStreams: SHOPIFY_DATA_SOURCE.importStreams,
  },
}

const leadAccount: ConnectionDetails = {
  ...store,
  name: 'Brand account',
  providerId: leadAds.providerId,
}

function serveLeadAds(permissions: Permission[], account: Partial<ConnectionDetails> = {}) {
  worker.use(
    getSiteConnectionsCatalogMockHandler([leadAds]),
    getSiteWorkspacesListMockHandler([workspace({ permissions })]),
    getSiteConnectionsGetMockHandler({ ...leadAccount, ...account }),
    getSiteConnectionsListTopicSubscriptionsMockHandler([
      { ...inactiveOrderTopic, displayName: 'Leads' },
    ]),
    getSiteConnectionsListBusinessEventDeliveriesMockHandler(page([])),
  )
}

test.each([
  { screenName: 'a desktop', width: 1280, height: 900 },
  { screenName: 'a phone', width: 390, height: 844 },
])(
  'an account that supplies leads and takes audiences has all of it on one page, on $screenName',
  async ({ width, height }) => {
    await browser.viewport(width, height)
    serveLeadAds(['integrations:manage'])

    const { screen } = await openStore(leadAds.providerId)

    await expect.element(screen.getByRole('heading', { name: 'Brand account' })).toBeVisible()
    await expect
      .element(screen.getByRole('link', { name: 'Integrations' }))
      .toHaveAttribute('href', '/workspaces/101/settings/integrations')
    await expect
      .element(screen.getByRole('link', { name: 'Example Lead Ads' }))
      .toHaveAttribute('href', '/workspaces/101/settings/integrations/example-lead-ads')
    await expect.element(screen.getByRole('heading', { name: 'Direct callbacks' })).toBeVisible()
    await expect.element(screen.getByRole('button', { name: 'Subscribe' })).toBeVisible()
    await expect.element(screen.getByRole('heading', { name: 'Data sync' })).toBeVisible()
    await expect.element(screen.getByRole('button', { name: 'Reauthorize' })).toBeVisible()
    await expectAccessible()
  },
)

test('a Member who cannot manage integrations sees the state and none of the actions', async () => {
  serveLeadAds([], { status: 'provider_refused', standing: refusedStanding })

  const { screen } = await openStore(leadAds.providerId)

  await expect.element(screen.getByText('Access refused')).toBeVisible()
  await expect
    .element(screen.getByRole('alert').filter({ hasText: 'Credentials refused' }))
    .toBeVisible()
  await expect.element(screen.getByText('Account example-store.myshopify.com')).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Reauthorize' })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Subscribe' })).not.toBeInTheDocument()
  await openStoreActions(screen)
  await expect.element(screen.getByRole('menuitem', { name: 'Review uses' })).toBeVisible()
  const items = screen.getByRole('menuitem').elements()
  expect(items.map((item) => item.textContent)).toEqual(['Review uses'])
  await expectAccessible()
})

// An account of a CRM that reports won deals and keeps its setting. It returns the bodies the account was
// updated with.
function serveCRM(permissions: Permission[], account: Partial<ConnectionDetails> = {}): unknown[] {
  let stored: ConnectionDetails = {
    ...leadAccount,
    wonDeals: { arriving: true, withoutOrder: 0, otherOrders: false },
    ...account,
  }
  const updates: unknown[] = []
  serveLeadAds(permissions)
  worker.use(
    getSiteConnectionsGetMockHandler(() => stored),
    getSiteConnectionsUpdateMockHandler(async ({ request }) => {
      const input = await request.json()
      updates.push(input)
      stored = {
        ...stored,
        wonDealsCountedSince: input.countWonDeals ? '2026-03-01T10:00:00Z' : null,
      }
      return stored
    }),
  )
  return updates
}

test('counts won deals as Orders at once, and says that messages may be credited with them', async () => {
  const updates = serveCRM(['integrations:manage'])
  const { screen } = await openStore(leadAds.providerId)

  await expect.element(screen.getByText(/messages may be credited with it/)).toBeVisible()
  await expect.element(screen.getByText(/whose contact has no email there/)).toBeVisible()
  await expect.element(screen.getByText(/counts twice in revenue/)).not.toBeInTheDocument()
  await expect.element(screen.getByText(/^Deals are not coming in/)).not.toBeInTheDocument()
  const setting = screen.getByRole('switch', { name: 'Count won deals as Orders' })
  await expect.element(setting).not.toBeChecked()
  await expectAccessible()
  await setting.click()
  await expect.poll(() => updates).toEqual([{ name: leadAccount.name, countWonDeals: true }])
  await expect.element(setting).toBeChecked()
  await expect.element(screen.getByText(/^Counting deals won since /)).toBeVisible()
})

test('warns of Orders of another origin before won deals are counted', async () => {
  serveCRM(['integrations:manage'], {
    wonDeals: { arriving: true, withoutOrder: 0, otherOrders: true },
  })
  const { screen } = await openStore(leadAds.providerId)
  await expect
    .element(screen.getByRole('alert').filter({ hasText: 'counts twice in revenue' }))
    .toBeVisible()
})

test('says that no deals are coming in beside the setting that counts them', async () => {
  serveCRM(['integrations:manage'], {
    wonDealsCountedSince: '2026-03-01T10:00:00Z',
    wonDeals: { arriving: false, withoutOrder: 0, otherOrders: false },
  })
  const { screen } = await openStore(leadAds.providerId)
  await expect
    .element(
      screen.getByRole('alert').filter({ hasText: /not coming in.*set up its direct callbacks/ }),
    )
    .toBeVisible()
})

test('tells a Member who cannot manage integrations whom to ask when no deals are coming in', async () => {
  serveCRM([], { wonDeals: { arriving: false, withoutOrder: 0, otherOrders: false } })
  const { screen } = await openStore(leadAds.providerId)
  await expect
    .element(
      screen.getByRole('alert').filter({ hasText: /not coming in.*Ask someone who can manage/ }),
    )
    .toBeVisible()
  await expect.element(screen.getByText(/set up its direct callbacks/)).not.toBeInTheDocument()
})

test('says how many won deals made no Order, and asks before it stops counting', async () => {
  const updates = serveCRM(['integrations:manage'], {
    wonDealsCountedSince: '2026-03-01T10:00:00Z',
    wonDeals: { arriving: true, withoutOrder: 3, otherOrders: false },
  })
  const { screen } = await openStore(leadAds.providerId)

  await expect.element(screen.getByText(/^Counting deals won since /)).toBeVisible()
  await expect.element(screen.getByText(/^3 won deals made no Order/)).toBeVisible()
  const setting = screen.getByRole('switch', { name: 'Count won deals as Orders' })
  await setting.click()
  const dialog = screen.getByRole('dialog', { name: 'Stop counting won deals?' })
  await expect.element(dialog.getByText(/The Orders already made stay/)).toBeVisible()
  await dialog.getByRole('button', { name: 'Stop counting' }).click()
  await expect.poll(() => updates).toEqual([{ name: leadAccount.name, countWonDeals: false }])
  await expect.element(setting).not.toBeChecked()
  await expect.element(screen.getByText(/^Counting deals won since /)).not.toBeInTheDocument()
})

test('a Member who cannot manage integrations reads the setting of won deals', async () => {
  serveCRM([], { wonDealsCountedSince: '2026-03-01T10:00:00Z' })
  const { screen } = await openStore(leadAds.providerId)
  const setting = screen.getByRole('switch', { name: 'Count won deals as Orders' })
  await expect.element(setting).toBeChecked()
  await expect.element(setting).toBeDisabled()
})

test('an account whose Provider reports no won deals has no setting of them', async () => {
  serveLeadAds(['integrations:manage'])
  const { screen } = await openStore(leadAds.providerId)
  await expect.element(screen.getByRole('heading', { name: 'Data sync' })).toBeVisible()
  await expect.element(screen.getByRole('switch')).not.toBeInTheDocument()
})

// An account that brings subscribers and keeps the word of who vouches for them. It returns the bodies the
// account was updated with and the addresses it was read at.
function serveNewsletter(permissions: Permission[], account: Partial<ConnectionDetails> = {}) {
  let stored: ConnectionDetails = {
    ...leadAccount,
    subscribers: { unverified: 3, applying: false },
    ...account,
  }
  const updates: unknown[] = []
  const reads: string[] = []
  serveLeadAds(permissions)
  worker.use(
    getSiteConnectionsGetMockHandler(({ request }) => {
      reads.push(request.url)
      return stored
    }),
    getSiteConnectionsUpdateMockHandler(async ({ request }) => {
      const input = await request.json()
      updates.push(input)
      stored = {
        ...stored,
        subscribers: { unverified: 3, applying: true },
        subscribersVouchedSince: input.vouchForSubscribers ? '2026-03-01T10:00:00Z' : null,
      }
      return stored
    }),
  )
  // The job of the setting ends: whoever is left is one the word cannot cover.
  const settle = (unverified: number) => {
    stored = { ...stored, subscribers: { unverified, applying: false } }
  }
  return { updates, settle, reads }
}

const VOUCH = "Treat the addresses of this service's subscribers as verified"

test('an Owner vouches for the subscribers of an account, whose unverified addresses it counts', async () => {
  const { updates, settle, reads } = serveNewsletter(['integrations:manage'])
  const { screen } = await openStore(leadAds.providerId)

  await expect
    .element(screen.getByText('3 subscribers have an address that is not verified'))
    .toBeVisible()
  const setting = screen.getByRole('switch', { name: VOUCH })
  await expect.element(setting).not.toBeChecked()
  await expectAccessible()
  // Not before: the accessibility check waits on a timer itself.
  vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval', 'setTimeout', 'clearTimeout'] })
  try {
    setting.element().focus()
    await userEvent.keyboard(' ')
    await expect
      .poll(() => updates)
      .toEqual([{ name: leadAccount.name, vouchForSubscribers: true }])
    await expect.element(setting).toBeChecked()
    await expect.element(screen.getByText(/^Vouched for since /)).toBeVisible()
    settle(1)
    await vi.advanceTimersByTimeAsync(2000)
    await expect
      .element(screen.getByText('1 subscriber has an address that is not verified'))
      .toBeVisible()
    // The one left does not keep the page asking.
    const settled = [...reads]
    await vi.advanceTimersByTimeAsync(10_000)
    expect(reads).toEqual(settled)
  } finally {
    vi.useRealTimers()
  }
})

const RUN_AGAIN = /Run the import again to count them/

test('says beside the count that a new import brings the rest', async () => {
  serveNewsletter(['integrations:manage'], { subscribersUnread: true })
  const { screen } = await openStore(leadAds.providerId)

  await expect.element(screen.getByText(RUN_AGAIN)).toBeVisible()
  await expect.element(screen.getByRole('switch', { name: VOUCH })).toBeVisible()
  await expectAccessible()
})

test('says that a new import brings the subscribers when it knows of none', async () => {
  serveLeadAds(['integrations:manage'])
  worker.use(getSiteConnectionsGetMockHandler({ ...leadAccount, subscribersUnread: true }))
  const { screen } = await openStore(leadAds.providerId)

  await expect.element(screen.getByText(RUN_AGAIN)).toBeVisible()
  await expect.element(screen.getByRole('switch', { name: VOUCH })).not.toBeInTheDocument()
  await expectAccessible()
})

test('says nothing of a new import that would bring nobody', async () => {
  serveNewsletter(['integrations:manage'])
  const { screen } = await openStore(leadAds.providerId)

  await expect.element(screen.getByRole('switch', { name: VOUCH })).toBeVisible()
  await expect.element(screen.getByText(RUN_AGAIN)).not.toBeInTheDocument()
  await expectAccessible()
})

test('says what stops being verified before it takes the word back', async () => {
  const { updates } = serveNewsletter(['integrations:manage'], {
    subscribersVouchedSince: '2026-03-01T10:00:00Z',
  })
  const { screen } = await openStore(leadAds.providerId)

  const setting = screen.getByRole('switch', { name: VOUCH })
  await setting.click()
  const dialog = screen.getByRole('dialog', {
    name: "Stop treating these subscribers' addresses as verified?",
  })
  await expect.element(dialog.getByText(/verified in another way stays verified/)).toBeVisible()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Turn off' }).click()
  await expect.poll(() => updates).toEqual([{ name: leadAccount.name, vouchForSubscribers: false }])
  await expect.element(setting).not.toBeChecked()
})

test('a Member who cannot manage integrations reads who is vouched for', async () => {
  serveNewsletter([], { subscribersVouchedSince: '2026-03-01T10:00:00Z' })
  const { screen } = await openStore(leadAds.providerId)
  const setting = screen.getByRole('switch', { name: VOUCH })
  await expect.element(setting).toBeChecked()
  await expect.element(setting).toBeDisabled()
  await expectAccessible()
})

test('an account that brought no subscriber has nobody to vouch for', async () => {
  serveLeadAds(['integrations:manage'])
  const { screen } = await openStore(leadAds.providerId)
  await expect.element(screen.getByRole('heading', { name: 'Data sync' })).toBeVisible()
  await expect.element(screen.getByRole('switch', { name: VOUCH })).not.toBeInTheDocument()
  await expectAccessible()
})

test('Test connection says that the account may not read deals', async () => {
  serveCRM(['integrations:manage'])
  worker.use(
    getSiteConnectionsCheckMockHandler({
      access: 'available',
      warnings: [],
      permissions: [{ permission: 'wonDealsRead', availability: 'unavailable' }],
      features: [],
    }),
  )
  const { screen } = await openStore(leadAds.providerId)
  await openStoreActions(screen)
  await screen.getByRole('menuitem', { name: 'Test connection' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Test connection' })
  await expect.element(dialog.getByText('Permission to read deals')).toBeVisible()
  await expect.element(dialog.getByText(/^The account may not read deals/)).toBeVisible()
})

test('a paused account that takes audiences says that people who left stay in the lists', async () => {
  serveLeadAds(['integrations:manage'], { paused: true, status: 'paused' })

  const { screen } = await openStore(leadAds.providerId)

  await expect.element(screen.getByText(/stay in the lists at the platform/)).toBeVisible()
})

function adAudience(
  segmentId: number,
  segmentName: string,
  extra: Partial<SiteAdAudienceResource> = {},
): SiteConnectionAdAudience {
  return {
    segmentId: testId(segmentId),
    segmentName,
    audience: {
      id: testId(segmentId + 100),
      connectionId: leadAccount.id,
      connectionName: leadAccount.name,
      providerId: leadAds.providerId,
      providerName: leadAds.displayName,
      minimumMembers: 100,
      name: `${segmentName} x1`,
      segmentVersion: 1,
      wanted: 'on',
      state: 'ready',
      issue: null,
      hold: null,
      listMayStand: true,
      peopleSent: 1234,
      lastListAt: new Date().toISOString(),
      nextSyncAt: new Date().toISOString(),
      statedAt: '2026-03-01T00:00:00Z',
      statedBy: 'john@example.com',
      ...extra,
    },
  }
}

test.each([
  { screenName: 'a desktop', width: 1280, height: 900 },
  { screenName: 'a phone', width: 390, height: 844 },
])(
  'the Ad audiences of an account are listed, each linked to its Segment, on $screenName',
  async ({ width, height }) => {
    await browser.viewport(width, height)
    serveLeadAds(['ad_audiences:manage', 'integrations:manage'])
    worker.use(
      getSiteAdAudiencesListOfConnectionMockHandler([
        adAudience(1, 'VIP customers'),
        adAudience(2, 'Readers', { state: 'pending', lastListAt: null, peopleSent: 0 }),
      ]),
    )

    const { screen } = await openStore(leadAds.providerId)

    const table = screen.getByRole('table', { name: 'Ad audiences' })
    await expect
      .element(table.getByRole('link', { name: 'VIP customers', exact: true }))
      .toHaveAttribute('href', `/workspaces/101/segments/${testId(1)}?tab=ads`)
    await expect
      .element(table.getByRole('link', { name: 'Readers', exact: true }))
      .toHaveAttribute('href', `/workspaces/101/segments/${testId(2)}?tab=ads`)
    await expect.element(table.getByText('VIP customers x1')).toBeVisible()
    await expect.element(table.getByText('Ready', { exact: true })).toBeVisible()
    await expect.element(table.getByText('1,234')).toBeVisible()
    await expect.element(table.getByText('Waiting to send', { exact: true })).toBeVisible()
    // The statement is made at the Segment: nothing is turned on, updated or off here, and the only
    // buttons are the statuses, which open what they mean.
    const buttons = table.getByRole('button').elements()
    expect(buttons.map((button) => button.textContent)).toEqual(['Ready', 'Waiting to send'])
    await expectAccessible()
  },
)

test.each([
  {
    name: 'being turned off',
    state: { wanted: 'removed' },
    status: 'Turning off',
    says: /is being deleted at Example Lead Ads/,
  },
  {
    name: 'held by its account',
    state: { hold: 'connectionRefused' },
    status: 'Access refused',
    says: /refuses the connection’s credentials/,
  },
  {
    name: 'refused',
    state: { state: 'failed' },
    status: 'Not processed',
    says: /could not process the list/,
  },
  {
    name: 'nothing replaces',
    state: { hold: 'connectionPaused' },
    status: 'Paused',
    says: /still in the list at Example Lead Ads/,
  },
] as const)(
  "the status of an Ad audience $name opens the words of the Segment's page",
  async ({ state, status, says }) => {
    serveLeadAds([])
    worker.use(
      getSiteAdAudiencesListOfConnectionMockHandler([adAudience(1, 'VIP customers', state)]),
    )

    const { screen } = await openStore(leadAds.providerId)
    await screen
      .getByRole('table', { name: 'Ad audiences' })
      .getByRole('button', { name: status, exact: true })
      .click()

    await expect.element(screen.getByText(says)).toBeVisible()
    await expectAccessible()
  },
)

test('an account with no Ad audience says that one is turned on at a Segment', async () => {
  serveLeadAds([])

  const { screen } = await openStore(leadAds.providerId)

  await expect.element(screen.getByText('An ad audience is turned on at a segment')).toBeVisible()
  await expect
    .element(screen.getByRole('link', { name: 'Open segments' }))
    .toHaveAttribute('href', '/workspaces/101/segments')
})

test('an account whose Provider has no role yet has its page, its check and its authorization', async () => {
  const { dataSource: _dataSource, ...noRole } = SHOPIFY_SETUP_PROVIDER
  worker.use(
    getSiteConnectionsCatalogMockHandler([
      { ...noRole, providerId: 'example-database', displayName: 'Example Database' },
    ]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsGetMockHandler({ ...leadAccount, providerId: 'example-database' }),
  )

  const { screen } = await openStore('example-database')

  await expect.element(screen.getByRole('heading', { name: 'Brand account' })).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Reauthorize' })).toBeVisible()
  await openStoreActions(screen)
  await expect.element(screen.getByRole('menuitem', { name: 'Test connection' })).toBeVisible()
  await expectAccessible()
})

// The account of a service this Instance no longer runs, with `services` what the Workspace still has
// connected once the account is deleted.
function serveRetired(services: SiteDataSourceSummary[] = []) {
  worker.use(
    getSiteConnectionsCatalogMockHandler([]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteIntegrationsListMockHandler([]),
    getSiteDataSourcesListMockHandler(services),
    getSiteConnectionsGetMockHandler({ ...leadAccount, providerId: 'retired-service' }),
    getSiteConnectionsDependenciesMockHandler({
      senders: [],
      topicSubscriptions: false,
      adAudiences: false,
      discardedDeliveries: 0,
      deleteBlockedBy: null,
    }),
    getSiteConnectionsDeleteMockHandler(),
    getSiteAdSpendReadingsGetMockHandler({ reading: null }),
  )
}

const retiredService: SiteDataSourceSummary = {
  providerId: 'retired-service',
  uses: [],
  connectionCount: 1,
  enabledCount: 1,
  attentionCount: 0,
  needsSetupCount: 0,
  disabled: false,
  lastActivityAt: null,
  canViewLiveEvents: false,
  connectionActivity: [{ connectionId: testId(46), lastActivityAt: null }],
}

test.each([
  {
    name: 'the last account leaves for the integrations',
    services: [],
    path: '/workspaces/101/settings/integrations',
  },
  {
    name: 'one of two accounts leaves for the service',
    services: [retiredService],
    path: '/workspaces/101/settings/integrations/retired-service',
  },
])(
  'an account whose Provider is no longer listed can be deleted: $name',
  async ({ services, path }) => {
    serveRetired(services)

    const { screen, router } = await openStore('retired-service')

    await expect.element(screen.getByRole('heading', { name: 'Brand account' })).toBeVisible()
    await expect.element(screen.getByRole('link', { name: 'retired-service' })).toBeVisible()
    await expect
      .element(screen.getByRole('heading', { name: 'Ad audiences' }))
      .not.toBeInTheDocument()
    await expectAccessible()
    await openStoreActions(screen)
    await screen.getByRole('menuitem', { name: 'Review uses' }).click()
    await screen
      .getByRole('dialog', { name: 'Review uses' })
      .getByRole('button', { name: /^Delete/ })
      .click()
    await screen
      .getByRole('dialog', { name: 'Delete connection' })
      .getByRole('button', { name: 'Delete', exact: true })
      .click()

    await expect.poll(() => router.state.location.pathname).toBe(path)
  },
)

test('an account whose Provider is no longer listed shows the Ad audiences that keep it', async () => {
  serveRetired([retiredService])
  worker.use(getSiteAdAudiencesListOfConnectionMockHandler([adAudience(1, 'VIP customers')]))

  const { screen } = await openStore('retired-service')

  await expect.element(screen.getByRole('heading', { name: 'Ad audiences' })).toBeVisible()
  await expect
    .element(screen.getByRole('link', { name: 'VIP customers', exact: true }))
    .toHaveAttribute('href', `/workspaces/101/segments/${testId(1)}?tab=ads`)
})

test('an account whose Provider is no longer listed keeps its reading of ad spend in reach', async () => {
  serveRetired([retiredService])
  worker.use(
    getSiteAdSpendReadingsGetMockHandler({
      reading: { state: 'paused', lastReadAt: null, nextReadAt: null, error: null, overlap: [] },
    }),
    getSiteAdSpendReadingsListSyncRunsMockHandler(page([])),
    getSiteWorkspacesListMockHandler([
      workspace({ permissions: ['integrations:manage', 'ad_spend:manage'] }),
    ]),
  )

  const { screen } = await openStore('retired-service')

  await expect.element(screen.getByRole('heading', { name: 'Ad spend', exact: true })).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Turn off' })).toBeVisible()
  await openStoreActions(screen)
  await screen.getByRole('menuitem', { name: 'Review uses' }).click()
  const uses = screen.getByRole('dialog', { name: 'Review uses' })
  await expect.element(uses.getByRole('listitem')).toHaveTextContent('Ad spend')
})

test('an account is not called unused, nor deleted, while its reading of ad spend is unknown', async () => {
  serveRetired([retiredService])
  worker.use(
    http.get(getSiteAdSpendReadingsGetUrl(':workspaceId', ':connectionId'), () => siteRefusal(500)),
  )

  const { screen } = await openStore('retired-service')
  await openStoreActions(screen)
  await screen.getByRole('menuitem', { name: 'Review uses' }).click()

  const uses = screen.getByRole('dialog', { name: 'Review uses' })
  await expect.element(uses.getByRole('alert')).toBeVisible()
  await expect.element(uses.getByRole('button', { name: /^Delete/ })).not.toBeInTheDocument()
})

test('an account whose Provider sends is not found among the integrations', async () => {
  serveLeadAds(['integrations:manage'])
  worker.use(getSiteConnectionsCatalogMockHandler([{ ...leadAds, sends: true }]))

  const { screen } = await openStore(leadAds.providerId)

  await expect.element(screen.getByRole('heading', { name: 'Page not found' })).toBeVisible()
})

test('an account with a sender is not found among the integrations when its Provider is no longer listed', async () => {
  serveRetired()
  worker.use(
    getSiteIntegrationsListMockHandler([
      emailIntegration(testId(1), 'Newsletter', {
        config: genericEmailConfig(leadAccount.id, 'news@example.com'),
      }),
    ]),
  )

  const { screen } = await openStore('retired-service')

  await expect.element(screen.getByRole('heading', { name: 'Page not found' })).toBeVisible()
})

test('a Connection of another service is not found under this one', async () => {
  serveLeadAds(['integrations:manage'])

  const { screen } = await openStore('another-service')

  await expect.element(screen.getByRole('heading', { name: 'Page not found' })).toBeVisible()
})

test("a store that needs attention names each of its troubles in the status's details", async () => {
  const troubled: ConnectionDetails = {
    ...store,
    status: 'needs_attention',
    troubles: ['unsettledDelivery', 'notOffered'],
  }
  worker.use(
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteConnectionsListTopicSubscriptionsMockHandler([activeOrderTopic]),
    getSiteWorkspacesListMockHandler([workspace({ role: 'member' })]),
    getSiteConnectionsListMockHandler([troubled]),
    getSiteConnectionsGetMockHandler(troubled),
  )

  const { screen } = await openStore()
  await screen.getByRole('button', { name: 'Needs attention' }).click()
  await expect.element(screen.getByText('An event delivery needs settling.')).toBeVisible()
  await expect
    .element(screen.getByText('The service no longer offers a subscription or import.'))
    .toBeVisible()
})

test('the head of an open page follows the Warehouse feed that stops', async () => {
  const reports = siteProvider({
    providerId: 'example-warehouse',
    capabilities: ['warehouseFeed'],
    sends: false,
    takesConnections: true,
  })
  let current: ConnectionDetails = { ...store, providerId: reports.providerId }
  worker.use(
    getSiteConnectionsCatalogMockHandler([reports]),
    getSiteWorkspacesListMockHandler([workspace({ role: 'member' })]),
    getSiteConnectionsListMockHandler(() => [current]),
    getSiteConnectionsGetMockHandler(() => current),
    getSiteWarehouseFeedsGetMockHandler({
      feed: { state: 'running', loading: false, interval: '6h', tables: [] },
    }),
  )
  vi.useFakeTimers({
    toFake: ['setInterval', 'clearInterval', 'setTimeout', 'clearTimeout', 'Date'],
  })
  try {
    const { screen } = await openStore(reports.providerId)
    await expect.element(screen.getByText('OK', { exact: true })).toBeVisible()

    current = { ...current, status: 'needs_attention', troubles: ['warehouseFeed'] }
    await vi.advanceTimersByTimeAsync(10_000)
    await screen.getByRole('button', { name: 'Needs attention' }).click()
    await expect
      .element(screen.getByText('The Warehouse feed has stopped or keeps failing.'))
      .toBeVisible()
  } finally {
    vi.useRealTimers()
  }
})

test('a Member can read store authorization and callback verification rules', async () => {
  worker.use(
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteConnectionsListTopicSubscriptionsMockHandler([activeOrderTopic]),
    getSiteWorkspacesListMockHandler([workspace({ role: 'member' })]),
    getSiteConnectionsListMockHandler([store]),
    getSiteConnectionsGetMockHandler(store),
  )

  const { screen } = await openStore()
  await expect.element(screen.getByRole('heading', { name: 'Authentication' })).toBeVisible()
  await expect.element(screen.getByText('Account example-store.myshopify.com')).toBeVisible()
  await expect.element(screen.getByText('read_orders', { exact: true })).toBeVisible()
  await expect.element(screen.getByText(/Sphericon verifies callbacks from Shopify/)).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Reauthorize' })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Subscribe' })).not.toBeInTheDocument()
  await expectAccessible()
})

test('starts live order delivery independently and resumes a failed historical import', async () => {
  let subscription = inactiveOrderTopic
  let run = orderRun('failed', 12)
  worker.use(
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler([store]),
    getSiteConnectionsGetMockHandler(store),
    http.post(
      getSiteConnectionsCheckUrl(':workspaceId', ':connectionId'),
      inTurn(
        () =>
          HttpResponse.json({
            access: 'available',
            permissions: [],
            warnings: [],
            features: [
              {
                capability: 'deliveryCallbacks',
                availability: 'unavailable',
                issue: 'permissionDenied',
              },
            ],
          }),
        () =>
          HttpResponse.json({
            access: 'available',
            permissions: [],
            warnings: [],
            features: [{ capability: 'deliveryCallbacks', availability: 'available' }],
          }),
      ),
    ),
    getSiteConnectionsListTopicSubscriptionsMockHandler(() => [subscription]),
    http.put(
      getSiteConnectionsPutTopicSubscriptionUrl(':workspaceId', ':connectionId', ':topicId'),
      () => {
        subscription = activeOrderTopic
        return HttpResponse.json(subscription)
      },
    ),
    getSiteConnectionsListBusinessEventDeliveriesMockHandler(page([])),
    getSiteStreamImportsGetMockHandler(() => run),
    getSiteStreamImportsResumeMockHandler(() => {
      run = orderRun('complete', 16)
      return run
    }),
  )

  const { screen } = await openStore()
  await expect.element(screen.getByRole('heading', { name: 'Test store' })).toBeVisible()
  await expect.element(screen.getByRole('heading', { name: 'Authentication' })).toBeVisible()
  await expect.element(screen.getByText('read_orders', { exact: true })).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Reauthorize' })).toBeVisible()
  await openStoreActions(screen)
  await screen.getByRole('menuitem', { name: 'Test connection' }).click()
  const check = screen.getByRole('dialog', { name: 'Test connection' })
  await expect.element(check.getByText('Unavailable')).toBeVisible()
  await check.getByRole('button', { name: 'Test again' }).click()
  await expect.element(check.getByText('Unavailable')).not.toBeInTheDocument()
  await userEvent.keyboard('{Escape}')
  await screen.getByRole('button', { name: 'Subscribe' }).click()
  await expect.element(screen.getByText('Subscribed')).toBeVisible()
  await screen.getByRole('button', { name: 'Orders', exact: true }).click()
  await expect.element(screen.getByText('12 orders processed.')).toBeVisible()

  await screen.getByRole('button', { name: 'Resume import' }).click()
  await expect.element(screen.getByText('Import complete')).toBeVisible()
  await expect.element(screen.getByText('16 orders processed.')).toBeVisible()
  await expectAccessible()
  await userEvent.keyboard('{Escape}')
  await expect.element(screen.getByText('Subscribed')).toBeVisible()
  await expectAccessible()
})

test("a Member sees how far a store's import is and cannot drive it", async () => {
  worker.use(
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteWorkspacesListMockHandler([workspace({ role: 'member' })]),
    getSiteConnectionsListMockHandler([store]),
    getSiteConnectionsGetMockHandler(store),
    getSiteStreamImportsGetMockHandler(orderRun('running', 12)),
  )

  const { screen } = await openStore()
  await screen.getByRole('button', { name: 'Orders', exact: true }).click()
  const dialog = screen.getByRole('dialog', { name: 'Orders' })
  await expect.element(dialog.getByText('12 orders processed.')).toBeVisible()
  await expect.element(dialog.getByRole('button', { name: 'Pause import' })).not.toBeInTheDocument()
  await expectAccessible()
})

function orderRun(state: StreamImport['state'], processed: number): StreamImport {
  return {
    state,
    syncMode: 'backfill',
    parameters: {},
    mode: 'disabled',
    fields: [],
    progress: { created: 0, updated: 0, skipped: 0, processed },
  }
}

const runningFeed: SiteWarehouseFeedSettings = {
  state: 'running',
  loading: false,
  interval: '3h',
  tables: [],
}

test('reviews all affected store and sending uses before pausing the account', async () => {
  let record = store
  worker.use(
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteConnectionsListTopicSubscriptionsMockHandler([activeOrderTopic]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler(() => [record]),
    getSiteConnectionsGetMockHandler(() => record),
    getSiteConnectionsListBusinessEventDeliveriesMockHandler(page([])),
    getSiteConnectionsDependenciesMockHandler({
      topicSubscriptions: true,
      adAudiences: false,
      discardedDeliveries: 0,
      deleteBlockedBy: 'topicSubscriptions',
      senders: [
        { id: testId(58), name: 'Primary sender' },
        { id: testId(59), name: 'Secondary sender' },
      ],
    }),
    http.post<{ workspaceId: string; connectionId: string }>(
      getSiteConnectionsPauseUrl(':workspaceId', ':connectionId'),
      () => {
        record = { ...record, paused: true }
        return HttpResponse.json(record)
      },
    ),
  )

  const { screen } = await openStore()
  await expect.element(screen.getByText('No verified deliveries yet.')).toBeVisible()
  await openStoreActions(screen)
  await screen.getByRole('menuitem', { name: 'Pause all uses' }).click()
  const impact = screen.getByRole('dialog', { name: 'Pause all uses' })
  await expect.element(impact.getByText('Order and customer imports')).toBeVisible()
  await expect.element(impact.getByText('Event subscriptions')).toBeVisible()
  await expect.element(impact.getByText('Primary sender')).toBeVisible()
  await expect.element(impact.getByText('Secondary sender')).toBeVisible()
  await expectAccessible()
  await impact.getByRole('button', { name: 'Cancel' }).click()
  await expect.element(screen.getByRole('button', { name: 'Remove subscription' })).toBeVisible()
  await openStoreActions(screen)
  await screen.getByRole('menuitem', { name: 'Pause all uses' }).click()
  await impact.getByRole('button', { name: 'Pause all uses' }).click()
  await expect.element(screen.getByText('No verified deliveries yet.')).toBeVisible()
  await openStoreActions(screen)
  await expect.element(screen.getByRole('menuitem', { name: 'Resume uses' })).toBeVisible()
})

test.for([
  { name: 'a feed that is on, beside an import', feed: runningFeed, listed: ['Warehouse feed'] },
  { name: 'an import alone', feed: null, listed: [] },
])('a database names what uses it before a pause: $name', async ({ feed, listed }) => {
  const reports = siteProvider({
    providerId: 'example-database',
    displayName: 'Example Database',
    capabilities: ['warehouseFeed'],
    ...(SHOPIFY_SETUP_PROVIDER.dataSource && { dataSource: SHOPIFY_SETUP_PROVIDER.dataSource }),
    sends: false,
    takesConnections: true,
  })
  const account = { ...store, providerId: reports.providerId }
  worker.use(
    getSiteConnectionsCatalogMockHandler([reports]),
    getSiteConnectionsListTopicSubscriptionsMockHandler([]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler([account]),
    getSiteConnectionsGetMockHandler(account),
    getSiteConnectionsListBusinessEventDeliveriesMockHandler(page([])),
    getSiteWarehouseFeedsGetMockHandler({ feed }),
    getSiteConnectionsDependenciesMockHandler({
      topicSubscriptions: false,
      adAudiences: false,
      discardedDeliveries: 0,
      deleteBlockedBy: null,
      senders: [],
    }),
  )

  const { screen } = await openStore(reports.providerId)
  await openStoreActions(screen)
  await screen.getByRole('menuitem', { name: 'Pause all uses' }).click()
  const impact = screen.getByRole('dialog', { name: 'Pause all uses' })
  await expect.element(impact.getByText('Order and customer imports')).toBeVisible()
  await idle()
  const uses = impact.getByRole('listitem').elements()
  expect(uses.map((use) => use.textContent)).toEqual(['Order and customer imports', ...listed])
})

test('offers to reauthorize the same store when the connection check reports a missing grant', async () => {
  const requests: unknown[] = []
  worker.use(
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteConnectionsListTopicSubscriptionsMockHandler([activeOrderTopic]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler([store]),
    getSiteConnectionsGetMockHandler(store),
    getSiteConnectionsListBusinessEventDeliveriesMockHandler(page([])),
    getSiteConnectionsCheckMockHandler({
      access: 'available',
      features: [],
      warnings: [],
      permissions: [
        { permission: 'read_customers', availability: 'available' },
        { permission: 'read_orders', availability: 'unavailable' },
      ],
    }),
    http.post<{ workspaceId: string }, SiteStartConnectionOAuthInput>(
      getSiteConnectionsCreateOAuthAttemptUrl(':workspaceId'),
      async ({ request }) => {
        requests.push(await request.json())
        return siteRefusal(503, { fields: {}, form: 'Reauthorize request stopped for this test' })
      },
    ),
  )
  const { screen } = await openStore()
  await expect.element(screen.getByText('No verified deliveries yet.')).toBeVisible()
  await openStoreActions(screen)
  await screen.getByRole('menuitem', { name: 'Test connection' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Test connection' })
  await expect.element(dialog.getByText(/requests a fixed set of permissions/)).toBeVisible()
  await dialog.getByRole('button', { name: 'Reauthorize' }).click()
  await expect
    .poll(() => requests)
    .toEqual([{ providerId: 'shopify', connectionId: store.id, name: '' }])
})

test('a store the catalog declares by capabilities and setup gets the same screens under any provider id', async () => {
  const example = { ...store, providerId: 'example-shop' }
  worker.use(
    getSiteConnectionsCatalogMockHandler([
      {
        ...SHOPIFY_SETUP_PROVIDER,
        providerId: 'example-shop',
        displayName: 'Example Shop',
        canAuthorizeAccount: true,
        accountSchema: JSON.stringify({
          type: 'object',
          required: ['store'],
          properties: { store: { type: 'string', description: 'Enter your account slug.' } },
        }),
      },
    ]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler([example]),
    getSiteConnectionsGetMockHandler(example),
    getSiteStreamImportsGetMockHandler(orderRun('idle', 0)),
    getSiteConnectionsListTopicSubscriptionsMockHandler([inactiveOrderTopic]),
    getSiteConnectionsListBusinessEventDeliveriesMockHandler(page([])),
  )

  const { screen } = await openStore(example.providerId)
  await expect
    .element(screen.getByText(/Sphericon verifies callbacks from Example Shop/))
    .toBeVisible()
  await screen.getByRole('button', { name: 'Orders', exact: true }).click()
  await expect
    .element(
      screen
        .getByRole('dialog', { name: 'Orders' })
        .getByText(
          'Import paid orders available to this connection without triggering Automations.',
        ),
    )
    .toBeVisible()
  await userEvent.keyboard('{Escape}')
  await expect.element(screen.getByRole('button', { name: 'Subscribe' })).toBeVisible()
  await openStoreActions(screen)
  await expect.element(screen.getByRole('menuitem', { name: 'Revoke authorization' })).toBeVisible()
})

test('a store whose setup is not OAuth offers no revoke and no callback verification copy', async () => {
  worker.use(
    getSiteConnectionsCatalogMockHandler([
      {
        ...SHOPIFY_SETUP_PROVIDER,
        dataSource: { ...SHOPIFY_DATA_SOURCE, subscriptionTopics: [] },
        setup: 'accountSchema',
      },
    ]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler([store]),
    getSiteConnectionsGetMockHandler(store),
  )

  const { screen } = await openStore()
  await expect.element(screen.getByRole('heading', { name: 'Data sync' })).toBeVisible()
  await expect.element(screen.getByText(/Sphericon verifies callbacks/)).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Subscribe' })).not.toBeInTheDocument()
  await openStoreActions(screen)
  await expect
    .element(screen.getByRole('menuitem', { name: 'Revoke authorization' }))
    .not.toBeInTheDocument()
})

test('a store whose settings the Workspace may not change still offers the check', async () => {
  const { oauthMetadata: _oauthMetadata, ...base } = store
  const held: ConnectionDetails = { ...base, managed: true, canChangeAuthorization: false }
  worker.use(
    getSiteConnectionsCatalogMockHandler([
      {
        ...SHOPIFY_SETUP_PROVIDER,
        dataSource: { ...SHOPIFY_DATA_SOURCE, subscriptionTopics: [] },
        setup: 'accountSchema',
      },
    ]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler([held]),
    getSiteConnectionsGetMockHandler(held),
  )

  const { screen } = await openStore()
  await openStoreActions(screen)
  await expect.element(screen.getByRole('menuitem', { name: 'Test connection' })).toBeVisible()
  await expect
    .element(screen.getByRole('heading', { name: 'Authentication' }))
    .not.toBeInTheDocument()
})

test('a Member who manages Connections inspects operation outcomes and recovers a delivery', async () => {
  const settled: string[] = []
  worker.use(
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteConnectionsListTopicSubscriptionsMockHandler([activeOrderTopic]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler([store]),
    getSiteConnectionsGetMockHandler(store),
    getSiteConnectionsListBusinessEventDeliveriesMockHandler({
      items: [
        {
          id: testId(57),
          kind: 'order.paid',
          outcome: 'failed',
          operations: [
            {
              kind: 'identify',
              outcome: 'accepted',
              leftOut: [
                BusinessOperationLeftOut.phone,
                BusinessOperationLeftOut.birthday,
                BusinessOperationLeftOut.firstName,
              ],
            },
            { kind: 'other', outcome: 'ignored' },
            { kind: 'track', outcome: 'refused' },
            { kind: 'track', outcome: 'failed' },
          ],
          receivedAt: '2026-12-17T11:00:00Z',
        },
        {
          id: testId(56),
          kind: 'order.paid',
          outcome: 'conflict',
          receivedAt: '2026-12-17T10:00:00Z',
        },
        {
          id: testId(55),
          kind: 'order.paid',
          outcome: 'conflict',
          receivedAt: '2026-12-17T09:00:00Z',
          acknowledgedAt: '2026-12-17T09:30:00Z',
        },
      ],
      page: 1,
      pageSize: 25,
      totalItems: 3,
      totalPages: 1,
    }),
    http.post<{ workspaceId: string; businessEventDeliveryId: string }>(
      getSiteConnectionsRetryBusinessEventDeliveryUrl(':workspaceId', ':businessEventDeliveryId'),
      ({ params }) => {
        settled.push(`retry ${params.businessEventDeliveryId}`)
        return new HttpResponse(null, { status: 204 })
      },
    ),
    http.post<{ workspaceId: string; businessEventDeliveryId: string }>(
      getSiteConnectionsDiscardBusinessEventDeliveryUrl(':workspaceId', ':businessEventDeliveryId'),
      ({ params }) => {
        settled.push(`discard ${params.businessEventDeliveryId}`)
        return new HttpResponse(null, { status: 204 })
      },
    ),
    http.post<{ workspaceId: string; businessEventDeliveryId: string }>(
      getSiteConnectionsAcknowledgeBusinessEventDeliveryUrl(
        ':workspaceId',
        ':businessEventDeliveryId',
      ),
      ({ params }) => {
        settled.push(`acknowledge ${params.businessEventDeliveryId}`)
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )

  const { screen } = await openStore()
  await expect.element(screen.getByRole('button', { name: 'Acknowledge' })).toBeVisible()
  await expectAccessible()
  // A discard asks first: cancelling keeps the delivery, confirming drops it.
  const failed = screen.getByRole('row', { name: /Processing retries exhausted/ })
  const identify = failed.getByRole('listitem').filter({ hasText: 'Identify · Accepted' })
  await expect
    .element(identify.getByText('Left out: Phone, Birthday, and First name'))
    .toBeVisible()
  await expect.element(failed.getByText('Other operation · Ignored')).toBeVisible()
  await expect.element(failed.getByText('Track · Refused')).toBeVisible()
  await expect.element(failed.getByText('Track · Failed')).toBeVisible()
  await failed.getByRole('button', { name: 'Retry' }).click()
  await expect.poll(() => settled).toEqual([`retry ${testId(57)}`])
  await failed.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Discard' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Cancel' }).click()
  await screen.getByRole('button', { name: 'Acknowledge' }).click()
  await expect.poll(() => settled).toEqual([`retry ${testId(57)}`, `acknowledge ${testId(56)}`])
  await failed.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Discard' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Discard' }).click()
  await expect
    .poll(() => settled)
    .toEqual([`retry ${testId(57)}`, `acknowledge ${testId(56)}`, `discard ${testId(57)}`])
})

test('a Member without the right to manage Connections sees no delivery to settle', async () => {
  worker.use(
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteConnectionsListTopicSubscriptionsMockHandler([activeOrderTopic]),
    getSiteWorkspacesListMockHandler([workspace({ role: 'member' })]),
    getSiteConnectionsListMockHandler([store]),
    getSiteConnectionsGetMockHandler(store),
    getSiteConnectionsListBusinessEventDeliveriesMockHandler({
      items: [
        {
          id: testId(57),
          kind: 'order.paid',
          outcome: 'failed',
          receivedAt: '2026-12-17T11:00:00Z',
        },
        {
          id: testId(56),
          kind: 'order.paid',
          outcome: 'conflict',
          receivedAt: '2026-12-17T10:00:00Z',
        },
      ],
      page: 1,
      pageSize: 25,
      totalItems: 2,
      totalPages: 1,
    }),
  )

  const { screen } = await openStore()
  await expect.element(screen.getByRole('heading', { name: 'Authentication' })).toBeVisible()
  await expect.element(screen.getByText('Processing retries exhausted')).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Acknowledge' })).not.toBeInTheDocument()
})

test('configures and copies the receiving address for a manual callback source', async () => {
  const provider: SiteProviderCatalogEntry = {
    ...SHOPIFY_SETUP_PROVIDER,
    providerId: 'example-direct-feed',
    displayName: 'Example direct feed',
    setup: 'accountSchema',
    accountSchema: '',
    canAuthorizeAccount: false,
    capabilities: [],
    dataSource: {
      receiveEvents: {
        mode: 'direct',
        accountConsentForms: false,
        consentForms: [
          {
            id: 'ticket-form',
            displayName: 'Ticket form',
            questions: [{ id: 'required', wording: 'I agree to receive updates', required: true }],
          },
        ],
        settingsSchema: JSON.stringify({
          type: 'object',
          additionalProperties: false,
          properties: { token: { type: 'string', title: 'Verification token', writeOnly: true } },
          required: ['token'],
        }),
      },
      subscriptionTopics: [],
      importStreams: [],
    },
  }
  const { oauthMetadata: _oauthMetadata, ...baseConnection } = store
  const connection: ConnectionDetails = {
    ...baseConnection,
    name: 'Manual callback',
    canChangeAuthorization: false,
    canCheck: false,
    providerId: provider.providerId,
  }
  const address = 'https://app.example.com/hooks/connections/manual-callback-address'
  let reception: SiteReception = {
    address,
    configured: false,
    settings: {},
    consentQuestions: {},
  }
  worker.use(
    getSiteConnectionsCatalogMockHandler([provider]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler([connection]),
    getSiteConnectionsGetMockHandler(connection),
    getSiteConnectionsGetReceptionMockHandler(() => reception),
    getSiteConnectionsPutReceptionMockHandler(async ({ request }) => {
      expect(await request.json()).toEqual({
        settings: { token: 'verification-test-value' },
        consentQuestions: { 'ticket-form': 'required' },
      })
      reception = {
        address,
        configured: true,
        settings: {},
        consentQuestions: { 'ticket-form': 'required' },
      }
      return reception
    }),
    getSiteConnectionsListBusinessEventDeliveriesMockHandler(page([])),
  )

  const { screen } = await openStore(provider.providerId)
  await expect
    .element(screen.getByRole('heading', { name: 'Authentication' }))
    .not.toBeInTheDocument()
  const hint =
    'Create a webhook at the service with this address, then enter its signing secret in the callback verification settings'
  await expect.element(screen.getByLabelText('Receiving address')).toHaveValue(address)
  await expect.element(screen.getByRole('button', { name: 'Copy Receiving address' })).toBeVisible()
  await expect.element(screen.getByText(hint)).toBeVisible()
  await screen.getByRole('button', { name: 'Edit callback verification settings' }).click()
  await screen.getByLabelText(/Verification token/).fill('verification-test-value')
  await screen.getByRole('combobox', { name: 'Marketing consent question for Ticket form' }).click()
  await screen.getByRole('option', { name: 'I agree to receive updates' }).click()
  await expect
    .element(screen.getByText('This question is required. Its answers cannot record consent.'))
    .toBeVisible()
  await expectAccessible()
  await screen
    .getByRole('dialog', { name: 'Direct callbacks' })
    .getByRole('button', { name: 'Save', exact: true })
    .click()
  await expect.element(screen.getByText(hint)).not.toBeInTheDocument()
  await expect.element(screen.getByLabelText('Receiving address')).toHaveValue(address)
  await screen.getByRole('button', { name: 'Copy Receiving address' }).click()
  await expect.element(screen.getByText('No verified deliveries yet.')).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Subscribe' })).not.toBeInTheDocument()
})

function leadFormsProvider(): SiteProviderCatalogEntry {
  return {
    ...SHOPIFY_SETUP_PROVIDER,
    providerId: 'example-lead-forms',
    displayName: 'Example lead forms',
    setup: 'accountSchema',
    accountSchema: '',
    canAuthorizeAccount: false,
    capabilities: [],
    dataSource: {
      receiveEvents: {
        mode: 'direct',
        accountConsentForms: true,
        settingsSchema: JSON.stringify({
          type: 'object',
          additionalProperties: false,
          properties: {
            appId: { type: 'string', title: 'App ID' },
            token: { type: 'string', title: 'Verification token', writeOnly: true },
          },
          required: ['appId', 'token'],
        }),
      },
      subscriptionTopics: [],
      importStreams: [],
    },
  }
}

// openLeadForms opens the verification settings of a saved Connection whose forms are the account's.
async function openLeadForms(reception: Partial<SiteReception> = {}) {
  const provider = leadFormsProvider()
  const { oauthMetadata: _oauthMetadata, ...base } = store
  const connection: ConnectionDetails = {
    ...base,
    canChangeAuthorization: false,
    providerId: provider.providerId,
  }
  worker.use(
    getSiteConnectionsCatalogMockHandler([provider]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler([connection]),
    getSiteConnectionsGetMockHandler(connection),
    getSiteConnectionsGetReceptionMockHandler({
      address: 'https://app.example.com/hooks/connections/lead-forms',
      configured: true,
      settings: { appId: '42' },
      consentQuestions: {},
      ...reception,
    }),
    getSiteConnectionsListBusinessEventDeliveriesMockHandler(page([])),
  )
  const { screen } = await openStore(provider.providerId)
  await screen.getByRole('button', { name: 'Edit callback verification settings' }).click()
  return screen
}

test('picks the consent question of an account form without typing the secret again', async () => {
  let saved: unknown
  worker.use(
    getSiteConnectionsListConsentFormsMockHandler({
      forms: [
        {
          id: 'spring',
          displayName: 'Spring webinar',
          questions: [{ id: 'news', wording: 'Send me product news', required: false }],
        },
      ],
      incomplete: true,
    }),
    getSiteConnectionsPutReceptionMockHandler(async ({ request }) => {
      saved = await request.json()
      return { address: null, configured: true, settings: {}, consentQuestions: { spring: 'news' } }
    }),
  )

  const screen = await openLeadForms()
  await expect
    .element(screen.getByText('The account has more forms than are listed here.'))
    .toBeVisible()
  await screen
    .getByRole('combobox', { name: 'Marketing consent question for Spring webinar' })
    .click()
  await screen.getByRole('option', { name: 'Send me product news' }).click()
  await expectAccessible()
  await screen
    .getByRole('dialog', { name: 'Direct callbacks' })
    .getByRole('button', { name: 'Save', exact: true })
    .click()
  await expect
    .poll(() => saved)
    .toEqual({ settings: { appId: '42' }, consentQuestions: { spring: 'news' } })
})

test('shows a saved question that is no longer listed and takes it back', async () => {
  let saved: unknown
  worker.use(
    getSiteConnectionsListConsentFormsMockHandler({ forms: [], incomplete: false }),
    getSiteConnectionsPutReceptionMockHandler(async ({ request }) => {
      saved = await request.json()
      return { address: null, configured: true, settings: {}, consentQuestions: {} }
    }),
  )

  const screen = await openLeadForms({ consentQuestions: { archived: 'news' } })
  await expect
    .element(screen.getByRole('combobox', { name: 'Marketing consent question for archived' }))
    .toHaveValue('Saved question, not in the list now')
  await screen.getByRole('button', { name: 'Clear', includeHidden: true }).click()
  await expect.element(screen.getByText('No form has a consent question')).toBeVisible()
  await screen
    .getByRole('dialog', { name: 'Direct callbacks' })
    .getByRole('button', { name: 'Save', exact: true })
    .click()
  await expect.poll(() => saved).toEqual({ settings: { appId: '42' }, consentQuestions: {} })
})

test('keeps the verification settings when the account forms cannot be read', async () => {
  worker.use(
    http.get(getSiteConnectionsListConsentFormsUrl(':workspaceId', ':connectionId'), () =>
      siteRefusal(503),
    ),
  )

  const screen = await openLeadForms()
  await expect.element(screen.getByText('Could not load the forms')).toBeVisible()
  await expect.element(screen.getByLabelText(/Verification token/)).toBeVisible()
})

test('renders subscription settings and recovers from a failed topic change', async () => {
  const parametersSchema = JSON.stringify({
    type: 'object',
    additionalProperties: false,
    properties: { queue: { type: 'string', title: 'Queue' } },
    required: ['queue'],
  })
  const provider: SiteProviderCatalogEntry = {
    ...SHOPIFY_SETUP_PROVIDER,
    providerId: 'example-helpdesk',
    displayName: 'Example Helpdesk',
    setup: 'accountSchema',
    capabilities: [],
    dataSource: {
      receiveEvents: { mode: 'direct', accountConsentForms: false, settingsSchema: '' },
      subscriptionTopics: [{ id: 'ticket-closed', displayName: 'Ticket closed', parametersSchema }],
      importStreams: [
        {
          id: 'closures',
          displayName: 'Ticket closures',
          reader: 'events',
          syncModes: ['backfill'],
          parametersSchema: '',
        },
      ],
    },
  }
  const { oauthMetadata: _oauthMetadata, ...base } = store
  const connection = { ...base, providerId: provider.providerId }
  let subscription: SiteTopicSubscription = {
    id: 'ticket-closed',
    displayName: 'Ticket closed',
    parametersSchema,
    parameters: {},
    state: 'inactive',
    active: false,
    desiredActive: false,
    canActivate: true,
    canRemove: false,
    offered: true,
  }
  const updated: SiteTopicSubscription = {
    ...subscription,
    parameters: { queue: 'Customer support' },
    state: 'active',
    active: true,
    desiredActive: true,
    canRemove: true,
    offered: true,
  }
  const nextResponse = inTurn<SiteTopicSubscription>(
    () => ({ ...updated, state: 'failed', active: false, issue: 'temporarilyUnavailable' }),
    () => updated,
  )
  worker.use(
    getSiteConnectionsCatalogMockHandler([provider]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler([connection]),
    getSiteConnectionsGetMockHandler(connection),
    getSiteConnectionsListTopicSubscriptionsMockHandler(() => [subscription]),
    getSiteConnectionsPutTopicSubscriptionMockHandler(async ({ request }) => {
      expect(await request.json()).toEqual({
        active: true,
        parameters: { queue: 'Customer support' },
      })
      subscription = nextResponse()
      return subscription
    }),
    getSiteConnectionsListBusinessEventDeliveriesMockHandler(page([])),
  )
  const { screen } = await openStore(provider.providerId)
  await expect.element(screen.getByRole('heading', { name: 'Ticket closed' })).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Ticket closures' })).toBeVisible()
  await expectAccessible()
  await screen.getByRole('button', { name: 'Subscribe', exact: true }).click()
  const dialog = screen.getByRole('dialog', { name: 'Ticket closed' })
  await dialog.getByLabelText(/Queue/).fill('Customer support')
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Save', exact: true }).click()
  await expect.element(screen.getByText('Subscription change failed')).toBeVisible()
  await screen.getByRole('button', { name: 'Retry subscription change' }).click()
  await expect.element(dialog.getByLabelText(/Queue/)).toHaveValue('Customer support')
  await dialog.getByRole('button', { name: 'Save', exact: true }).click()
  await expect.element(screen.getByText('Subscribed', { exact: true })).toBeVisible()
  await expect
    .element(screen.getByRole('heading', { name: 'Order import' }))
    .not.toBeInTheDocument()
})

// One page of a store's deliveries, of 26 deliveries at 25 a page.
const eventsPage = (number: number, kind: string) => () =>
  HttpResponse.json({
    items: [
      { id: testId(60 - number), kind, outcome: 'applied', receivedAt: '2026-12-17T10:00:00Z' },
    ],
    page: number,
    pageSize: 25,
    totalItems: 26,
    totalPages: 2,
  })

test("pages a store's deliveries by number, the page in the URL, with the total", async () => {
  const asked: (string | null)[][] = []
  const answers = new Map<string | null, () => Response>([
    ['1', eventsPage(1, 'order.paid')],
    ['2', eventsPage(2, 'order.refunded')],
  ])
  worker.use(
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler([store]),
    getSiteConnectionsGetMockHandler(store),
    getSiteConnectionsListTopicSubscriptionsMockHandler([activeOrderTopic]),
    http.get<{ workspaceId: string; connectionId: string }>(
      getSiteConnectionsListBusinessEventDeliveriesUrl(':workspaceId', ':connectionId'),
      ({ request }) => {
        const query = new URL(request.url).searchParams
        asked.push([query.get('page'), query.get('pageSize')])
        return answerOf(answers, query.get('page'))()
      },
    ),
  )

  const { screen, router } = await openStore()
  await expect.element(screen.getByText('order.paid')).toBeVisible()
  await expect.element(screen.getByText('order.refunded')).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Next page' }).click()

  await expect.element(screen.getByText('order.refunded')).toBeVisible()
  const path = `/workspaces/101/settings/integrations/shopify/connections/${store.id}`
  await expect.element(screen.getByRole('heading', { name: 'Test store' })).toBeVisible()
  expect(router.state.location.href).toBe(`${path}?page=2`)
  expect(asked).toContainEqual(['2', '25'])
  await screen.getByRole('button', { name: 'Previous page' }).click()
  await expect.element(screen.getByText('order.paid')).toBeVisible()
  expect(router.state.location.href).toBe(path)
})

test("opens the deliveries page of the route's search", async () => {
  const asked: (string | null)[] = []
  worker.use(
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler([store]),
    getSiteConnectionsGetMockHandler(store),
    getSiteConnectionsListTopicSubscriptionsMockHandler([activeOrderTopic]),
    http.get<{ workspaceId: string; connectionId: string }>(
      getSiteConnectionsListBusinessEventDeliveriesUrl(':workspaceId', ':connectionId'),
      ({ request }) => {
        asked.push(new URL(request.url).searchParams.get('page'))
        return HttpResponse.json({
          items: [
            {
              id: testId(58),
              kind: 'order.refunded',
              outcome: 'applied',
              receivedAt: '2026-12-17T10:00:00Z',
            },
          ],
          page: 2,
          pageSize: 25,
          totalItems: 26,
          totalPages: 2,
        })
      },
    ),
  )

  const { screen } = await openStore(store.providerId, '2')
  await expect.element(screen.getByText('order.refunded')).toBeVisible()
  expect(asked).toContain('2')
})

test('a subscription the service no longer offers can only be removed', async () => {
  worker.use(
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler([store]),
    getSiteConnectionsGetMockHandler(store),
    getSiteConnectionsListTopicSubscriptionsMockHandler([
      { ...activeOrderTopic, offered: false, canActivate: false },
    ]),
    getSiteConnectionsListBusinessEventDeliveriesMockHandler(page([])),
  )
  const { screen } = await openStore()
  await expect
    .element(
      screen.getByText('The service no longer offers this subscription. It can only be removed.'),
    )
    .toBeVisible()
  await screen.getByRole('button', { name: 'Remove subscription' }).click()
  await expect.element(screen.getByText(/may still hold the registration/)).toBeVisible()
})

test("Test connection shows a store's streams and topics, and keeps an unavailable import disabled", async () => {
  worker.use(
    getSiteConnectionsCatalogMockHandler([
      {
        ...SHOPIFY_SETUP_PROVIDER,
        dataSource: {
          ...SHOPIFY_DATA_SOURCE,
          subscriptionTopics: [{ id: 'orders', displayName: 'Order events', parametersSchema: '' }],
        },
      },
    ]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler([store]),
    getSiteConnectionsGetMockHandler(store),
    getSiteConnectionsListTopicSubscriptionsMockHandler([activeOrderTopic]),
    getSiteConnectionsListBusinessEventDeliveriesMockHandler(page([])),
    getSiteStreamImportsGetMockHandler(orderRun('failed', 12)),
    getSiteConnectionsCheckMockHandler({
      access: 'available',
      permissions: [],
      warnings: [],
      features: [],
      importStreams: [{ id: 'orders', availability: 'unavailable', issue: 'permissionDenied' }],
      subscriptionTopics: [{ id: 'orders', availability: 'available' }],
    }),
  )

  const { screen } = await openStore()
  await openStoreActions(screen)
  await screen.getByRole('menuitem', { name: 'Test connection' }).click()
  const stream = settingOf(screen, 'Orders')
  await expect.element(stream.getByText('Unavailable', { exact: true })).toBeVisible()
  await expect.element(stream.getByText(/grant the required permission/)).toBeVisible()
  const topic = settingOf(screen, 'Order events')
  await expect.element(topic.getByText('Available', { exact: true })).toBeVisible()
  await expectAccessible()
  await userEvent.keyboard('{Escape}')
  await screen.getByRole('button', { name: 'Orders', exact: true }).click()
  await expect.element(screen.getByRole('button', { name: 'Resume import' })).toBeDisabled()
})

test('Test connection asks anew while a check of the same store still runs', async () => {
  const first = requestGate()
  const answer = { permissions: [], warnings: [], features: [] }
  worker.use(
    getSiteConnectionsCatalogMockHandler([SHOPIFY_SETUP_PROVIDER]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler([store]),
    getSiteConnectionsGetMockHandler(store),
    getSiteConnectionsListTopicSubscriptionsMockHandler([activeOrderTopic]),
    getSiteConnectionsListBusinessEventDeliveriesMockHandler(page([])),
    http.post(
      getSiteConnectionsCheckUrl(':workspaceId', ':connectionId'),
      inTurn(
        async () => {
          await first.hold()
          return HttpResponse.json({ ...answer, access: 'unavailable' })
        },
        async () => {
          await first.received
          return HttpResponse.json({ ...answer, access: 'available' })
        },
      ),
    ),
  )

  const { screen } = await openStore()
  await openStoreActions(screen)
  await screen.getByRole('menuitem', { name: 'Test connection' }).click()
  await first.received
  await userEvent.keyboard('{Escape}')
  await openStoreActions(screen)
  await screen.getByRole('menuitem', { name: 'Test connection' }).click()
  const check = screen.getByRole('dialog', { name: 'Test connection' })
  await expect.element(check.getByText('Available', { exact: true })).toBeVisible()
  first.release()
  await idle()
  await expect.element(check.getByText('Available', { exact: true })).toBeVisible()
})

test('a database that takes a Warehouse feed shows it, and whose tables stand in its way', async () => {
  const reports = siteProvider({
    providerId: 'example-warehouse',
    displayName: 'Example Warehouse',
    capabilities: ['warehouseFeed'],
    sends: false,
    takesConnections: true,
  })
  worker.use(
    getSiteConnectionsCatalogMockHandler([reports]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler([{ ...store, providerId: reports.providerId }]),
    getSiteConnectionsGetMockHandler({ ...store, providerId: reports.providerId }),
    getSiteWarehouseFeedsGetMockHandler({ feed: null }),
    getSiteConnectionsCheckMockHandler({
      access: 'available',
      permissions: [],
      warnings: [],
      features: [
        {
          capability: 'warehouseFeed',
          availability: 'unavailable',
          issue: 'setupRequired',
          foreignTables: ['events'],
        },
      ],
    }),
  )

  const { screen } = await openStore(reports.providerId)
  await expect.element(screen.getByRole('heading', { name: 'Warehouse feed' })).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Turn on' })).toBeVisible()
  await expectAccessible()

  await openStoreActions(screen)
  await screen.getByRole('menuitem', { name: 'Test connection' }).click()
  const check = screen.getByRole('dialog', { name: 'Test connection' })
  await expect.element(check.getByText(/tables with these names: events\./)).toBeVisible()
})

test.for<{ name: string; found: Partial<ConnectionCheck>; said: RegExp }>([
  {
    name: 'the rights it lacks',
    found: {
      features: [
        {
          capability: 'warehouseFeed',
          availability: 'unavailable',
          issue: 'permissionDenied',
          missingRights: ['CREATE VIEW', 'DROP TABLE'],
        },
      ],
    },
    said: /lacks these rights: CREATE VIEW and DROP TABLE\./,
  },
  {
    name: 'the setting that only the feed cannot use, by its title',
    found: {
      features: [
        {
          capability: 'warehouseFeed',
          availability: 'unavailable',
          issue: 'setupRequired',
          setting: 'database',
        },
      ],
    },
    said: /cannot use what “Database name” names/,
  },
  {
    name: 'the setting that the feed needs and nobody filled in',
    found: {
      features: [
        {
          capability: 'warehouseFeed',
          availability: 'unavailable',
          issue: 'setupRequired',
          setting: 'database',
          settingBlank: true,
        },
      ],
    },
    said: /needs a value in “Database name”, which is blank/,
  },
  {
    name: 'a setup that is not finished, with nothing about callbacks',
    found: {
      features: [
        { capability: 'warehouseFeed', availability: 'unavailable', issue: 'setupRequired' },
      ],
    },
    said: /not set up as needed, here or at the provider/,
  },
  {
    name: 'the setting that keeps the account closed',
    found: { access: 'unavailable', issue: 'setupRequired', setting: 'database' },
    said: /value of “Database name” does not work/,
  },
  {
    name: 'a server the app does not work with',
    found: { access: 'unavailable', issue: 'unsupported' },
    said: /does not work with this version of the service/,
  },
])('Test connection of a database names $name', async ({ found, said }) => {
  const reports = siteProvider({
    providerId: 'example-warehouse',
    displayName: 'Example Warehouse',
    capabilities: ['warehouseFeed'],
    accountSchema: JSON.stringify({
      type: 'object',
      properties: { database: { type: 'string', title: 'Database name' } },
    }),
    sends: false,
    takesConnections: true,
  })
  worker.use(
    getSiteConnectionsCatalogMockHandler([reports]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsListMockHandler([{ ...store, providerId: reports.providerId }]),
    getSiteConnectionsGetMockHandler({ ...store, providerId: reports.providerId }),
    getSiteWarehouseFeedsGetMockHandler({ feed: null }),
    getSiteConnectionsCheckMockHandler({
      access: 'available',
      permissions: [],
      warnings: [],
      features: [],
      ...found,
    }),
  )

  const { screen } = await openStore(reports.providerId)
  await openStoreActions(screen)
  await screen.getByRole('menuitem', { name: 'Test connection' }).click()
  const check = screen.getByRole('dialog', { name: 'Test connection' })
  await expect.element(check.getByText(said)).toBeVisible()
})
