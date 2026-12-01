import { HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import {
  handleSitePostalAddressFormatsGet,
  handleSitePostalAddressFormatsListCountries,
  handleSiteWorkspacesDelete,
  handleSiteWorkspacesGet,
  handleSiteWorkspacesGetControlGroup,
  handleSiteWorkspacesGetControlGroupReport,
  handleSiteWorkspacesGetRevenueSettings,
  handleSiteWorkspacesGetSendingRules,
  handleSiteWorkspacesLeave,
  handleSiteWorkspacesList,
  handleSiteWorkspacesSetTimezone,
  handleSiteWorkspacesUpdate,
} from '../../../generated/site/msw.gen.ts'
import { PostalAddressField } from '../../../generated/site/types.gen.ts'
import type {
  SiteUpdateWorkspaceInput,
  SiteWorkspaceResource,
} from '../../../generated/site/types.gen.ts'
import { Route as generalRoute } from '../../../routes/workspaces/$workspaceId/settings/index.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { workspace as workspacePayload } from '../../../test/payloads.ts'
import { problem } from '../../../test/problem.ts'
import { readAgain } from '../../../test/queryClients.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { GeneralPage } from './general.tsx'

const GENERAL_ROUTE = routeMount(generalRoute, { workspaceId: 'TestWs01' })

const countries = handleSitePostalAddressFormatsListCountries({
  body: {
    items: [
      { code: 'DE', name: 'Germany' },
      { code: 'US', name: 'United States' },
      { code: 'HK', name: 'Hong Kong' },
    ],
  },
})

const formats = handleSitePostalAddressFormatsGet(({ params }) => {
  if (params.country === 'DE') {
    return HttpResponse.json({
      fields: [
        PostalAddressField.LINE1,
        PostalAddressField.LINE2,
        PostalAddressField.LINE3,
        PostalAddressField.POSTAL_CODE,
        PostalAddressField.LOCALITY,
      ],
      required: [
        PostalAddressField.LINE1,
        PostalAddressField.POSTAL_CODE,
        PostalAddressField.LOCALITY,
      ],
      regions: [],
    })
  }
  if (params.country === 'US') {
    return HttpResponse.json({
      fields: [
        PostalAddressField.LINE1,
        PostalAddressField.LINE2,
        PostalAddressField.LINE3,
        PostalAddressField.LOCALITY,
        PostalAddressField.REGION,
        PostalAddressField.POSTAL_CODE,
      ],
      required: [
        PostalAddressField.LINE1,
        PostalAddressField.LOCALITY,
        PostalAddressField.REGION,
        PostalAddressField.POSTAL_CODE,
      ],
      regions: [{ code: 'CA', name: 'California' }],
    })
  }
  if (params.country === 'HK') {
    return HttpResponse.json({
      fields: [
        PostalAddressField.LINE1,
        PostalAddressField.LINE2,
        PostalAddressField.LINE3,
        PostalAddressField.LOCALITY,
        PostalAddressField.REGION,
      ],
      required: [PostalAddressField.LINE1, PostalAddressField.REGION],
      regions: [{ code: 'Kowloon', name: 'Kowloon' }],
    })
  }
  return problem(404)
})

beforeEach(() => {
  worker.use(countries, formats)
})

const revenueSettings = handleSiteWorkspacesGetRevenueSettings({
  body: { reportingCurrency: null, attributionWindowDays: 5, revision: 1 },
})

const sendingRules = handleSiteWorkspacesGetSendingRules({
  body: { frequencyCaps: [], sendingWindows: [], revision: 1 },
})

const controlGroup = [
  handleSiteWorkspacesGetControlGroup({
    body: { enabled: false, share: 5, startedAt: null, revision: 1 },
  }),
  handleSiteWorkspacesGetControlGroupReport({ body: { periods: [] } }),
]

const workspace: SiteWorkspaceResource = workspacePayload({
  postalAddress: null,
  permissions: ['workspace:update', 'workspace:timezone', 'workspace:delete'],
})

test('renames the workspace', async () => {
  const puts: string[] = []
  worker.use(
    revenueSettings,
    sendingRules,
    ...controlGroup,
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteWorkspacesGet({ body: workspace }),
    handleSiteWorkspacesUpdate(async ({ request }) => {
      puts.push(await request.text())
      return HttpResponse.json({ workspace: { ...workspace, name: 'Acme Inc' }, warnings: {} })
    }),
  )

  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)

  const nameInput = screen.getByLabelText(/^Workspace name/)
  await expect.element(nameInput).toHaveValue('Acme')
  await expectAccessible()
  await nameInput.fill('Acme Inc')
  // The General section's Save comes first; the Brand kit has its own.
  await screen.getByRole('button', { name: 'Save' }).first().click()

  await expect
    .poll(() => puts.map((body) => JSON.parse(body)))
    .toEqual([expect.objectContaining({ name: 'Acme Inc' })])
})

