import { createHashHistory } from '@tanstack/react-router'
import { http, HttpResponse } from 'msw'
import { expect, onTestFinished, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import type {
  Permission,
  SendingDomainEnvelope,
  SendingDomainResource,
  CreateSendingDomainInput,
  UpdateSiteSendingDomainInput,
} from '../../generated/site-orval/models.ts'
import {
  getSiteSendingDomainsListMockHandler,
  getSiteSendingDomainsGetMockHandler,
} from '../../generated/site-orval/site-sending-domains/site-sending-domains.msw.ts'
import {
  getSiteSendingDomainsListUrl,
  getSiteSendingDomainsCreateUrl,
  getSiteSendingDomainsVerifyUrl,
  getSiteSendingDomainsDeleteUrl,
  getSiteSendingDomainsGetUrl,
  getSiteSendingDomainsUpdateUrl,
} from '../../generated/site-orval/site-sending-domains/site-sending-domains.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as domainsRoute } from '../../routes/workspaces/$workspaceId/settings/domains.tsx'
import { Route as newDomainRoute } from '../../routes/workspaces/$workspaceId/settings/domains/new.tsx'
import { answerOf } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { leaveBeforeAnswer } from '../../test/leaveBeforeAnswer.ts'
import { page, testId, TIMESTAMPS, workspace } from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import type { Screen } from '../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { NewSendingDomainModal } from './SendingDomainsSection.tsx'
import { DomainsPage } from './settings/domains.tsx'

const LIST = '/workspaces/101/settings/domains'
const NEW = `${LIST}/new`

async function renderDomains(
  permissions: Permission[] = ['sending_domains:manage'],
  initialPath = LIST,
) {
  worker.use(getSiteWorkspacesListMockHandler([workspace({ permissions })]))
  return renderWithRouter(<DomainsPage />, {
    ...routeMount(domainsRoute, { workspaceId: '101' }),
    initialPath,
    destinations: [{ route: newDomainRoute, ui: <NewSendingDomainModal /> }],
  })
}

function domain(over: Partial<SendingDomainResource> = {}): SendingDomainResource {
  return {
    id: testId(1),
    domain: 'mail.acme.com',
    dkimSelector: 'om1',
    defaultReplyTo: null,
    verified: false,
    dkimRecord: { type: 'TXT', host: 'om1._domainkey.mail.acme.com', value: 'v=DKIM1; p=KEY' },
    dmarcRecord: { type: 'TXT', host: '_dmarc.mail.acme.com', value: 'v=DMARC1; p=none' },
    envelopes: [],
    ...TIMESTAMPS,
    dmarcCheckedAt: null,
    dmarcFoundAt: null,
    lastCheckedAt: null,
    verifiedAt: null,
    verificationLostAt: null,
    discardedAt: null,
    ...over,
  }
}

const list = (items: SendingDomainResource[]) => getSiteSendingDomainsListMockHandler(page(items))

const detail = (record: SendingDomainResource = domain()) =>
  getSiteSendingDomainsGetMockHandler({ ...record, recommendSeparateMarketingDomain: false })

test('shows pending and verified domains', async () => {
  worker.use(list([domain(), domain({ id: testId(2), domain: 'ok.acme.com', verified: true })]))
  const { screen } = await renderDomains()

  await expect.element(screen.getByText('mail.acme.com')).toBeInTheDocument()
  await expectAccessible()
  await expect.element(screen.getByText('Pending', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Verified', { exact: true })).toBeInTheDocument()
})

test('searches domains beyond the first page and refreshes the filtered result', async () => {
  const primary = domain()
  const archive = domain({ id: testId(2), domain: 'archive.acme.com' })
  const pages = new Map([
    [null, { ...page([primary]), pageSize: 1, totalItems: 2, totalPages: 2 }],
    ['archive', page([archive])],
  ])
  const searches: (string | null)[] = []
  worker.use(
    http.get<{ workspaceId: string }>(
      getSiteSendingDomainsListUrl(':workspaceId'),
      ({ request }) => {
        const term = new URL(request.url).searchParams.get('search')
        searches.push(term)
        return HttpResponse.json(answerOf(pages, term))
      },
    ),
  )
  const { screen, router } = await renderDomains()
  await expect.element(screen.getByText(primary.domain)).toBeVisible()
  await screen.getByRole('textbox', { name: 'Search by domain' }).fill('archive')
  await expect.element(screen.getByText(archive.domain)).toBeVisible()
  expect(router.state.location.search).toMatchObject({ search: 'archive' })
  await screen.getByRole('button', { name: 'Refresh' }).click()
  await expect.poll(() => searches).toEqual([null, 'archive', 'archive'])
})

test('pages the domains through the route, keeping the page in the URL', async () => {
  const primary = domain()
  const archive = domain({ id: testId(2), domain: 'archive.acme.com' })
  const pages = new Map([
    ['1', { ...page([primary]), pageSize: 1, totalItems: 2, totalPages: 2 }],
    ['2', { ...page([archive]), page: 2, pageSize: 1, totalItems: 2, totalPages: 2 }],
  ])
  worker.use(
    http.get<{ workspaceId: string }>(getSiteSendingDomainsListUrl(':workspaceId'), ({ request }) =>
      HttpResponse.json(answerOf(pages, new URL(request.url).searchParams.get('page'))),
    ),
  )
  const { screen, router } = await renderDomains()

  await expect.element(screen.getByText(primary.domain)).toBeVisible()
  await screen.getByRole('button', { name: 'Next page' }).click()

  await expect.element(screen.getByText(archive.domain)).toBeVisible()
  expect(router.state.location.search).toMatchObject({ page: 2 })
})

test('offers a member the domains to read, without adding or managing them', async () => {
  worker.use(list([domain()]))
  const { screen } = await renderDomains([])

  await expect.element(screen.getByText('mail.acme.com')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Add sending domain' }))
    .not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'More actions' })).not.toBeInTheDocument()
})

test('shows a domain whose verification was lost apart from one never verified', async () => {
  worker.use(
    list([
      domain(),
      domain({
        id: testId(2),
        domain: 'lost.acme.com',
        verifiedAt: '2026-01-02T00:00:00Z',
        verificationLostAt: '2026-02-01T00:00:00Z',
      }),
    ]),
  )
  const { screen } = await renderDomains()

  await expect.element(screen.getByText('Pending', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Verification lost', { exact: true })).toBeInTheDocument()
})

test('Add, in the header and in the empty list, leads to the address of a new domain', async () => {
  worker.use(list([]))
  const { screen, router } = await renderDomains()
  await expect.element(screen.getByText('No sending domains yet')).toBeVisible()

  const links = screen.getByRole('link', { name: 'Add sending domain' })
  await expect.element(links.first()).toHaveAttribute('href', NEW)
  await expect.element(links.last()).toHaveAttribute('href', NEW)
  await links.last().click()

  await expect.element(screen.getByRole('dialog', { name: 'Add sending domain' })).toBeVisible()
  expect(router.state.location.pathname).toBe(NEW)
})

// Closing and leaving are the same for every dialog with an address (ADR 0348), and tested here.
test.each([
  [
    'the close button',
    async (screen: Screen) => {
      await screen.getByRole('button', { name: 'Close' }).click()
    },
  ],
  [
    'Escape',
    async () => {
      await userEvent.keyboard('{Escape}')
    },
  ],
])(
  '%s drops the typed domain without asking and returns to the list as it was searched',
  async (_, close) => {
    worker.use(list([domain()]))
    const { screen, router } = await renderDomains(
      ['sending_domains:manage'],
      `${NEW}?search=acme&page=2`,
    )
    const dialog = screen.getByRole('dialog', { name: 'Add sending domain' })
    await dialog.getByLabelText(/^Domain/).fill('half.typed')
    await expect.element(screen.getByText('mail.acme.com')).toBeInTheDocument()

    await close(screen)

    await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
    expect(router.state.location.pathname).toBe(LIST)
    expect(router.state.location.search).toEqual({ search: 'acme', page: 2 })
  },
)

// Opens the form over the list and types half a domain into it.
async function halfType(screen: Screen) {
  await screen.getByRole('link', { name: 'Add sending domain' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Add sending domain' })
  const domainField = dialog.getByLabelText(/^Domain/)
  await domainField.fill('half.typed')
  return domainField
}

// Asked before leaving, the person stays with what they typed.
async function stays(screen: Screen) {
  const question = screen.getByRole('dialog', { name: 'Leave without saving?' })
  await expect.element(question).toBeVisible()
  await question.getByRole('button', { name: 'Keep editing' }).click()
  await expect.element(question).not.toBeInTheDocument()
}

test('a link asks before a half-typed domain is left', async () => {
  worker.use(list([domain()]))
  const { screen, router } = await renderDomains()
  const domainField = await halfType(screen)

  void router.navigate({ to: '/workspaces/$workspaceId', params: { workspaceId: '101' } })

  await stays(screen)
  expect(router.state.location.pathname).toBe(NEW)
  await expect.element(domainField).toHaveValue('half.typed')
})

// The history in memory asks no blocker on Back, so this test takes the browser's, kept in the
// hash: the test page's own path stays.
test('Back asks before a half-typed domain is left', async () => {
  const url = window.location.href
  window.history.replaceState(window.history.state, '', `#${LIST}`)
  const history = createHashHistory()
  onTestFinished(() => {
    history.destroy()
    window.history.replaceState(window.history.state, '', url)
  })
  worker.use(
    list([domain()]),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['sending_domains:manage'] })]),
  )
  const { screen, router } = await renderWithRouter(<DomainsPage />, {
    ...routeMount(domainsRoute, { workspaceId: '101' }),
    history,
    destinations: [{ route: newDomainRoute, ui: <NewSendingDomainModal /> }],
  })
  const domainField = await halfType(screen)

  router.history.back()

  await stays(screen)
  expect(router.state.location.pathname).toBe(NEW)
  await expect.element(domainField).toHaveValue('half.typed')
})

test('Back after a domain is added does not return to the sent form', async () => {
  worker.use(
    list([domain()]),
    detail(),
    http.post<{ workspaceId: string }, CreateSendingDomainInput>(
      getSiteSendingDomainsCreateUrl(':workspaceId'),
      () => HttpResponse.json(domain(), { status: 201 }),
    ),
  )
  const { screen, router } = await renderDomains(['sending_domains:manage'], '/workspaces/101')
  await router.navigate({ to: newDomainRoute.to, params: { workspaceId: '101' } })
  const dialog = screen.getByRole('dialog', { name: 'Add sending domain' })
  await dialog.getByLabelText(/^Domain/).fill('mail.acme.com')
  await dialog.getByRole('button', { name: 'Add sending domain' }).click()
  await expect.poll(() => router.state.location.pathname).toBe(LIST)

  router.history.back()

  await expect.poll(() => router.state.location.pathname).toBe('/workspaces/101')
})

test('tells a member without the permission so at the address of a new domain', async () => {
  worker.use(list([domain()]))
  const { screen } = await renderDomains([], NEW)

  const dialog = screen.getByRole('dialog', { name: 'Add sending domain' })
  await expect
    .element(dialog.getByText('An Owner or Admin of this Workspace can give it', { exact: false }))
    .toBeVisible()
  await expect.element(dialog.getByRole('textbox')).not.toBeInTheDocument()
  await expectAccessible()
})

test('adds a domain', async () => {
  const bodies: unknown[] = []
  worker.use(
    list([]),
    detail(),
    http.post<{ workspaceId: string }, CreateSendingDomainInput>(
      getSiteSendingDomainsCreateUrl(':workspaceId'),
      recording(bodies, domain(), 201),
    ),
  )
  const { screen } = await renderDomains()

  await screen.getByRole('link', { name: 'Add sending domain' }).first().click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Domain/).fill(' mail.acme.com ')
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Add sending domain' }).click()

  // The domain goes as typed: the server trims it.
  await expect.poll(() => bodies).toEqual([{ domain: ' mail.acme.com ', defaultReplyTo: null }])
})

