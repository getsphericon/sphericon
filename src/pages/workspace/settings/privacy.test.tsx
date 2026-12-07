import { HttpResponse } from 'msw'
import { expect, test, vi } from 'vitest'

import {
  handleSiteContactsErase,
  handleSiteContactsExport,
  handleSiteContactsLookup,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import type {
  SiteContactHoldings,
  SiteWorkspaceResource,
} from '../../../generated/site/types.gen.ts'
import { Route as privacyRoute } from '../../../routes/workspaces/$workspaceId/settings/privacy.tsx'
import { answerOf } from '../../../test/answers.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { testId, workspace as workspacePayload } from '../../../test/payloads.ts'
import { problem } from '../../../test/problem.ts'
import type { Screen } from '../../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { PrivacyPage } from './privacy.tsx'

const saved = vi.hoisted((): (string | undefined)[] => [])

vi.mock('file-saver', () => ({
  saveAs: (_data: Blob | string, filename?: string) => {
    saved.push(filename)
  },
}))

const PRIVACY_ROUTE = routeMount(privacyRoute, { workspaceId: '101' })

const workspace: SiteWorkspaceResource = workspacePayload({
  postalAddress: null,
  permissions: ['contacts:erase'],
  mcpUrl: 'https://mcp.sphericon.test/',
})

// No refusal stands: the lists of an answer whose counts hold none.
const noneStanding = { standingOptOuts: [], activeSuppressions: [], trackingRefusals: [] }

const held: SiteContactHoldings = {
  addressKind: 'email_address',
  contactHeld: true,
  events: 12,
  deliveryRecords: 3,
  unsubscribes: 1,
  suppressions: 2,
  capturedMessages: 4,
  ...noneStanding,
}

// The text of each cell of each row of the page's table, the header row's none.
function tableCells(screen: Screen): string[][] {
  return screen
    .getByRole('row')
    .elements()
    .map((row) => [...row.querySelectorAll('td')].map((cell) => cell.textContent.trim()))
}

async function lookUp(screen: Screen, address: string) {
  await screen.getByLabelText('Email address or phone number').fill(address)
  await screen.getByRole('button', { name: 'Look up' }).click()
}

test('contacts:erase looks up an address and sees what is held as counts', async () => {
  const asked: (string | null)[] = []
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteContactsLookup(({ request }) => {
      asked.push(new URL(request.url).searchParams.get('address'))
      return Response.json(held)
    }),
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

test('an address nothing holds says nothing is held', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteContactsLookup({
      body: {
        addressKind: 'email_address',
        contactHeld: false,
        events: 0,
        deliveryRecords: 0,
        unsubscribes: 0,
        suppressions: 0,
        capturedMessages: 0,
        ...noneStanding,
      },
    }),
  )

  const { screen } = await renderWithRouter(<PrivacyPage />, PRIVACY_ROUTE)
  await lookUp(screen, 'nobody@example.com')

  await expect.element(screen.getByText('Nothing is held for this address')).toBeInTheDocument()
})

test('a rejected address shows the problem instead of a result', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteContactsLookup(() => problem(422, { detail: 'not a valid email address' })),
  )

  const { screen } = await renderWithRouter(<PrivacyPage />, PRIVACY_ROUTE)
  await lookUp(screen, 'not an address')

  await expect
    .element(
      screen.getByText('This is not a valid email address or phone number with its country code'),
    )
    .toBeInTheDocument()
  await expect.element(screen.getByText('Could not look up the address')).not.toBeInTheDocument()
})

test('a failed lookup other than a rejected address shows the generic error', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteContactsLookup(() => problem(500, { detail: 'boom' })),
  )

  const { screen } = await renderWithRouter(<PrivacyPage />, PRIVACY_ROUTE)
  await lookUp(screen, 'alice@example.com')

  await expect.element(screen.getByText('Could not look up the address')).toBeInTheDocument()
})

test('a found Contact can be exported by the looked-up address', async () => {
  const asked: (string | null)[] = []
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteContactsLookup({ body: held }),
    handleSiteContactsExport(({ request }) => {
      asked.push(new URL(request.url).searchParams.get('email'))
      return HttpResponse.json(
        { id: testId(9) },
        { headers: { 'Content-Disposition': 'attachment; filename="alice.json"' } },
      )
    }),
  )

  const { screen } = await renderWithRouter(<PrivacyPage />, PRIVACY_ROUTE)
  await lookUp(screen, 'Alice@Example.com')
  await screen.getByRole('button', { name: 'Export data' }).click()

  await expect.poll(() => saved).toEqual(['alice.json'])
  expect(asked).toEqual(['alice@example.com'])
})

test('Export is disabled when the address has no Contact', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteContactsLookup({
      body: {
        addressKind: 'email_address',
        contactHeld: false,
        events: 4,
        deliveryRecords: 0,
        unsubscribes: 0,
        suppressions: 0,
        capturedMessages: 0,
        ...noneStanding,
      },
    }),
  )

  const { screen } = await renderWithRouter(<PrivacyPage />, PRIVACY_ROUTE)
  await lookUp(screen, 'ghost@example.com')

  await expect.element(screen.getByText('Contact: none')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Export data' })).toBeDisabled()
})

test('without contacts:erase the section is not offered', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [{ ...workspace, role: 'member', permissions: [] }] }),
  )

  const { screen } = await renderWithRouter(<PrivacyPage />, PRIVACY_ROUTE)

  await expect.element(screen.getByText(/Only owners and admins/)).toBeInTheDocument()
  await expect
    .element(screen.getByLabelText('Email address or phone number'))
    .not.toBeInTheDocument()
})

const noOptOuts = { unsubscribes: 0, suppressions: 0, capturedMessages: 0, ...noneStanding }