test('without workspace:update the name is read-only', async () => {
  worker.use(
    revenueSettings,
    sendingRules,
    ...controlGroup,
    handleSiteWorkspacesList({ body: [{ ...workspace, role: 'member', permissions: [] }] }),
    handleSiteWorkspacesGet({ body: { ...workspace, role: 'member', permissions: [] } }),
  )

  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)

  await expect.element(screen.getByLabelText(/^Workspace name/)).toBeDisabled()
})

test('workspace:timezone sets the time zone', async () => {
  const bodies: string[] = []
  worker.use(
    revenueSettings,
    sendingRules,
    ...controlGroup,
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteWorkspacesGet({ body: workspace }),
    handleSiteWorkspacesSetTimezone(async ({ request }) => {
      bodies.push(await request.text())
      return HttpResponse.json({ ...workspace, timezone: 'Europe/Berlin' })
    }),
  )

  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)

  const zone = screen.getByRole('combobox', { name: 'Time zone' })
  await expect.element(zone).toHaveValue('UTC')
  await zone.fill('Europe/Berlin')
  await screen.getByRole('option', { name: 'Europe/Berlin' }).click()
  await screen.getByRole('button', { name: 'Save' }).nth(1).click()

  await expect
    .poll(() => bodies.map((body) => JSON.parse(body)))
    .toEqual([expect.objectContaining({ timezone: 'Europe/Berlin' })])
})

test('without workspace:timezone the time zone is read-only', async () => {
  worker.use(
    revenueSettings,
    sendingRules,
    ...controlGroup,
    handleSiteWorkspacesList({
      body: [{ ...workspace, role: 'member', permissions: ['workspace:update'] }],
    }),
    handleSiteWorkspacesGet({
      body: { ...workspace, role: 'member', permissions: ['workspace:update'] },
    }),
  )

  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)

  await expect.element(screen.getByRole('combobox', { name: 'Time zone' })).toBeDisabled()
})

test('shows an error alert when the workspaces fail to load', async () => {
  worker.use(
    revenueSettings,
    sendingRules,
    ...controlGroup,
    handleSiteWorkspacesList(() => problem(500, { detail: 'boom' })),
  )
  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)

  await expect.element(screen.getByRole('alert', { name: /Failed to load/ })).toBeInTheDocument()
})

test('workspace:delete deletes the workspace only after typing its name', async () => {
  const posts: string[] = []
  worker.use(
    revenueSettings,
    sendingRules,
    ...controlGroup,
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteWorkspacesGet({ body: workspace }),
    handleSiteWorkspacesDelete(async ({ request }) => {
      posts.push(await request.text())
      return HttpResponse.json({
        id: workspace.id,
        name: workspace.name,
        discardedAt: '2026-02-01T00:00:00Z',
        eraseAt: '2026-03-03T00:00:00Z',
        onlyOwner: false,
      })
    }),
  )

  const { screen, router } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)

  await screen.getByRole('button', { name: 'Delete workspace' }).click()
  const confirm = screen.getByRole('dialog').getByRole('button', { name: 'Delete workspace' })
  await expect.element(confirm).toBeDisabled()
  await expectAccessible()

  await screen.getByLabelText(/^Type Acme to confirm/).fill('Acme')
  await confirm.click()

  await expect
    .poll(() => posts.map((body) => JSON.parse(body)))
    .toEqual([expect.objectContaining({ name: 'Acme' })])
  await expect.poll(() => router.state.location.pathname).toBe('/')
})

