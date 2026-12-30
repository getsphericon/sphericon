import { http, HttpResponse } from 'msw'
import type { PathParams } from 'msw'
import { beforeEach, expect, test, vi } from 'vitest'

import {
  OrganizationRole,
  OrganizationTokenScope,
  SetupScope,
  SiteErrorCode,
} from '../../generated/site-orval/models.ts'
import type {
  GrantableScope,
  Permission,
  SendScope,
  SiteOAuthConsentInput,
  SiteOAuthDenialInput,
} from '../../generated/site-orval/models.ts'
import { getSiteOAuthDescribeMockHandler } from '../../generated/site-orval/site-oauth/site-oauth.msw.ts'
import {
  getSiteOAuthConsentUrl,
  getSiteOAuthDenialsCreateUrl,
} from '../../generated/site-orval/site-oauth/site-oauth.ts'
import { getSitePasskeysListMockHandler } from '../../generated/site-orval/site-passkeys/site-passkeys.msw.ts'
import { getSitePasskeysListUrl } from '../../generated/site-orval/site-passkeys/site-passkeys.ts'
import { getSiteUserGetMeMockHandler } from '../../generated/site-orval/site-user/site-user.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { siteUser, workspace as workspacePayload } from '../../test/payloads.ts'
import { readAgain } from '../../test/queryClients.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { OAuthConsent } from './consent.tsx'

const request = {
  clientId: 'fixture-client',
  redirectUri: 'https://connector.example/callback',
  codeChallenge: 'a'.repeat(43),
  state: 'xyz',
  scope: 'contacts:read emails:send',
}

const workspace = workspacePayload({
  id: '1',
  postalAddress: null,
})

// Where the User stands for the proof approving takes: with a password, unless a test says otherwise.
const standing = (passwordSet: boolean, identityProofFresh = false) =>
  getSitePasskeysListMockHandler({ items: [], available: true, passwordSet, identityProofFresh })

beforeEach(() => {
  worker.use(standing(true))
})

const describeHandler = (
  sendScopes: SendScope[],
  extra: {
    clientHost?: string
    localRedirect?: boolean
    setupScopes?: SetupScope[]
    scopes?: GrantableScope[]
    requiredPermissions?: Record<string, Permission>
  } = {},
) =>
  getSiteOAuthDescribeMockHandler({
    clientName: 'Fixture Connector',
    redirectUri: request.redirectUri,
    localRedirect: extra.localRedirect ?? false,
    ...(extra.clientHost ? { clientHost: extra.clientHost } : {}),
    scopes: extra.scopes ?? ['contacts:read'],
    sendScopes,
    setupScopes: extra.setupScopes ?? [],
    requiredPermissions: extra.requiredPermissions ?? {},
    organizationScopes: Object.values(OrganizationTokenScope),
  })

function mockConsentApi(onDecide: (body: unknown) => void, setupScopes: SetupScope[] = []) {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    describeHandler(['emails:send'], { setupScopes }),
    http.post<PathParams, SiteOAuthConsentInput>(
      getSiteOAuthConsentUrl(),
      async ({ request: req }) => {
        onDecide(await req.json())
        // Stay on the page: the test only inspects the decision that was sent.
        return HttpResponse.json({ redirectUrl: '#done' })
      },
    ),
    http.post<PathParams, SiteOAuthDenialInput>(
      getSiteOAuthDenialsCreateUrl(),
      async ({ request: req }) => {
        onDecide({ denied: true, ...(await req.json()) })
        return HttpResponse.json({ redirectUrl: '#done' })
      },
    ),
  )
}

test('shows the client and its permissions, with sending off by default', async () => {
  mockConsentApi(vi.fn<() => void>())
  const { screen } = await renderWithRouter(<OAuthConsent request={request} />)

  await expect
    .element(screen.getByText('Connect Fixture Connector to Sphericon'))
    .toBeInTheDocument()
  await expectAccessible()
  await expect.element(screen.getByText('contacts:read', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByLabelText(/^Allow sending/)).not.toBeChecked()
})

test('names the host of a metadata-document client and warns about a localhost redirect', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    describeHandler([], { clientHost: 'claude.example', localRedirect: true }),
  )
  const { screen } = await renderWithRouter(<OAuthConsent request={request} />)

  await expect
    .element(screen.getByText('Requested by the app at claude.example'))
    .toBeInTheDocument()
  await expect.element(screen.getByText('This app connects through localhost')).toBeInTheDocument()
})

