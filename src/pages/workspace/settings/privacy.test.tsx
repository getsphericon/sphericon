import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import type {
  SiteWorkspaceResource,
  SitePrivacyLookupInput,
  SitePrivacyErasureInput,
  SitePrivacyRequestInput,
} from '../../../generated/site-orval/models.ts'
import { getSitePrivacyLookupsCreateMockHandler } from '../../../generated/site-orval/site-contacts/site-contacts.msw.ts'
import {
  getSitePrivacyLookupsCreateUrl,
  getSitePrivacyDataExportsCreateUrl,
  getSitePrivacyErasuresCreateUrl,
} from '../../../generated/site-orval/site-contacts/site-contacts.ts'
import {
  getSiteWorkspacesGetConfirmationEmailMockHandler,
  getSiteWorkspacesGetEngagementTrackingDefaultMockHandler,
  getSiteWorkspacesGetVerifiedAddressRuleMockHandler,
  getSiteWorkspacesListMockHandler,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as privacyRoute } from '../../../routes/workspaces/$workspaceId/settings/privacy.tsx'
import { recordDownloads } from '../../../test/downloads.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { contactExport, holdings, workspace as workspacePayload } from '../../../test/payloads.ts'
import type { Screen } from '../../../test/renderWithProviders.tsx'
import { appShell, renderApp, renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { PrivacyPage } from './privacy.tsx'

const PRIVACY_ROUTE = routeMount(privacyRoute, { workspaceId: '101' })

const workspace: SiteWorkspaceResource = workspacePayload({
  postalAddress: null,
  permissions: ['contacts:erase'],
  mcpUrl: 'https://mcp.sphericon.test/',
})

const held = holdings({
  contactHeld: true,
  events: 12,
  deliveryRecords: 3,
  unsubscribes: 1,
  suppressions: 2,
  capturedMessages: 4,
})

beforeEach(() => {
  worker.use(
    getSiteWorkspacesGetEngagementTrackingDefaultMockHandler({
      engagementTrackingDefault: 'track',
      revision: 1,
    }),
  )
})

// Looks the address up in the lookup's modal, opening it first when it is closed.
async function lookUp(screen: Screen, address: string) {
  const field = screen.getByLabelText('Email address or phone number')
  if (field.query() === null) {
    await screen.getByRole('button', { name: 'Look up an address' }).click()
  }
  await field.fill(address)
  await screen.getByRole('button', { name: 'Look up', exact: true }).click()
}

// Confirms an Erase in its confirmation, which opens over the lookup's modal.
async function confirmErase(screen: Screen) {
  await screen
    .getByRole('dialog', { name: /^Erase / })
    .getByRole('button', { name: 'Erase' })
    .click()
}

test('the lookup opens in a modal, and closing it drops the address and its result', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    getSitePrivacyLookupsCreateMockHandler(held),
  )

  const { screen } = await renderWithRouter(<PrivacyPage />, PRIVACY_ROUTE)
  await lookUp(screen, 'alice@example.com')
  await expect
    .element(screen.getByRole('dialog', { name: 'Look up an address' }).getByText('Contact: held'))
    .toBeVisible()

  await screen.getByRole('dialog').getByRole('button', { name: 'Close' }).click()
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Look up an address' }).click()

  await expect.element(screen.getByLabelText('Email address or phone number')).toHaveValue('')
  await expect.element(screen.getByText('Contact: held')).not.toBeInTheDocument()
})

test('an address nothing holds says so, and can be erased all the same', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    getSitePrivacyLookupsCreateMockHandler(holdings()),
  )

  const { screen } = await renderWithRouter(<PrivacyPage />, PRIVACY_ROUTE)
  await lookUp(screen, 'nobody@example.com')

  await expect.element(screen.getByText('Nothing is held for this address')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Erase' })).toBeEnabled()
})