test('without workspace:delete the workspace can be left but not deleted', async () => {
  worker.use(
    revenueSettings,
    sendingRules,
    ...controlGroup,
    handleSiteWorkspacesList({
      body: [{ ...workspace, role: 'admin', permissions: ['workspace:update'] }],
    }),
    handleSiteWorkspacesGet({
      body: { ...workspace, role: 'admin', permissions: ['workspace:update'] },
    }),
  )

  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)

  await expect.element(screen.getByRole('button', { name: 'Leave workspace' })).toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Delete workspace' }))
    .not.toBeInTheDocument()
})

test('leaves the workspace after confirmation', async () => {
  let left = false
  worker.use(
    revenueSettings,
    sendingRules,
    ...controlGroup,
    handleSiteWorkspacesList({ body: [{ ...workspace, role: 'member', permissions: [] }] }),
    handleSiteWorkspacesGet({ body: { ...workspace, role: 'member', permissions: [] } }),
    handleSiteWorkspacesLeave(() => {
      left = true
      return new HttpResponse(null, { status: 204 })
    }),
  )
  const { screen, router } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)

  await screen.getByRole('button', { name: 'Leave workspace' }).click()
  await expect.element(screen.getByRole('dialog')).toBeVisible()
  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Leave' }).click()

  await expect.poll(() => left).toBe(true)
  // The index route picks the next Workspace, or the create screen when none is left.
  await expect.poll(() => router.state.location.pathname).toBe('/')
})

test('keeps the workspace and says why when the only owner tries to leave', async () => {
  worker.use(
    revenueSettings,
    sendingRules,
    ...controlGroup,
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteWorkspacesGet({ body: workspace }),
    handleSiteWorkspacesLeave(() =>
      HttpResponse.json(
        {
          title: 'cannot leave as the only owner',
          detail:
            'you are the only owner: make another member an owner or delete the workspace first',
          status: 422,
        },
        { status: 422, headers: { 'content-type': 'application/problem+json' } },
      ),
    ),
  )
  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)

  await screen.getByRole('button', { name: 'Leave workspace' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Leave' }).click()

  await expect.element(screen.getByText(/make another member an owner/)).toBeInTheDocument()
})

// The revision a request's body names.
async function revisionOf(request: Request) {
  const body: unknown = await request.json()
  return typeof body === 'object' && body !== null && 'revision' in body ? body.revision : null
}

// The General and Time zone sections are two editors of one Workspace revision (ADR 0119): saving
// one, then the other, is never refused and says nothing, since neither changed what the other
// shows. A time zone changed from another window says so in the Time zone section alone.
test('two sections of one Workspace save in turn, and only the one changed elsewhere says so', async () => {
  let stored: SiteWorkspaceResource = { ...workspace, revision: 1 }
  const refused: unknown[] = []
  worker.use(
    revenueSettings,
    sendingRules,
    ...controlGroup,
    handleSiteWorkspacesList(() => HttpResponse.json([stored])),
    handleSiteWorkspacesGet(() => HttpResponse.json(stored)),
    handleSiteWorkspacesUpdate(async ({ request }) => {
      const revision = await revisionOf(request.clone())
      const { name } = (await request.json()) as { name: string }
      if (revision !== stored.revision) {
        refused.push(revision)
        return problem(409, { title: 'Changed', code: 'revision_changed' })
      }
      stored = { ...stored, name, revision: stored.revision + 1 }
      return HttpResponse.json({ workspace: stored, warnings: {} })
    }),
    handleSiteWorkspacesSetTimezone(async ({ request }) => {
      const revision = await revisionOf(request.clone())
      const { timezone } = (await request.json()) as { timezone: string }
      if (revision !== stored.revision) {
        refused.push(revision)
        return problem(409, { title: 'Changed', code: 'revision_changed' })
      }
      stored = { ...stored, timezone, revision: stored.revision + 1 }
      return HttpResponse.json(stored)
    }),
  )
  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)

  await screen.getByLabelText(/^Workspace name/).fill('Acme Inc')
  await screen.getByRole('button', { name: 'Save' }).first().click()
  await expect.poll(() => stored.revision).toBe(2)
  await screen.getByRole('combobox', { name: 'Time zone' }).click()
  await screen.getByRole('option', { name: 'Europe/Berlin' }).click()
  await screen.getByRole('button', { name: 'Save' }).nth(1).click()

  await expect.poll(() => stored.timezone).toBe('Europe/Berlin')
  expect(refused).toEqual([])
  const loadTheSavedVersionButton = screen
    .getByRole('button', { name: 'Load the saved version' })
    .elements()
  expect(loadTheSavedVersionButton).toEqual([])

  // Another window changes the time zone; the page reads the Workspace again when it is back.
  stored = { ...stored, timezone: 'Asia/Tokyo', revision: stored.revision + 1 }
  await readAgain()

  await expect
    .element(screen.getByRole('button', { name: 'Load the saved version' }))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Load the saved version' }))
    .toBeInTheDocument()
  await screen.getByLabelText(/^Workspace name/).fill('Acme Two')
  await screen.getByRole('button', { name: 'Save' }).first().click()
  await expect.poll(() => stored.name).toBe('Acme Two')
  expect(refused).toEqual([])
})

