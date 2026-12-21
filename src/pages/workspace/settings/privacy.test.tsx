import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type {
  SiteWorkspaceResource,
  SitePrivacyLookupInput,
  SitePrivacyRequestInput,
} from '../../../generated/site-orval/models.ts'
import { getSitePrivacyLookupsCreateMockHandler } from '../../../generated/site-orval/site-contacts/site-contacts.msw.ts'
import {
  getSitePrivacyLookupsCreateUrl,
  getSitePrivacyDataExportsCreateUrl,
  getSitePrivacyErasuresCreateUrl,
} from '../../../generated/site-orval/site-contacts/site-contacts.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as privacyRoute } from '../../../routes/workspaces/$workspaceId/settings/privacy.tsx'
import { answerOf } from '../../../test/answers.ts'
import { recordDownloads } from '../../../test/downloads.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { holdings, testId, workspace as workspacePayload } from '../../../test/payloads.ts'
import type { Screen } from '../../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { siteRefusal } from '../../../test/siteRefusal.ts'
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

// The text of each cell of each row of the page's table, the header row's none.
function tableCells(screen: Screen): string[][] {
  return screen
    .getByRole('row')
    .elements()
    .map((row) => [...row.querySelectorAll('td')].map((cell) => cell.textContent.trim()))
}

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

test('contacts:erase looks up an address and sees what is held as counts', async () => {
  const asked: (string | null)[] = []
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    http.post<{ workspaceId: string }, SitePrivacyLookupInput>(
      getSitePrivacyLookupsCreateUrl(':workspaceId'),
      async ({ request }) => {
        const { address } = await request.json()
        asked.push(address)
        return Response.json(held)
      },
    ),
  )

  const { screen } = await renderWithRouter(<PrivacyPage />, PRIVACY_ROUTE)
  await lookUp(screen, '  Alice@Example.com ')

  await expect.element(screen.getByText('Contact: held')).toBeInTheDocument()
  await expectAccessible()
  await expect.element(screen.getByText('Events: 12')).toBeInTheDocument()
  await expect.element(screen.getByText('Delivery records: 3')).toBeInTheDocument()
  await expect.element(screen.getByText('Unsubscribes: 1')).toBeInTheDocument()
  await expect.element(screen.getByText('Suppressions: 2')).toBeInTheDocument()
  await expect.element(screen.getByText('Captured messages: 4')).toBeInTheDocument()
  expect(asked).toEqual(['alice@example.com'])
})

test('the lookup opens in a modal, and closing it drops the address and its result', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    getSitePrivacyLookupsCreateMockHandler(held),
  )

  const { screen } = await renderWithRouter(<PrivacyPage />, PRIVACY_ROUTE)
  await expect
    .element(screen.getByLabelText('Email address or phone number'))
    .not.toBeInTheDocument()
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

test('an address nothing holds says nothing is held', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    getSitePrivacyLookupsCreateMockHandler(holdings()),
  )

  const { screen } = await renderWithRouter(<PrivacyPage />, PRIVACY_ROUTE)
  await lookUp(screen, 'nobody@example.com')

  await expect.element(screen.getByText('Nothing is held for this address')).toBeInTheDocument()
})

test('a blank address is required, and nothing is looked up', async () => {
  const asked: (string | null)[] = []
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    http.post<{ workspaceId: string }, SitePrivacyLookupInput>(
      getSitePrivacyLookupsCreateUrl(':workspaceId'),
      async ({ request }) => {
        const { address } = await request.json()
        asked.push(address)
        return Response.json(held)
      },
    ),
  )

  const { screen } = await renderWithRouter(<PrivacyPage />, PRIVACY_ROUTE)
  await screen.getByRole('button', { name: 'Look up an address' }).click()
  await screen.getByRole('button', { name: 'Look up', exact: true }).click()

  await expect
    .element(screen.getByLabelText('Email address or phone number'))
    .toHaveAccessibleDescription('This field is required')
  expect(asked).toEqual([])
})