test('waits for the check, then says the domain is verified', async () => {
  let verified = false
  worker.use(
    list([domain()]),
    http.post<{ workspaceId: string; sendingDomainId: string }>(
      getSiteSendingDomainsVerifyUrl(':workspaceId', ':sendingDomainId'),
      () => {
        verified = true
        return HttpResponse.json(domain({ verified: true }))
      },
    ),
  )
  const { screen } = await renderDomains()

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Verify' }).click()

  await expect.poll(() => verified).toBe(true)
  await expect.element(screen.getByText('Domain verified')).toBeInTheDocument()
})

test('says the domain is not verified yet when the check finds no record', async () => {
  worker.use(
    list([domain()]),
    http.post<{ workspaceId: string; sendingDomainId: string }>(
      getSiteSendingDomainsVerifyUrl(':workspaceId', ':sendingDomainId'),
      () => HttpResponse.json(domain()),
    ),
  )
  const { screen } = await renderDomains()

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Verify' }).click()

  await expect.element(screen.getByText('Not verified yet')).toBeInTheDocument()
})

// The confirmation of the listed domain's delete, opened from its row.
async function openDelete(screen: Screen) {
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Delete' }).click()
  return screen.getByRole('dialog')
}

// Deleting is for good, so the person types the domain before the button enables.
async function confirmDelete(screen: Screen) {
  const dialog = await openDelete(screen)
  await expect.element(dialog.getByText(/cannot be restored/)).toBeInTheDocument()
  await expectAccessible()
  await dialog.getByLabelText('Type mail.acme.com to confirm').fill('mail.acme.com')
  await dialog.getByRole('button', { name: 'Delete' }).click()
}