test('choosing a country shows its postal address fields in layout order, with required fields and named regions', async () => {
  worker.use(
    revenueSettings,
    sendingRules,
    ...controlGroup,
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteWorkspacesGet({ body: workspace }),
  )
  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)
  await expect.element(screen.getByLabelText(/^Address line 1/)).not.toBeInTheDocument()
  await screen.getByRole('combobox', { name: /^Country/ }).click()
  await screen.getByRole('option', { name: 'United States' }).click()

  const line1 = screen.getByLabelText(/^Address line 1/)
  const line2 = screen.getByLabelText(/^Address line 2/)
  const line3 = screen.getByLabelText(/^Address line 3/)
  const locality = screen.getByLabelText(/^City or locality/)
  const region = screen.getByRole('combobox', { name: /^State or region/ })
  const postalCode = screen.getByLabelText(/^Postal code/)
  await expect.element(line1).toBeRequired()
  await expect.element(line2).not.toBeRequired()
  await expect.element(line3).not.toBeRequired()
  await expect.element(locality).toBeRequired()
  await expect.element(region).toBeRequired()
  await expect.element(postalCode).toBeRequired()
  const inDocumentOrder = (fields: (typeof line1)[]) =>
    fields
      .slice(1)
      .every(
        (field, index) =>
          fields[index]?.element().compareDocumentPosition(field.element()) ===
          Node.DOCUMENT_POSITION_FOLLOWING,
      )
  expect(inDocumentOrder([line1, line2, line3, locality, region, postalCode])).toBe(true)
  await region.click()
  await screen.getByRole('option', { name: 'California' }).click()
  await expect.element(region).toHaveValue('California')

  await screen.getByRole('combobox', { name: /^Country/ }).click()
  await screen.getByRole('option', { name: 'Germany' }).click()
  await expect.element(region).not.toBeInTheDocument()
  await expect.poll(() => inDocumentOrder([line1, line2, line3, postalCode, locality])).toBe(true)
})

const california = {
  ...workspace,
  postalAddress: {
    country: 'US',
    line1: 'PO Box 5',
    locality: 'Oakland',
    region: 'CA',
    postalCode: '94612',
  },
} satisfies SiteWorkspaceResource