test('an address the server refuses shows its refusal under the field', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    http.post<{ workspaceId: string }, SitePrivacyLookupInput>(
      getSitePrivacyLookupsCreateUrl(':workspaceId'),
      () => siteRefusal(400, { fields: { address: 'not a valid email address or phone number' } }),
    ),
  )

  const { screen } = await renderWithRouter(<PrivacyPage />, PRIVACY_ROUTE)
  await lookUp(screen, 'not an address')

  await expect
    .element(screen.getByLabelText('Email address or phone number'))
    .toHaveAccessibleDescription('not a valid email address or phone number')
  await expect.element(screen.getByText('Could not look up the address')).not.toBeInTheDocument()
})

test('a failed lookup that names no field says why in a toast', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    http.post<{ workspaceId: string }, SitePrivacyLookupInput>(
      getSitePrivacyLookupsCreateUrl(':workspaceId'),
      () => siteRefusal(403, { fields: {}, form: 'your role may not look up contacts' }),
    ),
  )

  const { screen } = await renderWithRouter(<PrivacyPage />, PRIVACY_ROUTE)
  await lookUp(screen, 'alice@example.com')

  await expect.element(screen.getByText('Could not look up the address')).toBeInTheDocument()
  await expect.element(screen.getByText('your role may not look up contacts')).toBeInTheDocument()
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
        return HttpResponse.json(
          { id: testId(9) },
          { headers: { 'Content-Disposition': 'attachment; filename="alice.json"' } },
        )
      },
    ),
  )

  const { screen } = await renderWithRouter(<PrivacyPage />, PRIVACY_ROUTE)
  await lookUp(screen, 'Alice@Example.com')
  await screen.getByRole('button', { name: 'Export data' }).click()

  await expect.poll(() => saved).toEqual(['alice.json'])
  expect(asked).toEqual(['alice@example.com'])
})

test('Export is disabled when the address has no Contact', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    getSitePrivacyLookupsCreateMockHandler(holdings({ events: 4 })),
  )

  const { screen } = await renderWithRouter(<PrivacyPage />, PRIVACY_ROUTE)
  await lookUp(screen, 'ghost@example.com')

  await expect.element(screen.getByText('Contact: none')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Export data' })).toBeDisabled()
})

test('without contacts:erase the requests are not offered and confirmed opt-in is shown', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([
      { ...workspace, role: 'member', permissions: [], requireConfirmedOptIn: true },
    ]),
  )

  const { screen } = await renderWithRouter(<PrivacyPage />, PRIVACY_ROUTE)

  await expect.element(screen.getByText(/Only owners and admins/)).toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Look up an address' }))
    .not.toBeInTheDocument()
  await expect.element(screen.getByRole('heading', { name: 'Confirmed opt-in' })).toBeVisible()
  await expect
    .element(screen.getByText('On: email reaches an address only once it confirms'))
    .toBeVisible()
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
    http.post<{ workspaceId: string }, SitePrivacyRequestInput>(
      getSitePrivacyErasuresCreateUrl(':workspaceId'),
      async ({ request }) => {
        const { email } = await request.json()
        erased.push(email)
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
  await expect.element(screen.getByText(/anonymized/)).toBeInTheDocument()
  await expect
    .element(screen.getByText(/Unsubscribes and suppressions are kept/))
    .toBeInTheDocument()
  await expectAccessible()
  await confirmErase(screen)

  await expect.element(screen.getByText('Address erased')).toBeInTheDocument()
  await expect.element(screen.getByText('Contact: none')).toBeInTheDocument()
  expect(erased).toEqual(['alice@example.com'])
  await expect.element(screen.getByRole('button', { name: 'Erase' })).toBeDisabled()
})

