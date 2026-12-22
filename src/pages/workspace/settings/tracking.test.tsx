import { http, HttpResponse } from 'msw'
import { assert, expect, test } from 'vitest'

// Vite exposes the original JavaScript as a string for the mocked Form host.
// oxlint-disable-next-line import/default
import formDisplay from '../../../../internal/server/assets/display.js?raw'
// oxlint-disable-next-line import/default -- Vite loads the solver source for the mock host.
import formSolver from '../../../../internal/server/assets/solver.js?raw'
import browserSdk from '../../../../internal/server/assets/t.js?raw'
import {
  formTestDocument,
  signupFields,
} from '../../../../packages/analytics/src/formTestDocument.ts'
import { getSiteLiveEventsListMockHandler } from '../../../generated/site-orval/live-events/live-events.msw.ts'
import { getSiteLiveEventsListUrl } from '../../../generated/site-orval/live-events/live-events.ts'
import type {
  Permission,
  TrackingDomainResource,
  SiteWorkspaceResource,
} from '../../../generated/site-orval/models.ts'
import { getSiteTrackingDomainsListMockHandler } from '../../../generated/site-orval/site-tracking-domains/site-tracking-domains.msw.ts'
import {
  getSiteWorkspacesListMockHandler,
  getSiteWorkspacesGetMockHandler,
  getSiteWorkspacesGetTrackerConsentMockHandler,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as trackingRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/website.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { page, testId, TIMESTAMPS, workspace as workspacePayload } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { linkTarget, routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { WebsiteSourcePage } from './website-source.tsx'

const TRACKING_ROUTE = routeMount(trackingRoute, { workspaceId: '101' })

const workspace: SiteWorkspaceResource = workspacePayload({
  postalAddress: null,
})

// The page lists the workspaces and polls the events feed for the install status. Without a
// CNAME target the Instance offers no Tracking domains, so the page never asks for them: an
// unexpected request would fail the test.
function serveWorkspace(served: SiteWorkspaceResource = workspace) {
  worker.use(
    getSiteWorkspacesListMockHandler([served]),
    getSiteWorkspacesGetMockHandler(served),
    getSiteWorkspacesGetTrackerConsentMockHandler({
      requireTrackerConsent: served.requireTrackerConsent,
      revision: served.revision,
    }),
    http.get<{ workspaceId: string }>(getSiteLiveEventsListUrl(':workspaceId'), ({ request }) => {
      const query = new URL(request.url).searchParams
      expect(query.get('source')).toBe('browser')
      expect(query.get('call')).toBe('event')
      expect(query.get('outcome')).toBe('accepted')
      return HttpResponse.json(page([]))
    }),
  )
}

// serveTrackingDomains serves a workspace on an Instance that offers Tracking domains, its member
// holding the given permissions, and the Workspace's Tracking domains.
function serveTrackingDomains(
  domains: TrackingDomainResource[],
  permissions: Permission[] = ['tracking_domains:manage'],
) {
  worker.use(
    getSiteWorkspacesListMockHandler([
      { ...workspace, permissions, trackingTarget: 'edge.sphericon.test' },
    ]),
    getSiteLiveEventsListMockHandler(page([])),
    getSiteTrackingDomainsListMockHandler(domains),
  )
}

function trackingDomain(over: Partial<TrackingDomainResource> = {}): TrackingDomainResource {
  const host = over.host ?? 't.acme.test'
  return {
    id: testId(1),
    host,
    rotationState: 'current',
    servingState: 'pending',
    record: { type: 'CNAME', host, target: 'edge.sphericon.test' },
    ownershipRecord: {
      type: 'TXT',
      host: `_sphericon-tracking.${host}`,
      value: 'sphericon-tracking=token',
    },
    servedAt: null,
    lastCheckedAt: null,
    servingStateChangedAt: null,
    ...TIMESTAMPS,
    ...over,
  }
}

test('shows the tracking snippet and the test command with the collect key', async () => {
  serveWorkspace()

  const { screen } = await renderWithRouter(<WebsiteSourcePage />, TRACKING_ROUTE)

  // Shiki splits a highlighted block into lines once it has loaded, so each check reads one line.
  await expect.element(screen.getByText(/<script>/)).toBeInTheDocument()
  await expectAccessible()
  // The snippet is a queue stub that loads t.js asynchronously, not a bare script tag.
  await expect
    .element(screen.getByText(/_omq\.push\(\['init', \{ collectKey: "omck_test_key"/))
    .toBeInTheDocument()
  await expect.element(screen.getByText(/s\.async = true/)).toBeInTheDocument()
  await expect.element(screen.getByText(/x-collect-key: omck_test_key/)).toBeInTheDocument()
  // No events yet → waiting state.
  await expect
    .element(screen.getByText('No accepted website events in the last 24 hours'))
    .toBeInTheDocument()
})

test('explains the impact of requiring Tracker consent and links to the banner guide', async () => {
  serveWorkspace({ ...workspace, permissions: ['workspace:update'] })

  const { screen } = await renderWithRouter(<WebsiteSourcePage />, TRACKING_ROUTE)

  await expect
    .element(screen.getByRole('switch', { name: /^Require visitor consent before tracking/ }))
    .toHaveAccessibleDescription(
      'When enabled, the tracker waits until your site grants consent through the browser SDK. Non-personalized forms remain available.',
    )
  await expect
    .element(screen.getByRole('link', { name: 'Connect your consent banner' }))
    .toHaveAttribute('href', 'https://getsphericon.com/docs/guide/tracker-consent')
})

test('shows the consent policy as text to a member who cannot change it', async () => {
  serveWorkspace({ ...workspace, permissions: [], requireTrackerConsent: true })

  const { screen } = await renderWithRouter(<WebsiteSourcePage />, TRACKING_ROUTE)

  await expect.element(screen.getByText('Tracking waits for visitor consent')).toBeVisible()
  await expect
    .element(screen.getByRole('switch', { name: /^Require visitor consent before tracking/ }))
    .not.toBeInTheDocument()
})

test('loads the snippet from the Form host and sends events to the Instance tracker origin', async () => {
  serveWorkspace()

  const { screen } = await renderWithRouter(<WebsiteSourcePage />, TRACKING_ROUTE)

  await expect
    .element(screen.getByText(/s\.src = "https:\/\/forms\.sphericon\.test\/t\.js"/))
    .toBeInTheDocument()
  await expect
    .element(screen.getByText(/baseUrl: "https:\/\/t\.sphericon\.test"/))
    .toBeInTheDocument()
  await expect
    .element(screen.getByText(/curl -X POST "https:\/\/t\.sphericon\.test\/collect\/events"/))
    .toBeInTheDocument()
})

test.each([
  {
    name: 'tracking reachable',
    trackerUrl: 'https://t.first.example',
    collectKey: 'omck_first',
    response: () => new HttpResponse(null, { status: 204 }),
  },
  {
    name: 'tracking blocked',
    trackerUrl: 'https://t.second.example',
    collectKey: 'omck_second',
    response: () => HttpResponse.error(),
  },
])('installs the browser SDK with $name', async ({ trackerUrl, collectKey, response }) => {
  serveWorkspace({ ...workspace, trackerUrl, collectKey })

  const scripts: string[] = []
  const events: { url: string; key: string | null; body: unknown }[] = []
  worker.use(
    http.get('https://forms.sphericon.test/t.js', ({ request }) => {
      scripts.push(request.url)
      return new HttpResponse(browserSdk, { headers: { 'Content-Type': 'application/javascript' } })
    }),
    http.get('https://forms.sphericon.test/forms/config', ({ request }) => {
      expect(new URL(request.url).searchParams.get('key')).toBe(collectKey)
      return HttpResponse.json({ requireTrackerConsent: false, forms: [] })
    }),
    http.post(`${trackerUrl}/collect/events`, async ({ request }) => {
      events.push({
        url: request.url,
        key: request.headers.get('x-collect-key'),
        body: await request.json(),
      })
      return response()
    }),
  )

  const { screen } = await renderWithRouter(<WebsiteSourcePage />, TRACKING_ROUTE)
  const line = screen.getByText(/_omq\.push\(\['init'/)
  await expect.element(line).toBeInTheDocument()
  const snippet = line.element().closest('pre')?.textContent
  expect(snippet).toContain('</script>')

  const customer = document.createElement('iframe')
  customer.srcdoc = `${snippet}<script>window._omq.push(['track', 'site.opened'])</script>`
  document.body.append(customer)
  try {
    await expect
      .poll(() => events[0])
      .toEqual({
        url: `${trackerUrl}/collect/events`,
        key: collectKey,
        body: { events: [expect.objectContaining({ action: 'site.opened' })] },
      })
    expect(scripts).toEqual(['https://forms.sphericon.test/t.js'])
  } finally {
    customer.remove()
  }
})

function customerForm(customer: HTMLIFrameElement) {
  return customer.contentDocument?.body.querySelector('div')?.shadowRoot?.querySelector('dialog')
}

test('submits a form from the installed snippet while the Tracking origin is blocked', async () => {
  const formOrigin = 'https://forms.sphericon.test'
  const trackerUrl = 'https://tracking-blocked.example'
  const collectKey = 'omck_forms_only'
  serveWorkspace({ ...workspace, trackerUrl, collectKey })

  const form = { id: '31', version: '42' }
  const submissions: unknown[] = []
  const loadedSolvers: string[] = []
  const trackingAttempts: string[] = []
  const salt = 'form-test-salt'
  const digest = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(salt + '0'))
  const challenge = Array.from(new Uint8Array(digest), (n) => n.toString(16).padStart(2, '0')).join(
    '',
  )
  const cors = { 'Access-Control-Allow-Origin': '*' }
  worker.use(
    http.get(
      `${formOrigin}/t.js`,
      () => new HttpResponse(browserSdk, { headers: { 'Content-Type': 'application/javascript' } }),
    ),
    http.get(`${formOrigin}/forms/config`, () =>
      HttpResponse.json({
        requireTrackerConsent: false,
        forms: [{ ...form, format: 'popup', audience: 'everyone', rules: {} }],
      }),
    ),
    http.get(
      `${formOrigin}/forms/display.js`,
      () =>
        new HttpResponse(formDisplay, {
          headers: { ...cors, 'Content-Type': 'application/javascript' },
        }),
    ),
    http.get(`${formOrigin}/forms/solver.js`, ({ request }) => {
      loadedSolvers.push(request.url)
      return new HttpResponse(formSolver, {
        headers: { ...cors, 'Content-Type': 'application/javascript' },
      })
    }),
    http.get(`${formOrigin}/forms/content`, () =>
      HttpResponse.json({
        ...form,
        content: formTestDocument('Join our newsletter', signupFields),
      }),
    ),
    http.get(`${formOrigin}/forms/challenge`, () =>
      HttpResponse.json({
        algorithm: 'SHA-256',
        salt,
        challenge,
        signature: 'test',
        maxNumber: 0,
        expiresIn: 3600,
      }),
    ),
    http.post(`${formOrigin}/forms/submissions`, async ({ request }) => {
      submissions.push(await request.json())
      return HttpResponse.json({ outcome: 'accepted' })
    }),
    http.post(`${trackerUrl}/collect/events`, ({ request }) => {
      trackingAttempts.push(request.url)
      return HttpResponse.error()
    }),
  )

  const { screen } = await renderWithRouter(<WebsiteSourcePage />, TRACKING_ROUTE)
  const line = screen.getByText(/_omq\.push\(\['init'/)
  await expect.element(line).toBeInTheDocument()
  const snippet = line.element().closest('pre')?.textContent
  const customer = document.createElement('iframe')
  customer.srcdoc = `<style>dialog,button { display: none !important }</style>${snippet}<script>window._omq.push(['track', 'site.opened'])</script>`
  document.body.append(customer)
  try {
    await expect.poll(() => trackingAttempts).toEqual([`${trackerUrl}/collect/events`])
    await expect.poll(() => customerForm(customer)?.open).toBe(true)
    // The proof is prepared as soon as the form shows.
    await expect.poll(() => loadedSolvers).toEqual([`${formOrigin}/forms/solver.js`])
    const popup = customerForm(customer)
    const email = popup?.querySelector<HTMLInputElement>('input[type=email]')
    const submit = popup?.querySelector<HTMLButtonElement>('button[type=submit]')
    assert(email)
    assert(submit)
    expect(getComputedStyle(submit).display).toBe('inline-block')
    email.value = 'reader@example.com'
    submit.click()
    await expect
      .poll(() => submissions)
      .toEqual([
        expect.objectContaining({
          ...form,
          key: collectKey,
          email: 'reader@example.com',
        }),
      ])
    expect(submissions[0]).not.toHaveProperty('permission')
    expect(loadedSolvers).toEqual([`${formOrigin}/forms/solver.js`])
    await expect.poll(() => customerForm(customer)?.textContent).toContain('Thank you.')
  } finally {
    customer.remove()
  }
})

test('links to Domains for the Tracking domain only when the Instance offers one', async () => {
  serveWorkspace()

  const { screen } = await renderWithRouter(<WebsiteSourcePage />, TRACKING_ROUTE)

  await expect.element(screen.getByText(/s\.async = true/)).toBeInTheDocument()
  await expect.element(screen.getByRole('link', { name: 'Domains' })).not.toBeInTheDocument()
})

test('the Tracking domain is set up on Domains, which the page links to', async () => {
  serveTrackingDomains([trackingDomain()])

  const { screen } = await renderWithRouter(<WebsiteSourcePage />, TRACKING_ROUTE)

  await expect
    .element(screen.getByText('The tracking domain is set up on', { exact: false }))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Domains' }))
    .toHaveAttribute('href', '/workspaces/101/settings/domains')
  await expect
    .element(screen.getByRole('heading', { name: 'Tracking domain' }))
    .not.toBeInTheDocument()
})

test('loads the snippet from the Form host when a Tracking domain serves', async () => {
  serveTrackingDomains([
    trackingDomain({ servingState: 'serving', servedAt: '2026-01-02T00:00:00Z' }),
  ])

  const { screen } = await renderWithRouter(<WebsiteSourcePage />, TRACKING_ROUTE)

  await expect
    .element(screen.getByText(/s\.src = "https:\/\/forms\.sphericon\.test\/t\.js"/))
    .toBeInTheDocument()
  await expect.element(screen.getByText(/baseUrl: "https:\/\/t\.acme\.test"/)).toBeInTheDocument()
  await expect
    .element(screen.getByText(/curl -X POST "https:\/\/t\.acme\.test\/collect\/events"/))
    .toBeInTheDocument()
})

test('uses the Instance tracker origin while the current Tracking domain does not serve', async () => {
  serveTrackingDomains([trackingDomain({ servingState: 'dns_verified' })])

  const { screen } = await renderWithRouter(<WebsiteSourcePage />, TRACKING_ROUTE)

  await expect
    .element(screen.getByText(/baseUrl: "https:\/\/t\.sphericon\.test"/))
    .toBeInTheDocument()
})

test('shows the latest accepted website event and links to Website activity', async () => {
  serveWorkspace()
  const receivedAt = '2026-01-02T12:00:00Z'
  worker.use(
    getSiteLiveEventsListMockHandler(
      page([
        {
          id: testId(1),
          requestId: 'website-request',
          receivedAt,
          source: 'browser',
          call: 'event',
          action: 'page.view',
          outcome: 'accepted',
          reason: '',
          payload: null,
          identityTokenPresent: false,
          identityVerification: '',
        },
      ]),
    ),
  )

  const { screen } = await renderWithRouter(<WebsiteSourcePage />, TRACKING_ROUTE)

  await expect.element(screen.getByText('Website events observed')).toBeVisible()
  await expect.element(screen.getByRole('time')).toHaveAttribute('datetime', receivedAt)
  const link = screen.getByRole('link', { name: 'Open Live Events' })
  await expect.element(link).toBeVisible()
  expect(linkTarget(link.element())).toMatchObject({
    path: '/workspaces/101/live-events',
    search: { source: 'browser' },
  })
})