test('a found Contact can be exported by the looked-up address', async () => {
  const saved = recordDownloads()
  const asked: (string | null)[] = []
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    getSitePrivacyLookupsCreateMockHandler(held),
    http.post<{ workspaceId: string }, SitePrivacyRequestInput>(
      getSitePrivacyDataExportsCreateUrl(':workspaceId'),
      async ({ request }) => {
        const { email } = await request.json()
        asked.push(email)
        return HttpResponse.json(contactExport(email), {
          headers: { 'Content-Disposition': 'attachment; filename="alice.json"' },
        })
      },
    ),
  )

  const { screen } = await renderWithRouter(<PrivacyPage />, PRIVACY_ROUTE)
  await lookUp(screen, 'Alice@Example.com')
  await screen.getByRole('button', { name: 'Export data' }).click()

  await expect.poll(() => saved).toEqual(['alice.json'])
  expect(asked).toEqual(['alice@example.com'])
})

test('without contacts:erase the requests are not offered and the verified address rule is shown', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([
      { ...workspace, role: 'member', permissions: [], requireVerifiedAddress: true },
    ]),
    getSiteWorkspacesGetVerifiedAddressRuleMockHandler({
      requireVerifiedAddress: true,
      heldBackAt: null,
      revision: 1,
    }),
  )

  const { screen } = await renderWithRouter(<PrivacyPage />, PRIVACY_ROUTE)

  await expect.element(screen.getByText(/Only owners and admins/)).toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Look up an address' }))
    .not.toBeInTheDocument()
  await expectAccessible()
})

test('Erase asks for a confirmation that says what is removed, anonymized and kept, then erases', async () => {
  const erased: (string | null)[] = []
  let current = held
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    http.post<{ workspaceId: string }, SitePrivacyLookupInput>(
      getSitePrivacyLookupsCreateUrl(':workspaceId'),
      () => Response.json(current),
    ),
    http.post<{ workspaceId: string }, SitePrivacyErasureInput>(
      getSitePrivacyErasuresCreateUrl(':workspaceId'),
      async ({ request }) => {
        const { address } = await request.json()
        erased.push(address)
        current = {
          ...held,
          contactHeld: false,
          events: 0,
          deliveryRecords: 0,
          capturedMessages: 0,
        }
        return new Response(null, { status: 204 })
      },
    ),
  )

  const { screen } = await renderWithRouter(<PrivacyPage />, PRIVACY_ROUTE)
  await lookUp(screen, 'Alice@Example.com')
  await screen.getByRole('button', { name: 'Erase' }).click()

  await expect.element(screen.getByText(/Erasure is permanent/)).toBeInTheDocument()
  await expectAccessible()
  await confirmErase(screen)

  await expect.element(screen.getByText('Erased', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Contact: none')).toBeInTheDocument()
  expect(erased).toEqual(['alice@example.com'])
})

// The app on the Privacy settings page as a link to one of its settings opens it.
async function openSetting(anchor: string) {
  worker.use(
    getSiteWorkspacesListMockHandler([workspacePayload({ permissions: ['workspace:update'] })]),
    ...appShell(),
    getSiteWorkspacesGetVerifiedAddressRuleMockHandler({
      requireVerifiedAddress: false,
      heldBackAt: null,
      revision: 1,
    }),
    getSiteWorkspacesGetConfirmationEmailMockHandler({
      fromEmail: '',
      fromName: '',
      subject: '',
      intro: '',
      buttonLabel: '',
      closing: '',
      defaults: {
        fromName: 'Acme',
        subject: 'Confirm your subscription to Acme',
        intro: 'You asked to receive email from Acme.',
        buttonLabel: 'Confirm my address',
        closing: 'If you did not ask for this, ignore this email.',
      },
      revision: 1,
    }),
  )
  return renderApp(`/workspaces/101/settings/privacy#${anchor}`)
}

// The URL the refusals for the missing confirmation email link to.
test('the link to the confirmation email opens the page with the setting and its form', async () => {
  const { screen } = await openSetting('confirmation-email')

  await expect
    .element(screen.getByRole('heading', { name: 'Confirmation email', level: 2 }))
    .toBeInViewport()
  await expectAccessible()
  await screen.getByRole('button', { name: 'Edit confirmation email' }).click()
  await expect
    .element(
      screen.getByRole('dialog', { name: 'Confirmation email' }).getByLabelText(/^From address/),
    )
    .toBeVisible()
  await expectAccessible()
})