test('names the DKIM record to remove from DNS before a domain is deleted', async () => {
  // A host wider than the dialog stays readable from the keyboard.
  const host = 'sphericon._domainkey.notifications.marketing.very-long-company-name.example.com'
  worker.use(list([domain({ dkimRecord: { type: 'TXT', host, value: 'v=DKIM1; p=KEY' } })]))
  const { screen } = await renderDomains()

  const dialog = await openDelete(screen)

  await expect.element(dialog.getByText(host, { exact: true })).toBeVisible()
  await expectAccessible()
})

test('deletes a domain once it is typed', async () => {
  let deleted = false
  worker.use(
    list([domain()]),
    http.delete<{ workspaceId: string; sendingDomainId: string }>(
      getSiteSendingDomainsDeleteUrl(':workspaceId', ':sendingDomainId'),
      () => {
        deleted = true
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )
  const { screen } = await renderDomains()

  await confirmDelete(screen)

  await expect.poll(() => deleted).toBe(true)
  await expect.element(screen.getByText('Domain deleted')).toBeInTheDocument()
})

test('a domain that live work sends from is not deleted and the work is named', async () => {
  worker.use(
    list([domain()]),
    http.delete<{ workspaceId: string; sendingDomainId: string }>(
      getSiteSendingDomainsDeleteUrl(':workspaceId', ':sendingDomainId'),
      () =>
        siteRefusal(409, {
          fields: {},
          usedBy: [{ kind: 'automation', id: testId(3), name: 'Welcome series' }],
        }),
    ),
  )
  const { screen } = await renderDomains()

  await confirmDelete(screen)

  await expect.element(screen.getByText('Failed to delete the domain')).toBeInTheDocument()
  await expect.element(screen.getByText(/Automation "Welcome series"/)).toBeInTheDocument()
})

test('clicking a domain row opens its DNS records in a modal', async () => {
  worker.use(detail(), list([domain()]))
  const { screen } = await renderDomains()

  await screen.getByText('mail.acme.com').click()

  await expect.element(screen.getByText('om1._domainkey.mail.acme.com')).toBeInTheDocument()
  await expect.element(screen.getByText('v=DMARC1; p=none', { exact: true })).toBeInTheDocument()
  // A pending domain says nothing of bulk-readiness yet.
  await expect.element(screen.getByText(/bulk-ready/i)).not.toBeInTheDocument()
  await expectAccessible()
})

test('the domain detail shows marketing advice while it applies', async () => {
  let recommended = true
  worker.use(
    list([domain()]),
    http.get<{ workspaceId: string; sendingDomainId: string }>(
      getSiteSendingDomainsGetUrl(':workspaceId', ':sendingDomainId'),
      () => HttpResponse.json({ ...domain(), recommendSeparateMarketingDomain: recommended }),
    ),
    http.post<{ workspaceId: string; sendingDomainId: string }>(
      getSiteSendingDomainsVerifyUrl(':workspaceId', ':sendingDomainId'),
      () => HttpResponse.json(domain()),
    ),
  )
  const { screen } = await renderDomains()

  await screen.getByText('mail.acme.com').click()
  const dialog = screen.getByRole('dialog')
  const advice = dialog.getByText('Use a separate sending domain for marketing email')
  await expect.element(advice).toBeVisible()
  await expectAccessible()

  recommended = false
  await dialog.getByRole('button', { name: 'Verify now' }).click()

  await expect.element(advice).not.toBeInTheDocument()
  await expect.element(dialog.getByText('om1._domainkey.mail.acme.com')).toBeVisible()
  await expectAccessible()
})

const checked = {
  verified: true,
  lastCheckedAt: '2026-02-01T00:00:00Z',
  dmarcCheckedAt: '2026-02-01T00:00:00Z',
}

test.each([
  ['a found record', { ...checked, dmarcFoundAt: '2026-01-15T00:00:00Z' }, 'Bulk-ready'],
  ['no record found', checked, 'Not bulk-ready'],
])('says next to the DMARC record when the last check found %s', async (_, over, badge) => {
  worker.use(list([domain(over)]), detail(domain(over)))
  const { screen } = await renderDomains()

  await screen.getByText('mail.acme.com').click()

  await expect.element(screen.getByText(badge, { exact: true })).toBeInTheDocument()
})

test('shows the records of a domain right after it is added', async () => {
  let items: SendingDomainResource[] = []
  worker.use(
    detail(),
    http.get<{ workspaceId: string }>(getSiteSendingDomainsListUrl(':workspaceId'), () =>
      HttpResponse.json({
        items,
        page: 1,
        pageSize: 20,
        totalItems: items.length,
        totalPages: 1,
      }),
    ),
    http.post<{ workspaceId: string }, CreateSendingDomainInput>(
      getSiteSendingDomainsCreateUrl(':workspaceId'),
      () => {
        items = [domain()]
        return HttpResponse.json(domain(), { status: 201 })
      },
    ),
  )
  const { screen } = await renderDomains()

  await screen.getByRole('link', { name: 'Add sending domain' }).first().click()
  await screen
    .getByRole('dialog')
    .getByLabelText(/^Domain/)
    .fill('mail.acme.com')
  await screen.getByRole('dialog').getByRole('button', { name: 'Add sending domain' }).click()

  await expect.element(screen.getByText('om1._domainkey.mail.acme.com')).toBeInTheDocument()
})

test('verifies a domain from its records modal and offers the agent prompt', async () => {
  let verified = false
  worker.use(
    detail(),
    list([domain()]),
    http.post<{ workspaceId: string; sendingDomainId: string }>(
      getSiteSendingDomainsVerifyUrl(':workspaceId', ':sendingDomainId'),
      () => {
        verified = true
        return HttpResponse.json(domain())
      },
    ),
  )
  const { screen } = await renderDomains()

  await screen.getByText('mail.acme.com').click()
  await screen.getByRole('tab', { name: 'Prompt for agent' }).click()
  const prompt = screen.getByRole('tabpanel', { name: 'Prompt for agent' })
  await expect.element(prompt).toMatchTextContent('Set up the Sending domain mail.acme.com')
  await expect.element(prompt).toMatchTextContent('- TXT _dmarc.mail.acme.com -> v=DMARC1; p=none')
  await expect
    .element(screen.getByRole('button', { name: 'Copy prompt for agent' }))
    .toBeInTheDocument()
  await screen.getByRole('button', { name: 'Verify now' }).click()

  await expect.poll(() => verified).toBe(true)
})

function envelope(over: Partial<SendingDomainEnvelope> = {}): SendingDomainEnvelope {
  return {
    integrationId: testId(11),
    integrationName: 'Amazon SES',
    provider: 'ses',
    state: 'provider_default',
    records: [],
    mailFrom: null,
    permissionNeeded: null,
    checkedAt: '2026-02-01T00:00:00Z',
    ...over,
  }
}

test('shows each integration’s envelope and checks the recommended MAIL FROM records', async () => {
  const record = domain({
    envelopes: [
      envelope({
        integrationId: testId(11),
        integrationName: 'Relay',
        provider: 'smtp',
        state: 'set_at_provider',
        checkedAt: null,
      }),
      envelope({
        integrationId: testId(12),
        integrationName: 'SES default',
        records: [
          {
            type: 'MX',
            host: 'mailfrom.mail.acme.com',
            value: '10 feedback-smtp.eu-west-1.amazonses.com',
            found: true,
          },
          {
            type: 'TXT',
            host: 'mailfrom.mail.acme.com',
            value: 'v=spf1 include:amazonses.com ~all',
            found: false,
          },
        ],
      }),
      envelope({
        integrationId: testId(13),
        integrationName: 'Journal sender',
        provider: 'fixture-journal',
        state: 'custom',
        mailFrom: { domain: 'bounce.mail.acme.com', status: 'failed', onMxFailure: 'reject' },
        records: [
          {
            type: 'MX',
            host: 'bounce.mail.acme.com',
            value: '25 mx.journal.example',
            found: null,
          },
        ],
      }),
      envelope({
        integrationId: testId(14),
        integrationName: 'SES locked',
        state: 'unknown',
        permissionNeeded: 'ses:GetEmailIdentity',
      }),
    ],
  })
  worker.use(list([record]), detail(record))
  const { screen } = await renderDomains()

  await screen.getByText('mail.acme.com').click()

  await expect.element(screen.getByText('Relay', { exact: true })).toBeInTheDocument()
  await expect
    .element(
      screen.getByText('The envelope and its SPF are configured at the provider', { exact: true }),
    )
    .toBeInTheDocument()
  await expect.element(screen.getByText(/sends with its own MAIL FROM domain/)).toBeInTheDocument()
  await expect
    .element(screen.getByText('Custom MAIL FROM: bounce.mail.acme.com'))
    .toBeInTheDocument()
  await expect.element(screen.getByText('Failed', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText(/the provider rejects the send/)).toBeInTheDocument()
  await expect
    .element(screen.getByText(/credentials have ses:GetEmailIdentity/))
    .toBeInTheDocument()
  await expect
    .element(screen.getByText('Recommended MAIL FROM: mailfrom.mail.acme.com'))
    .toBeInTheDocument()
  await expect.element(screen.getByText('Found in DNS')).toBeInTheDocument()
  await expect.element(screen.getByText('Missing from DNS')).toBeInTheDocument()
  await expect.element(screen.getByText('DNS lookup unavailable')).toBeInTheDocument()
  await expect
    .element(screen.getByText('25 mx.journal.example', { exact: true }))
    .toBeInTheDocument()
  await expect
    .element(screen.getByText('10 feedback-smtp.eu-west-1.amazonses.com', { exact: true }))
    .toBeInTheDocument()
  await expect
    .element(screen.getByText('v=spf1 include:amazonses.com ~all', { exact: true }))
    .toBeInTheDocument()
  await screen.getByRole('tab', { name: 'Prompt for agent' }).click()
  const prompt = screen.getByRole('tabpanel', { name: 'Prompt for agent' })
  await expect
    .element(prompt)
    .toMatchTextContent('ask them to set mailfrom.mail.acme.com at the provider')
  await expect
    .element(prompt)
    .toMatchTextContent('MX mailfrom.mail.acme.com -> 10 feedback-smtp.eu-west-1.amazonses.com')
  await expect
    .element(prompt)
    .toMatchTextContent('TXT mailfrom.mail.acme.com -> v=spf1 include:amazonses.com ~all')
})

test("says no email integration sends the domain's mail when there is none", async () => {
  worker.use(detail(), list([domain()]))
  const { screen } = await renderDomains()

  await screen.getByText('mail.acme.com').click()

  await expect
    .element(screen.getByText("No email integration sends this domain's mail yet"))
    .toBeInTheDocument()
})

test('shows each domain’s default reply-to, or that it has none', async () => {
  worker.use(
    list([
      domain({ defaultReplyTo: 'help@acme.com' }),
      domain({ id: testId(2), domain: 'b.acme.com' }),
    ]),
  )
  const { screen } = await renderDomains()

  await expect.element(screen.getByText('help@acme.com', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('-', { exact: true })).toBeInTheDocument()
})

test('a member sees the default reply-to but no way to edit it', async () => {
  worker.use(list([domain({ defaultReplyTo: 'help@acme.com' })]))
  const { screen } = await renderDomains([])

  await expect.element(screen.getByText('help@acme.com', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'More actions' })).not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Edit reply-to' }))
    .not.toBeInTheDocument()
})

test('adds a domain with its default reply-to', async () => {
  const bodies: unknown[] = []
  worker.use(
    list([]),
    detail(),
    http.post<{ workspaceId: string }, CreateSendingDomainInput>(
      getSiteSendingDomainsCreateUrl(':workspaceId'),
      recording(bodies, domain(), 201),
    ),
  )
  const { screen } = await renderDomains()

  await screen.getByRole('link', { name: 'Add sending domain' }).first().click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Domain/).fill('mail.acme.com')
  await dialog.getByLabelText('Default reply-to').fill('help@acme.com')
  await dialog.getByRole('button', { name: 'Add sending domain' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([{ domain: 'mail.acme.com', defaultReplyTo: 'help@acme.com' }])
})

test('a manager sets the default reply-to and clears it again', async () => {
  const bodies: unknown[] = []
  worker.use(
    list([domain({ defaultReplyTo: 'old@acme.com' })]),
    http.put<{ workspaceId: string; sendingDomainId: string }, UpdateSiteSendingDomainInput>(
      getSiteSendingDomainsUpdateUrl(':workspaceId', ':sendingDomainId'),
      recording(bodies, domain()),
    ),
  )
  const { screen } = await renderDomains()

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Edit reply-to' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText('Default reply-to').fill('new@acme.com')
  await dialog.getByRole('button', { name: 'Save' }).click()
  await expect.poll(() => bodies).toEqual([{ defaultReplyTo: 'new@acme.com' }])

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Edit reply-to' }).click()
  await screen.getByRole('dialog').getByLabelText('Default reply-to').fill('')
  await screen.getByRole('dialog').getByRole('button', { name: 'Save' }).click()
  await expect
    .poll(() => bodies)
    .toEqual([{ defaultReplyTo: 'new@acme.com' }, { defaultReplyTo: null }])
})

test('an address that is not valid shows the field’s error and sends nothing', async () => {
  const bodies: unknown[] = []
  worker.use(
    list([domain()]),
    http.put<{ workspaceId: string; sendingDomainId: string }, UpdateSiteSendingDomainInput>(
      getSiteSendingDomainsUpdateUrl(':workspaceId', ':sendingDomainId'),
      recording(bodies, domain()),
    ),
  )
  const { screen } = await renderDomains()

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Edit reply-to' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText('Default reply-to').fill('not an address')
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect.element(dialog.getByText(/email/i).first()).toBeInTheDocument()
  expect(bodies).toEqual([])
})

test('names a custom MAIL FROM whose DNS records go with it, once for the integrations that share it', async () => {
  const mailFrom = {
    domain: 'bounce.mail.acme.com',
    status: 'success',
    onMxFailure: 'reject',
  } as const
  worker.use(
    list([
      domain({
        envelopes: [
          envelope({ state: 'custom', mailFrom }),
          envelope({ integrationId: testId(12), state: 'custom', mailFrom }),
        ],
      }),
    ]),
  )
  const { screen } = await renderDomains()

  const dialog = await openDelete(screen)

  await expect.element(dialog.getByText('bounce.mail.acme.com', { exact: true })).toBeVisible()
  await expectAccessible()
})

test('says nothing of a MAIL FROM that is only recommended', async () => {
  const host = 'mailfrom.mail.acme.com'
  worker.use(
    list([
      domain({
        envelopes: [
          envelope({
            records: [{ type: 'MX', host, value: '10 feedback-smtp.example.com', found: false }],
          }),
        ],
      }),
    ]),
  )
  const { screen } = await renderDomains()

  const dialog = await openDelete(screen)

  await expect.element(dialog.getByText('om1._domainkey.mail.acme.com')).toBeVisible()
  await expect.element(dialog.getByText(/MAIL FROM/)).not.toBeInTheDocument()
  await expect.element(dialog.getByText(host)).not.toBeInTheDocument()
})

test('a success that arrives after the person left does not pull them back', async () => {
  worker.use(list([]), detail())
  const gate = requestGate()
  worker.use(
    http.post(getSiteSendingDomainsCreateUrl('101'), async () => {
      await gate.hold()
      return HttpResponse.json(domain(), { status: 201 })
    }),
  )
  const { screen, router, queryClient } = await renderDomains(['sending_domains:manage'], NEW)
  const dialog = screen.getByRole('dialog', { name: 'Add sending domain' })
  await dialog.getByLabelText(/^Domain/).fill('mail.acme.com')
  await dialog.getByRole('button', { name: 'Add sending domain' }).click()
  await leaveBeforeAnswer({ gate, router, queryClient })
  expect(router.state.location.pathname).toBe('/elsewhere')
})

test.each([
  ['the header', 0],
  ['the empty list', 1],
])('Add in %s leaves the page under the dialog where it was scrolled', async (_, position) => {
  worker.use(list([]))
  const { screen } = await renderDomains()
  await expect.element(screen.getByText('No sending domains yet')).toBeVisible()
  document.body.style.minHeight = '300vh'
  onTestFinished(() => {
    document.body.style.minHeight = ''
    window.scrollTo(0, 0)
  })
  window.scrollTo(0, 200)

  // A click of the DOM's own: the browser driver's would scroll the link into view first.
  const link = screen.getByRole('link', { name: 'Add sending domain' }).nth(position).element()
  link.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true }))

  await expect.element(screen.getByRole('dialog', { name: 'Add sending domain' })).toBeVisible()
  expect(window.scrollY).toBe(200)
})