test('validates changed address fields on blur, while correcting them and on submit', async () => {
  worker.use(
    revenueSettings,
    sendingRules,
    ...controlGroup,
    handleSiteWorkspacesList({ body: [california] }),
    handleSiteWorkspacesGet({ body: california }),
  )
  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)
  const code = screen.getByLabelText(/^Postal code/)
  const street = screen.getByLabelText(/^Address line 1/)
  await code.fill('')
  await street.click()
  await expect.element(code).toHaveAccessibleDescription('This field is required')
  await code.fill(' ')
  await expect.element(code).toHaveAccessibleDescription('This field is required')
  await code.fill('94612')
  await expect.element(code).not.toHaveAccessibleDescription('This field is required')
  await screen.getByRole('combobox', { name: /^Country/ }).click()
  await screen.getByRole('option', { name: 'Germany' }).click()
  await screen.getByRole('button', { name: 'Save' }).first().click()
  await expect.element(street).toHaveAccessibleDescription('This field is required')
  await expect.element(street).toHaveFocus()
  await expect.element(code).toHaveAccessibleDescription('This field is required')
})

test('renames a workspace without resubmitting an address its country now requires more of', async () => {
  const stored = { ...california, postalAddress: { ...california.postalAddress, postalCode: '' } }
  const writes: SiteUpdateWorkspaceInput[] = []
  worker.use(
    revenueSettings,
    sendingRules,
    ...controlGroup,
    handleSiteWorkspacesList({ body: [stored] }),
    handleSiteWorkspacesGet({ body: stored }),
    handleSiteWorkspacesUpdate(async ({ request }) => {
      writes.push(await request.json())
      return HttpResponse.json({ workspace: { ...stored, name: 'Renamed' }, warnings: {} })
    }),
  )
  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)
  await screen.getByLabelText(/^Workspace name/).fill('Renamed')
  await screen.getByRole('button', { name: 'Save' }).first().click()
  await expect.poll(() => writes).toEqual([{ revision: stored.revision, name: 'Renamed' }])
})

test('changing country saves only fields used by the new country', async () => {
  const writes: SiteUpdateWorkspaceInput[] = []
  worker.use(
    revenueSettings,
    sendingRules,
    ...controlGroup,
    handleSiteWorkspacesList({ body: [california] }),
    handleSiteWorkspacesGet({ body: california }),
    handleSiteWorkspacesUpdate(async ({ request }) => {
      const body = await request.json()
      writes.push(body)
      return HttpResponse.json({
        workspace: { ...california, postalAddress: body.postalAddress },
        warnings: {},
      })
    }),
  )
  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)
  const country = screen.getByRole('combobox', { name: /^Country/ })
  await expect.element(screen.getByLabelText(/^Postal code/)).toHaveValue('94612')
  await country.click()
  await screen.getByRole('option', { name: 'Hong Kong' }).click()
  await expect.element(screen.getByLabelText(/^Postal code/)).not.toBeInTheDocument()
  await screen.getByLabelText(/^Address line 1/).fill('18 Nathan Road')
  const region = screen.getByRole('combobox', { name: /^State or region/ })
  await region.click()
  await screen.getByRole('option', { name: 'Kowloon' }).click()
  await screen.getByRole('button', { name: 'Save' }).first().click()
  await expect
    .poll(() => writes[0]?.postalAddress)
    .toMatchObject({
      country: 'HK',
      line1: '18 Nathan Road',
      region: 'Kowloon',
    })
  expect(writes[0]?.postalAddress).not.toHaveProperty('postalCode')
})

test('clearing the country saves a null postal address', async () => {
  const writes: SiteUpdateWorkspaceInput[] = []
  worker.use(
    revenueSettings,
    sendingRules,
    ...controlGroup,
    handleSiteWorkspacesList({ body: [california] }),
    handleSiteWorkspacesGet({ body: california }),
    handleSiteWorkspacesUpdate(async ({ request }) => {
      writes.push(await request.json())
      return HttpResponse.json({ workspace, warnings: {} })
    }),
  )
  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)
  await screen.getByRole('button', { name: 'Clear postal address' }).click()
  await expect.element(screen.getByLabelText(/^Address line 1/)).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Save' }).first().click()
  await expect.poll(() => writes[0]?.postalAddress).toBeNull()
})