test('after an Erase the lookup shows only the kept opt-outs and Erase is disabled', async () => {
  let current = held
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    http.post<{ workspaceId: string }, SitePrivacyLookupInput>(
      getSitePrivacyLookupsCreateUrl(':workspaceId'),
      () => Response.json(current),
    ),
    http.post<{ workspaceId: string }, SitePrivacyRequestInput>(
      getSitePrivacyErasuresCreateUrl(':workspaceId'),
      () => {
        current = holdings({ unsubscribes: 1, suppressions: 2 })
        return new Response(null, { status: 204 })
      },
    ),
  )

  const { screen } = await renderWithRouter(<PrivacyPage />, PRIVACY_ROUTE)
  await lookUp(screen, 'alice@example.com')
  await screen.getByRole('button', { name: 'Erase' }).click()
  await confirmErase(screen)

  await expect.element(screen.getByText('Contact: none')).toBeInTheDocument()
  await expect.element(screen.getByText('Events: 0')).toBeInTheDocument()
  await expect.element(screen.getByText('Delivery records: 0')).toBeInTheDocument()
  await expect.element(screen.getByText('Unsubscribes: 1')).toBeInTheDocument()
  await expect.element(screen.getByText('Suppressions: 2')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Erase' })).toBeDisabled()
})

test('Erase is enabled for delivery records alone and disabled when only opt-outs remain', async () => {
  // What a lookup finds for each address.
  const lookups = new Map<string | null, unknown>([
    ['records@example.com', holdings({ deliveryRecords: 2 })],
    ['kept@example.com', holdings({ unsubscribes: 1, suppressions: 1 })],
  ])
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    http.post<{ workspaceId: string }, SitePrivacyLookupInput>(
      getSitePrivacyLookupsCreateUrl(':workspaceId'),
      async ({ request }) => {
        const { address } = await request.json()
        return Response.json(answerOf(lookups, address))
      },
    ),
  )

  const { screen } = await renderWithRouter(<PrivacyPage />, PRIVACY_ROUTE)
  await lookUp(screen, 'records@example.com')
  await expect.element(screen.getByRole('button', { name: 'Erase' })).toBeEnabled()

  await lookUp(screen, 'kept@example.com')
  await expect.element(screen.getByText('Unsubscribes: 1')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Erase' })).toBeDisabled()
})

test('Erase is enabled for captured messages alone, shown as a count', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    getSitePrivacyLookupsCreateMockHandler(holdings({ capturedMessages: 2 })),
  )

  const { screen } = await renderWithRouter(<PrivacyPage />, PRIVACY_ROUTE)
  await lookUp(screen, 'tester@example.com')

  await expect.element(screen.getByText('Captured messages: 2')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Erase' })).toBeEnabled()
})

test('Erase is enabled for unsettled store orders alone, shown as a count', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    getSitePrivacyLookupsCreateMockHandler(holdings({ unsettledOrderDeliveries: 1 })),
  )

  const { screen } = await renderWithRouter(<PrivacyPage />, PRIVACY_ROUTE)
  await lookUp(screen, 'buyer@example.com')

  await expect
    .element(screen.getByText('Store orders waiting to be recorded: 1'))
    .toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Erase' })).toBeEnabled()
})

test('a not-found answer says nothing was found and refreshes the lookup', async () => {
  let current = held
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    http.post<{ workspaceId: string }, SitePrivacyLookupInput>(
      getSitePrivacyLookupsCreateUrl(':workspaceId'),
      () => Response.json(current),
    ),
    // The address was erased elsewhere after the lookup: the Erase finds nothing, and the
    // lookup it refreshes finds the address gone.
    http.post<{ workspaceId: string }, SitePrivacyRequestInput>(
      getSitePrivacyErasuresCreateUrl(':workspaceId'),
      () => {
        current = {
          ...held,
          contactHeld: false,
          events: 0,
          deliveryRecords: 0,
          capturedMessages: 0,
        }
        return siteRefusal(404, { fields: {}, form: 'nothing found for the address' })
      },
    ),
  )

  const { screen } = await renderWithRouter(<PrivacyPage />, PRIVACY_ROUTE)
  await lookUp(screen, 'alice@example.com')
  await screen.getByRole('button', { name: 'Erase' }).click()
  await confirmErase(screen)

  await expect.element(screen.getByText(/Nothing found for this address/)).toBeInTheDocument()
  await expect.element(screen.getByText('Contact: none')).toBeInTheDocument()
})

