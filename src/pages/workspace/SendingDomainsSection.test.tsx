import { createHashHistory } from '@tanstack/react-router'
import type { RouterHistory } from '@tanstack/react-router'
import { http, HttpResponse } from 'msw'
import { expect, onTestFinished, test } from 'vitest'

import type {
  Permission,
  SendingDomainEnvelope,
  SendingDomainResource,
  UpdateSiteSendingDomainInput,
} from '../../generated/site-orval/models.ts'
import {
  getSiteSendingDomainsListMockHandler,
  getSiteSendingDomainsGetMockHandler,
} from '../../generated/site-orval/site-sending-domains/site-sending-domains.msw.ts'
import {
  getSiteSendingDomainsVerifyUrl,
  getSiteSendingDomainsDeleteUrl,
  getSiteSendingDomainsUpdateUrl,
} from '../../generated/site-orval/site-sending-domains/site-sending-domains.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as domainsRoute } from '../../routes/workspaces/$workspaceId/settings/domains.tsx'
import { Route as newDomainRoute } from '../../routes/workspaces/$workspaceId/settings/domains/new.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { sendingDomain as domain, page, testId, workspace } from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import type { Screen } from '../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, routePath } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { NewSendingDomainModal } from './SendingDomainsSection.tsx'
import { DomainsPage } from './settings/domains.tsx'

const LIST = routePath(domainsRoute, { workspaceId: '101' })
const NEW = routePath(newDomainRoute, { workspaceId: '101' })

async function renderDomains(
  permissions: Permission[] = ['sending_domains:manage'],
  initialPath = LIST,
  history?: RouterHistory,
) {
  worker.use(getSiteWorkspacesListMockHandler([workspace({ permissions })]))
  return renderWithRouter(<DomainsPage />, {
    ...routeMount(domainsRoute, { workspaceId: '101' }),
    initialPath,
    // Absent, the render's own history in memory starts at `initialPath`.
    ...(history && { history }),
    destinations: [{ route: newDomainRoute, ui: <NewSendingDomainModal /> }],
  })
}

const list = (items: SendingDomainResource[]) => getSiteSendingDomainsListMockHandler(page(items))

const detail = (record: SendingDomainResource = domain()) =>
  getSiteSendingDomainsGetMockHandler({ ...record, recommendSeparateMarketingDomain: false })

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
  worker.use(list([domain()]))
  const { screen, router } = await renderDomains(['sending_domains:manage'], LIST, history)
  const domainField = await halfType(screen)

  router.history.back()

  await stays(screen)
  expect(router.state.location.pathname).toBe(NEW)
  await expect.element(domainField).toHaveValue('half.typed')
})

// An action of the listed domain's row menu.
async function chooseRowAction(screen: Screen, name: string) {
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name }).click()
}

// The confirmation of the listed domain's delete, opened from its row.
async function openDelete(screen: Screen) {
  await chooseRowAction(screen, 'Delete')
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

  await chooseRowAction(screen, 'Edit reply-to')
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText('Default reply-to').fill('new@acme.com')
  await dialog.getByRole('button', { name: 'Save' }).click()
  await expect.poll(() => bodies).toEqual([{ defaultReplyTo: 'new@acme.com' }])

  await chooseRowAction(screen, 'Edit reply-to')
  await screen.getByRole('dialog').getByLabelText('Default reply-to').fill('')
  await screen.getByRole('dialog').getByRole('button', { name: 'Save' }).click()
  await expect
    .poll(() => bodies)
    .toEqual([{ defaultReplyTo: 'new@acme.com' }, { defaultReplyTo: null }])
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