test('shows a nested postal address refusal on its field', async () => {
  worker.use(
    revenueSettings,
    sendingRules,
    ...controlGroup,
    handleSiteWorkspacesList({ body: [california] }),
    handleSiteWorkspacesGet({ body: california }),
    handleSiteWorkspacesUpdate(() =>
      problem(422, {
        title: 'Validation failed',
        errors: { 'postalAddress.line1': ['Enter a street address or PO box.'] },
      }),
    ),
  )
  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)
  const street = screen.getByLabelText(/^Address line 1/)
  await street.fill('Oakland')
  await screen.getByRole('button', { name: 'Save' }).first().click()
  await expect.element(street).toHaveAccessibleDescription(/Enter a street address or PO box/)
})

test('shows a successful save warning on the postal code until it changes', async () => {
  const warning = 'This postal code does not match the usual format for the selected country.'
  let stored = california
  worker.use(
    revenueSettings,
    sendingRules,
    ...controlGroup,
    handleSiteWorkspacesList(() => HttpResponse.json([stored])),
    handleSiteWorkspacesGet(() => HttpResponse.json(stored)),
    handleSiteWorkspacesUpdate(async ({ request }) => {
      const { name, postalAddress } = await request.json()
      const postalCode = postalAddress?.postalCode ?? stored.postalAddress.postalCode
      stored = {
        ...stored,
        name,
        postalAddress: { ...stored.postalAddress, postalCode },
        revision: stored.revision + 1,
      }
      return HttpResponse.json({
        workspace: stored,
        warnings:
          postalAddress && postalCode === '123' ? { 'postalAddress.postalCode': warning } : {},
      })
    }),
  )
  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)
  const code = screen.getByLabelText(/^Postal code/)
  await code.fill('123')
  const save = screen.getByRole('button', { name: 'Save' }).first()
  await save.click()
  await expect.element(screen.getByText('Workspace updated')).toBeInTheDocument()
  await expect.element(code).toHaveAccessibleDescription(warning)
  await expect.element(code).toHaveValue('123')
  await screen.getByLabelText(/^Workspace name/).fill('Renamed')
  await save.click()
  await expect.poll(() => stored.name).toBe('Renamed')
  await expect.element(code).toHaveAccessibleDescription(warning)
  await code.fill('94612')
  await expect.element(screen.getByText(warning)).not.toBeInTheDocument()
  await save.click()
  await expect.poll(() => stored.postalAddress.postalCode).toBe('94612')
  await expect.element(screen.getByText(warning)).not.toBeInTheDocument()
})

test('a late save warning leaves a postal code edited during the request alone', async () => {
  const submitted = Promise.withResolvers<undefined>()
  const answer = Promise.withResolvers<undefined>()
  worker.use(
    revenueSettings,
    sendingRules,
    ...controlGroup,
    handleSiteWorkspacesList({ body: [california] }),
    handleSiteWorkspacesGet({ body: california }),
    handleSiteWorkspacesUpdate(async ({ request }) => {
      const { postalAddress } = await request.json()
      submitted.resolve(undefined)
      await answer.promise
      return HttpResponse.json({
        workspace: { ...california, postalAddress, revision: california.revision + 1 },
        warnings: { 'postalAddress.postalCode': 'Check the submitted postal code.' },
      })
    }),
  )
  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)
  const code = screen.getByLabelText(/^Postal code/)
  await code.fill('123')
  await screen.getByRole('button', { name: 'Save' }).first().click()
  await submitted.promise
  await code.fill('94612')
  answer.resolve(undefined)
  await expect.element(screen.getByText('Workspace updated')).toBeInTheDocument()
  await expect.element(code).toHaveValue('94612')
  await expect.element(screen.getByText('Check the submitted postal code.')).not.toBeInTheDocument()
})