test('the lookup lists the refusals that stand, each by what it refuses, how and since when', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    getSitePrivacyLookupsCreateMockHandler({
      ...held,
      contactHeld: false,
      standingOptOuts: [
        {
          channel: 'email',
          sendingSource: { kind: 'automation', automationId: testId(7) },
          automationName: 'Retired drip',
          topicName: null,
          via: 'link',
          optedOutAt: '2026-01-04T00:00:00Z',
        },
        {
          channel: 'email',
          sendingSource: { kind: 'everything' },
          automationName: null,
          topicName: null,
          via: null,
          optedOutAt: '2026-01-05T00:00:00Z',
        },
      ],
      activeSuppressions: [
        { channel: 'email', reason: 'complaint', suppressedAt: '2026-01-06T00:00:00Z' },
      ],
      trackingRefusals: [{ channel: 'email', provenance: 'page' }],
    }),
  )

  const { screen } = await renderWithRouter(<PrivacyPage />, PRIVACY_ROUTE)
  await lookUp(screen, 'erased@example.com')

  // The header row, then a row per refusal: what it refuses, its Channel, how, since when.
  await expect
    .poll(() => tableCells(screen))
    .toEqual([
      [],
      ['Opted out of Retired drip', 'Email', 'Unsubscribe link', expect.any(String)],
      ['Opted out of everything', 'Email', '-', expect.any(String)],
      ['Suppressed: Complaint', 'Email', '-', expect.any(String)],
      [
        'Refused engagement tracking',
        'Email',
        'Recorded by the person on the preference page',
        '-',
      ],
    ])
  await expectAccessible()
})

test('an address no refusal stands for shows the empty list', async () => {
  // Only a lifted Suppression is held: it is counted, and refuses nothing any more.
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    getSitePrivacyLookupsCreateMockHandler(
      holdings({
        contactHeld: true,
        events: 12,
        deliveryRecords: 3,
        suppressions: 1,
        capturedMessages: 4,
      }),
    ),
  )

  const { screen } = await renderWithRouter(<PrivacyPage />, PRIVACY_ROUTE)
  await lookUp(screen, 'alice@example.com')

  await expect.element(screen.getByText('No refusals stand')).toBeInTheDocument()
  await expect.element(screen.getByText('Suppressions: 1')).toBeInTheDocument()
})

test('a phone number shows its refusals without the counts and actions of an address', async () => {
  const asked: (string | null)[] = []
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    http.post<{ workspaceId: string }, SitePrivacyLookupInput>(
      getSitePrivacyLookupsCreateUrl(':workspaceId'),
      async ({ request }) => {
        const { address } = await request.json()
        asked.push(address)
        return Response.json(
          holdings({
            addressKind: 'phone_number',
            unsubscribes: 1,
            standingOptOuts: [
              {
                channel: 'sms',
                sendingSource: { kind: 'everything' },
                automationName: null,
                topicName: null,
                via: 'keyword',
                optedOutAt: '2026-01-05T00:00:00Z',
              },
            ],
          }),
        )
      },
    ),
  )

  const { screen } = await renderWithRouter(<PrivacyPage />, PRIVACY_ROUTE)
  await lookUp(screen, ' +1 415 555 0302 ')

  await expect
    .poll(() => tableCells(screen))
    .toEqual([[], ['Opted out of everything', 'SMS', 'Texted STOP', expect.any(String)]])
  await expect.element(screen.getByText(/Export and erasure find a person/)).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Erase' })).not.toBeInTheDocument()
  await expect.element(screen.getByText('Contact: none')).not.toBeInTheDocument()
  expect(asked).toEqual(['+1 415 555 0302'])
})