// A registered client names itself, so the host the User is sent back to is shown for every client.
test('names the host the user is sent back to', async () => {
  mockConsentApi(vi.fn<() => void>())
  const { screen } = await renderWithRouter(<OAuthConsent request={request} />)

  await expect
    .element(screen.getByText('After you decide, you are sent back to connector.example'))
    .toBeInTheDocument()
})

test('shows no app host and no localhost warning for an ordinary registered client', async () => {
  mockConsentApi(vi.fn<() => void>())
  const { screen } = await renderWithRouter(<OAuthConsent request={request} />)

  await expect
    .element(screen.getByText('Connect Fixture Connector to Sphericon'))
    .toBeInTheDocument()
  const requestedByTheAppAtMessage = screen.getByText(/Requested by the app at/).elements()
  expect(requestedByTheAppAtMessage).toEqual([])
  const thisAppConnectsThroughLocalhostMessage = screen
    .getByText('This app connects through localhost')
    .elements()
  expect(thisAppConnectsThroughLocalhostMessage).toEqual([])
})

test('consenting without the send opt-in does not allow sending', async () => {
  const decisions: unknown[] = []
  mockConsentApi((body) => {
    decisions.push(body)
  })
  const { screen } = await renderWithRouter(<OAuthConsent request={request} />)

  await screen.getByLabelText(/^Current password/).fill('secret-password')
  await screen.getByRole('button', { name: 'Allow access' }).click()

  await expect
    .poll(() => decisions)
    .toMatchObject([
      {
        clientId: 'fixture-client',
        workspaceId: '1',
        allowSend: false,
        state: 'xyz',
      },
    ])
})

test('a persistent approval is offered under sending and ends with it', async () => {
  const decisions: unknown[] = []
  mockConsentApi((body) => {
    decisions.push(body)
  })
  const { screen } = await renderWithRouter(<OAuthConsent request={request} />)
  const sending = screen.getByLabelText(/^Allow sending/)
  const persistent = screen.getByLabelText('Send to single addresses without asking me')

  await expect.element(persistent).toBeDisabled()
  await sending.click()
  await persistent.click()
  await expect.element(persistent).toBeChecked()
  await sending.click()
  await expect.element(persistent).not.toBeChecked()
  await sending.click()
  await persistent.click()
  await screen.getByLabelText(/^Current password/).fill('secret-password')
  await screen.getByRole('button', { name: 'Allow access' }).click()

  await expect
    .poll(() => decisions)
    .toMatchObject([{ allowSend: true, allowPersistentApproval: true }])
})

test('ticking the send opt-in is carried to the decision', async () => {
  const decisions: unknown[] = []
  mockConsentApi((body) => {
    decisions.push(body)
  })
  const { screen } = await renderWithRouter(<OAuthConsent request={request} />)

  await screen.getByLabelText(/^Allow sending/).click()
  await screen.getByLabelText(/^Current password/).fill('secret-password')
  await screen.getByRole('button', { name: 'Allow access' }).click()

  await expect
    .poll(() => decisions)
    .toMatchObject([{ allowSend: true, allowPersistentApproval: false }])
})

test('denying creates a denial', async () => {
  const decisions: unknown[] = []
  mockConsentApi((body) => {
    decisions.push(body)
  })
  const { screen } = await renderWithRouter(<OAuthConsent request={request} />)

  await screen.getByRole('button', { name: 'Deny' }).click()

  await expect.poll(() => decisions).toMatchObject([{ denied: true }])
})