test('Erase asks for a confirmation that says what is removed, anonymized and kept, then erases', async () => {
  const erased: (string | null)[] = []
  let current = held
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteContactsLookup(() => Response.json(current)),
    handleSiteContactsErase(({ request }) => {
      erased.push(new URL(request.url).searchParams.get('email'))
      current = { ...held, contactHeld: false, events: 0, deliveryRecords: 0, capturedMessages: 0 }
      return new Response(null, { status: 204 })
    }),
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
  await screen.getByRole('dialog').getByRole('button', { name: 'Erase' }).click()

  await expect.element(screen.getByText('Address erased')).toBeInTheDocument()
  await expect.element(screen.getByText('Contact: none')).toBeInTheDocument()
  expect(erased).toEqual(['alice@example.com'])
  await expect.element(screen.getByRole('button', { name: 'Erase' })).toBeDisabled()
})

test('after an Erase the lookup shows only the kept opt-outs and Erase is disabled', async () => {
  let current = held
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteContactsLookup(() => Response.json(current)),
    handleSiteContactsErase(() => {
      current = {
        addressKind: 'email_address',
        contactHeld: false,
        events: 0,
        deliveryRecords: 0,
        unsubscribes: 1,
        suppressions: 2,
        capturedMessages: 0,
        ...noneStanding,
      }
      return new Response(null, { status: 204 })
    }),
  )

  const { screen } = await renderWithRouter(<PrivacyPage />, PRIVACY_ROUTE)
  await lookUp(screen, 'alice@example.com')
  await screen.getByRole('button', { name: 'Erase' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Erase' }).click()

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
    [
      'records@example.com',
      {
        addressKind: 'email_address',
        contactHeld: false,
        events: 0,
        deliveryRecords: 2,
        ...noOptOuts,
      },
    ],
    [
      'kept@example.com',
      {
        addressKind: 'email_address',
        contactHeld: false,
        events: 0,
        deliveryRecords: 0,
        unsubscribes: 1,
        suppressions: 1,
        capturedMessages: 0,
        ...noneStanding,
      },
    ],
  ])
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteContactsLookup(({ request }) =>
      Response.json(answerOf(lookups, new URL(request.url).searchParams.get('address'))),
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
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteContactsLookup({
      body: {
        addressKind: 'email_address',
        contactHeld: false,
        events: 0,
        deliveryRecords: 0,
        ...noOptOuts,
        capturedMessages: 2,
      },
    }),
  )

  const { screen } = await renderWithRouter(<PrivacyPage />, PRIVACY_ROUTE)
  await lookUp(screen, 'tester@example.com')

  await expect.element(screen.getByText('Captured messages: 2')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Erase' })).toBeEnabled()
})

test('a not-found answer says nothing was found and refreshes the lookup', async () => {
  let current = held
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteContactsLookup(() => Response.json(current)),
    // The address was erased elsewhere after the lookup: the Erase finds nothing, and the
    // lookup it refreshes finds the address gone.
    handleSiteContactsErase(() => {
      current = { ...held, contactHeld: false, events: 0, deliveryRecords: 0, capturedMessages: 0 }
      return problem(404, { detail: 'nothing found for the address' })
    }),
  )

  const { screen } = await renderWithRouter(<PrivacyPage />, PRIVACY_ROUTE)
  await lookUp(screen, 'alice@example.com')
  await screen.getByRole('button', { name: 'Erase' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Erase' }).click()

  await expect.element(screen.getByText(/Nothing found for this address/)).toBeInTheDocument()
  await expect.element(screen.getByText('Contact: none')).toBeInTheDocument()
})

test('the lookup lists the refusals that stand, each by what it refuses, how and since when', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteContactsLookup({
      body: {
        ...held,
        contactHeld: false,
        standingOptOuts: [
          {
            channel: 'email',
            sendingSource: { kind: 'automation', automationId: testId(7) },
            automationName: 'Retired drip',
            via: 'link',
            optedOutAt: '2026-01-04T00:00:00Z',
          },
          {
            channel: 'email',
            sendingSource: { kind: 'everything' },
            automationName: null,
            via: null,
            optedOutAt: '2026-01-05T00:00:00Z',
          },
        ],
        activeSuppressions: [
          { channel: 'email', reason: 'complaint', suppressedAt: '2026-01-06T00:00:00Z' },
        ],
        trackingRefusals: [{ channel: 'email', provenance: 'page' }],
      },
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
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteContactsLookup({
      body: { ...held, unsubscribes: 0, suppressions: 1, ...noneStanding },
    }),
  )

  const { screen } = await renderWithRouter(<PrivacyPage />, PRIVACY_ROUTE)
  await lookUp(screen, 'alice@example.com')

  await expect.element(screen.getByText('No refusals stand')).toBeInTheDocument()
  await expect.element(screen.getByText('Suppressions: 1')).toBeInTheDocument()
})

test('a phone number shows its refusals without the counts and actions of an address', async () => {
  const asked: (string | null)[] = []
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteContactsLookup(({ request }) => {
      asked.push(new URL(request.url).searchParams.get('address'))
      return Response.json({
        addressKind: 'phone_number',
        contactHeld: false,
        events: 0,
        deliveryRecords: 0,
        unsubscribes: 1,
        suppressions: 0,
        capturedMessages: 0,
        standingOptOuts: [
          {
            channel: 'sms',
            sendingSource: { kind: 'everything' },
            automationName: null,
            via: 'keyword',
            optedOutAt: '2026-01-05T00:00:00Z',
          },
        ],
        activeSuppressions: [],
        trackingRefusals: [],
      } satisfies SiteContactHoldings)
    }),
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