test('an invalid request shows an error instead of the form', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    http.get('/ui/oauth/authorization', () => siteRefusal(400, { fields: {}, form: 'bad' })),
  )
  const { screen } = await renderWithRouter(<OAuthConsent request={request} />)

  await expect.element(screen.getByText(/authorization request is invalid/)).toBeInTheDocument()
})

test('a refused grant explains the role, not a generic error', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    describeHandler([]),
    http.post<PathParams, SiteOAuthConsentInput>(getSiteOAuthConsentUrl(), () =>
      siteRefusal(403, {
        code: SiteErrorCode.permission_required,
        fields: {},
        form: 'the role lacks the permission',
      }),
    ),
  )
  const { screen } = await renderWithRouter(<OAuthConsent request={request} />)

  await screen.getByLabelText(/^Current password/).fill('secret-password')
  await screen.getByRole('button', { name: 'Allow access' }).click()

  await expect
    .element(screen.getByText(/Your role in this workspace does not allow granting some/))
    .toBeInTheDocument()
})

test('a workspace that withholds the user until they set up a second factor says so', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    describeHandler([]),
    http.post<PathParams, SiteOAuthDenialInput>(getSiteOAuthDenialsCreateUrl(), () =>
      siteRefusal(403, {
        code: SiteErrorCode.second_factor_required,
        fields: {},
        form: 'this workspace requires a second factor',
      }),
    ),
  )
  const { screen } = await renderWithRouter(<OAuthConsent request={request} />)

  await screen.getByRole('button', { name: 'Deny' }).click()

  await expect.element(screen.getByText('this workspace requires a second factor')).toBeVisible()
})

test('offers and sends only the scopes the role in the chosen workspace may grant', async () => {
  const decisions: unknown[] = []
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    describeHandler([], {
      scopes: ['contacts:read', 'webhooks:read'],
      setupScopes: ['sending_domains:write'],
      requiredPermissions: {
        'webhooks:read': 'webhooks:manage',
        'sending_domains:write': 'sending_domains:manage',
      },
    }),
    http.post<PathParams, SiteOAuthConsentInput>(
      getSiteOAuthConsentUrl(),
      recording(decisions, { redirectUrl: '#done' }),
    ),
  )
  const { screen } = await renderWithRouter(<OAuthConsent request={request} />)

  await expect.element(screen.getByText('contacts:read', { exact: true })).toBeInTheDocument()
  const webhooksReadMessage = screen.getByText('webhooks:read', { exact: true }).elements()
  expect(webhooksReadMessage).toEqual([])
  const alsoAllowChangingSendingSetupControl = screen
    .getByLabelText(/Also allow changing sending setup/)
    .elements()
  expect(alsoAllowChangingSendingSetupControl).toEqual([])
  await screen.getByLabelText(/^Current password/).fill('secret-password')
  await screen.getByRole('button', { name: 'Allow access' }).click()

  await expect.poll(() => decisions).toMatchObject([{ scope: 'contacts:read' }])
})

test('a workspace where the role may grant none of the scopes cannot be consented to', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    describeHandler([], {
      scopes: ['webhooks:read'],
      requiredPermissions: { 'webhooks:read': 'webhooks:manage' },
    }),
  )
  const { screen } = await renderWithRouter(<OAuthConsent request={request} />)

  await expect
    .element(screen.getByText(/does not allow granting any of the permissions/))
    .toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Allow access' })).toBeDisabled()
})

test('offers the setup opt-in only when the app asked for setup scopes, off by default', async () => {
  mockConsentApi(vi.fn<() => void>())
  const { screen } = await renderWithRouter(<OAuthConsent request={request} />)
  await expect
    .element(screen.getByText('Connect Fixture Connector to Sphericon'))
    .toBeInTheDocument()
  const alsoAllowChangingSendingSetupControl = screen
    .getByLabelText(/Also allow changing sending setup/)
    .elements()
  expect(alsoAllowChangingSendingSetupControl).toEqual([])

  mockConsentApi(vi.fn<() => void>(), ['sending_domains:write'])
  const asked = await renderWithRouter(<OAuthConsent request={request} />)
  await expect
    .element(asked.screen.getByLabelText(/Also allow changing sending setup/))
    .not.toBeChecked()
})

test('the setup opt-in is carried to the decision apart from the send opt-in', async () => {
  const decisions: unknown[] = []
  mockConsentApi((body) => {
    decisions.push(body)
  }, Object.values(SetupScope))
  const { screen } = await renderWithRouter(<OAuthConsent request={request} />)

  await screen.getByLabelText(/Also allow changing sending setup/).click()
  await screen.getByLabelText(/^Current password/).fill('secret-password')
  await screen.getByRole('button', { name: 'Allow access' }).click()

  await expect.poll(() => decisions).toMatchObject([{ allowSetup: true, allowSend: false }])
})

test('denying never carries the setup opt-in', async () => {
  const decisions: unknown[] = []
  mockConsentApi(
    (body) => {
      decisions.push(body)
    },
    ['sending_domains:write'],
  )
  const { screen } = await renderWithRouter(<OAuthConsent request={request} />)

  await screen.getByLabelText(/Also allow changing sending setup/).click()
  await screen.getByRole('button', { name: 'Deny' }).click()

  await expect.poll(() => decisions).toMatchObject([{ denied: true }])
})

test('the decision targets the workspace the user picked', async () => {
  const decisions: unknown[] = []
  worker.use(
    getSiteWorkspacesListMockHandler([
      workspacePayload({ id: '1', name: 'Acme', postalAddress: null }),
      workspacePayload({ id: '102', name: 'Beta', postalAddress: null }),
    ]),
    describeHandler([]),
    http.post<PathParams, SiteOAuthConsentInput>(
      getSiteOAuthConsentUrl(),
      recording(decisions, { redirectUrl: '#done' }),
    ),
  )
  const { screen } = await renderWithRouter(<OAuthConsent request={request} />)

  await screen.getByRole('combobox', { name: 'Workspace' }).click()
  await screen.getByRole('option', { name: 'Beta' }).click()
  await screen.getByLabelText(/^Current password/).fill('secret-password')
  await screen.getByRole('button', { name: 'Allow access' }).click()

  await expect.poll(() => decisions).toMatchObject([{ workspaceId: '102' }])
})

test("warns beside contacts:read that Contacts' personal data reaches the agent", async () => {
  worker.use(getSiteWorkspacesListMockHandler([workspace]), describeHandler([]))
  const { screen } = await renderWithRouter(<OAuthConsent request={request} />)

  await expect.element(screen.getByText('contacts:read', { exact: true })).toBeInTheDocument()
  await expect
    .element(screen.getByText(/puts your Contacts' personal data into the agent's context/))
    .toBeInTheDocument()
})

test.each(['messages:read', 'events:read'] as const)(
  "warns beside %s, which names Contacts' addresses",
  async (scope) => {
    worker.use(
      getSiteWorkspacesListMockHandler([workspace]),
      describeHandler([], { scopes: [scope] }),
    )
    const { screen } = await renderWithRouter(<OAuthConsent request={request} />)

    await expect.element(screen.getByText(scope, { exact: true })).toBeInTheDocument()
    await expect
      .element(screen.getByText(/puts your Contacts' personal data into the agent's context/))
      .toBeInTheDocument()
  },
)

test('shows no Contacts warning when no scope the app asks for reads personal data', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    describeHandler([], { scopes: ['webhooks:read'] }),
  )
  const { screen } = await renderWithRouter(<OAuthConsent request={request} />)

  await expect.element(screen.getByText('webhooks:read', { exact: true })).toBeInTheDocument()
  const personalDataIntoTheAgentMessage = screen
    .getByText(/personal data into the agent's context/)
    .elements()
  expect(personalDataIntoTheAgentMessage).toEqual([])
})

// The decision is a small form: with no workspace to choose, Allow or Deny says one is needed and sends
// nothing; a refusal of the workspace shows under it, and one that names no field is a toast.
test.each(['Allow access', 'Deny'])(
  'with no workspace %s says one is needed and sends nothing',
  async (button) => {
    const decisions: unknown[] = []
    worker.use(
      getSiteWorkspacesListMockHandler([]),
      describeHandler([]),
      http.post<PathParams, SiteOAuthConsentInput>(
        getSiteOAuthConsentUrl(),
        recording(decisions, { redirectUrl: '#done' }),
      ),
      http.post<PathParams, SiteOAuthDenialInput>(
        getSiteOAuthDenialsCreateUrl(),
        recording(decisions, { redirectUrl: '#done' }),
      ),
    )
    const { screen } = await renderWithRouter(<OAuthConsent request={request} />)

    await screen.getByRole('button', { name: button }).click()

    await expect
      .element(screen.getByRole('combobox', { name: 'Workspace' }))
      .toHaveAccessibleDescription('This field is required')
    expect(decisions).toEqual([])
  },
)

test('a refusal of the workspace shows under it, and one with no field is a toast', async () => {
  let answer = siteRefusal(400, { fields: { workspaceId: 'you are no longer a member of it' } })
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    describeHandler([]),
    http.post<PathParams, SiteOAuthConsentInput>(getSiteOAuthConsentUrl(), () => answer),
    http.post<PathParams, SiteOAuthDenialInput>(getSiteOAuthDenialsCreateUrl(), () => answer),
  )
  const { screen } = await renderWithRouter(<OAuthConsent request={request} />)

  await screen.getByRole('button', { name: 'Deny' }).click()

  await expect
    .element(screen.getByRole('combobox', { name: 'Workspace' }))
    .toHaveAccessibleDescription('you are no longer a member of it')
  answer = siteRefusal(409, { fields: {}, form: 'the authorization request has expired' })
  await screen.getByLabelText(/^Current password/).fill('secret-password')
  await screen.getByRole('button', { name: 'Allow access' }).click()

  await expect.element(screen.getByText('Authorization failed')).toBeVisible()
  await expect.element(screen.getByText('the authorization request has expired')).toBeVisible()
})

test('allowing sends the password, denying sends none', async () => {
  const decisions: unknown[] = []
  mockConsentApi((body) => {
    decisions.push(body)
  })
  const { screen } = await renderWithRouter(<OAuthConsent request={request} />)

  await screen.getByLabelText(/^Current password/).fill('secret-password')
  await screen.getByRole('button', { name: 'Allow access' }).click()
  await expect.poll(() => decisions).toMatchObject([{ currentPassword: 'secret-password' }])
  await screen.getByRole('button', { name: 'Deny' }).click()

  await expect.poll(() => decisions).toMatchObject([{}, { denied: true }])
  expect(decisions[1]).not.toHaveProperty('currentPassword')
})

test('a wrong password shows what the server says, not a refusal of the role', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    describeHandler([]),
    http.post<PathParams, SiteOAuthConsentInput>(getSiteOAuthConsentUrl(), () =>
      siteRefusal(403, { fields: {}, form: 'current password is incorrect' }),
    ),
  )
  const { screen } = await renderWithRouter(<OAuthConsent request={request} />)

  await screen.getByLabelText(/^Current password/).fill('wrong-password')
  await screen.getByRole('button', { name: 'Allow access' }).click()

  await expect.element(screen.getByText('current password is incorrect')).toBeVisible()
  await expect
    .element(screen.getByText(/Your role in this workspace does not allow granting some/))
    .not.toBeInTheDocument()
})

test('a User with no password whose proof is stale proves first and can still deny', async () => {
  const decisions: unknown[] = []
  mockConsentApi((body) => {
    decisions.push(body)
  })
  worker.use(standing(false))
  const { screen } = await renderWithRouter(<OAuthConsent request={request} />)

  await expect.element(screen.getByText(/To allow access, first prove it is you/)).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Allow access' })).toBeDisabled()
  await screen.getByRole('button', { name: 'Deny' }).click()

  await expect.poll(() => decisions).toMatchObject([{ denied: true }])
})

test('a proof that ran out before the approval is asked for again, and the choices stay', async () => {
  let fresh = true
  const decisions: unknown[] = []
  worker.use(
    getSiteWorkspacesListMockHandler([
      workspace,
      workspacePayload({ id: '102', name: 'Beta', postalAddress: null }),
    ]),
    describeHandler(['emails:send']),
    http.get(getSitePasskeysListUrl(), () =>
      HttpResponse.json({
        items: [],
        available: true,
        passwordSet: false,
        identityProofFresh: fresh,
      }),
    ),
    http.post<PathParams, SiteOAuthConsentInput>(
      getSiteOAuthConsentUrl(),
      async ({ request: req }) => {
        decisions.push(await req.json())
        fresh = false
        return siteRefusal(403, { fields: {}, form: 'this step needs a fresh proof' })
      },
      { once: true },
    ),
  )
  const { screen } = await renderWithRouter(<OAuthConsent request={request} />)
  await screen.getByRole('combobox', { name: 'Workspace' }).click()
  await screen.getByRole('option', { name: 'Beta' }).click()
  await screen.getByLabelText(/^Allow sending/).click()
  await screen.getByRole('button', { name: 'Allow access' }).click()

  await expect.element(screen.getByText('this step needs a fresh proof')).toBeVisible()
  await expect.element(screen.getByText(/To allow access, first prove it is you/)).toBeVisible()
  await expect
    .element(screen.getByText(/Your role in this workspace does not allow granting some/))
    .not.toBeInTheDocument()

  worker.use(
    http.post<PathParams, SiteOAuthConsentInput>(
      getSiteOAuthConsentUrl(),
      recording(decisions, { redirectUrl: '#done' }),
    ),
  )
  fresh = true
  await readAgain()
  await screen.getByRole('button', { name: 'Allow access' }).click()

  const chosen = { workspaceId: '102', allowSend: true }
  await expect.poll(() => decisions).toMatchObject([chosen, chosen])
})

// The signed-in User with that role in an organization.
const inOrganization = (role: OrganizationRole) =>
  getSiteUserGetMeMockHandler(
    siteUser({
      organizations: [
        {
          id: '10',
          name: 'Acme Group',
          role,
          accountLinkAvailable: false,
          deletionAvailable: false,
        },
      ],
    }),
  )

test('an owner of an organization connects the agent to it in place of a workspace', async () => {
  const decisions: unknown[] = []
  mockConsentApi((body) => {
    decisions.push(body)
  })
  worker.use(inOrganization(OrganizationRole.owner))
  const { screen } = await renderWithRouter(<OAuthConsent request={request} />)

  await screen.getByRole('combobox', { name: 'Workspace or organization' }).click()
  await screen.getByRole('option', { name: 'Acme Group' }).click()
  await expect.element(screen.getByText('people:write', { exact: true })).toBeInTheDocument()
  expect(screen.getByLabelText(/^Allow sending/).elements()).toEqual([])
  await expectAccessible()
  await screen.getByLabelText(/^Current password/).fill('secret-password')
  await screen.getByRole('button', { name: 'Allow access' }).click()

  await expect.poll(() => decisions).toMatchObject([{ organizationId: '10' }])
  expect(decisions[0]).not.toHaveProperty('workspaceId')
})

test('an owner with no workspace is offered their organization', async () => {
  const decisions: unknown[] = []
  mockConsentApi((body) => {
    decisions.push(body)
  })
  worker.use(getSiteWorkspacesListMockHandler([]), inOrganization(OrganizationRole.owner))
  const { screen } = await renderWithRouter(<OAuthConsent request={request} />)

  await screen.getByRole('button', { name: 'Deny' }).click()

  await expect.poll(() => decisions).toMatchObject([{ denied: true, organizationId: '10' }])
})

test('a billing member is offered no organization', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    describeHandler([]),
    inOrganization(OrganizationRole.billing_member),
  )
  const { screen } = await renderWithRouter(<OAuthConsent request={request} />)

  await expect.element(screen.getByRole('combobox', { name: 'Workspace' })).toBeInTheDocument()
  const organizationPicker = screen
    .getByRole('combobox', { name: 'Workspace or organization' })
    .elements()
  expect(organizationPicker).toEqual([])
})
