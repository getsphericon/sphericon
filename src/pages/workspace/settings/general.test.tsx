import { HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'
import { page } from 'vitest/browser'
import type { Locator } from 'vitest/browser'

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
import { answerOf } from '../../../test/answers.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { workspace as workspacePayload } from '../../../test/payloads.ts'
import { problem } from '../../../test/problem.ts'
import { readAgain } from '../../../test/queryClients.ts'
import { recording } from '../../../test/recording.ts'
import type { Screen } from '../../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { revisioned } from '../../../test/revisioned.ts'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { GeneralPage } from './general.tsx'

const GENERAL_ROUTE = routeMount(generalRoute, { workspaceId: '101' })

// The Save of the General or the Time zone section. Their forms carry no name, so each section is
// the group (its fieldset) holding its field. The field is found inside each group, so its locator
// starts from the page, not from the screen's container.
const saveOf = (screen: Screen, field: Locator) =>
  screen.getByRole('group').filter({ has: field }).getByRole('button', { name: 'Save' })
const generalSave = (screen: Screen) => saveOf(screen, page.getByLabelText(/^Workspace name/))
const timezoneSave = (screen: Screen) =>
  saveOf(screen, page.getByRole('combobox', { name: 'Time zone' }))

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
  await generalSave(screen).click()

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
  await timezoneSave(screen).click()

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
      problem(422, {
        title: 'cannot leave as the only owner',
        detail:
          'you are the only owner: make another member an owner or delete the workspace first',
      }),
    ),
  )
  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)

  await screen.getByRole('button', { name: 'Leave workspace' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Leave' }).click()

  await expect.element(screen.getByText(/make another member an owner/)).toBeInTheDocument()
})

// The General and Time zone sections are two forms of one Workspace: saving one, then the other,
// says nothing, since /site compares no revision a save carries (ADR 0205), and the last write wins
// over a change made in another window.
test('two sections of one Workspace save in turn, and the last write wins', async () => {
  const stored = revisioned<SiteWorkspaceResource>({ ...workspace, revision: 1 })
  worker.use(
    revenueSettings,
    sendingRules,
    ...controlGroup,
    handleSiteWorkspacesList(() => HttpResponse.json([stored.current])),
    handleSiteWorkspacesGet(() => HttpResponse.json(stored.current)),
    handleSiteWorkspacesUpdate(async ({ request }) => {
      const { name } = await request.json()
      return stored.write(
        undefined,
        () => ({ name }),
        (current) => HttpResponse.json({ workspace: current, warnings: {} }),
      )
    }),
    handleSiteWorkspacesSetTimezone(async ({ request }) => {
      const { timezone } = await request.json()
      return stored.write(undefined, () => ({ timezone }))
    }),
  )
  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)

  await screen.getByLabelText(/^Workspace name/).fill('Acme Inc')
  await generalSave(screen).click()
  await expect.poll(() => stored.current.revision).toBe(2)
  await screen.getByRole('combobox', { name: 'Time zone' }).click()
  await screen.getByRole('option', { name: 'Europe/Berlin' }).click()
  await timezoneSave(screen).click()
  await expect.poll(() => stored.current.timezone).toBe('Europe/Berlin')

  // Another window changes the time zone; the page reads the Workspace again when it is back.
  stored.changeElsewhere({ timezone: 'Asia/Tokyo' })
  await readAgain()

  await expect
    .element(screen.getByRole('combobox', { name: 'Time zone' }))
    .toHaveValue('Asia/Tokyo')
  await screen.getByLabelText(/^Workspace name/).fill('Acme Two')
  await generalSave(screen).click()
  await expect.poll(() => stored.current.name).toBe('Acme Two')
  expect(stored.current.timezone).toBe('Asia/Tokyo')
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
    line2: '',
    line3: '',
    sublocality: '',
    locality: 'Oakland',
    region: 'CA',
    postalCode: '94612',
  },
} satisfies SiteWorkspaceResource

// The server checks an address against its country's layout (ADR 0206): what it refuses shows
// under each field it names.
test('an address the server refuses shows each message under its field', async () => {
  worker.use(
    revenueSettings,
    sendingRules,
    ...controlGroup,
    handleSiteWorkspacesList({ body: [california] }),
    handleSiteWorkspacesGet({ body: california }),
    handleSiteWorkspacesUpdate(() =>
      problem(422, {
        title: 'Validation failed',
        errors: {
          'postalAddress.line1': ['This field is required'],
          'postalAddress.postalCode': ['This field is required'],
        },
      }),
    ),
  )
  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)
  await screen.getByRole('combobox', { name: /^Country/ }).click()
  await screen.getByRole('option', { name: 'Germany' }).click()
  await generalSave(screen).click()

  await expect
    .element(screen.getByLabelText(/^Address line 1/))
    .toHaveAccessibleDescription('This field is required')
  const code = screen.getByLabelText(/^Postal code/)
  await expect.element(code).toHaveAccessibleDescription('This field is required')
  await code.fill('10115')
  await expect.element(code).not.toHaveAccessibleDescription('This field is required')
})

// A rename sends the address as read, which the server keeps unchecked even where its country's
// layout now asks more of it (ADR 0206).
test('renames a workspace with its address as read', async () => {
  const stored = { ...california, postalAddress: { ...california.postalAddress, postalCode: '' } }
  const writes: SiteUpdateWorkspaceInput[] = []
  worker.use(
    revenueSettings,
    sendingRules,
    ...controlGroup,
    handleSiteWorkspacesList({ body: [stored] }),
    handleSiteWorkspacesGet({ body: stored }),
    handleSiteWorkspacesUpdate(
      recording(writes, { workspace: { ...stored, name: 'Renamed' }, warnings: {} }),
    ),
  )
  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)
  await screen.getByLabelText(/^Workspace name/).fill('Renamed')
  await generalSave(screen).click()
  await expect
    .poll(() => writes)
    .toEqual([expect.objectContaining({ name: 'Renamed', postalAddress: stored.postalAddress })])
})

test('choosing another country starts a blank address in it', async () => {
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
  await generalSave(screen).click()
  await expect
    .poll(() => writes[0]?.postalAddress)
    .toEqual({
      country: 'HK',
      line1: '18 Nathan Road',
      line2: '',
      line3: '',
      sublocality: '',
      locality: '',
      region: 'Kowloon',
      postalCode: '',
    })
})

test('clearing the country saves a null postal address', async () => {
  const writes: SiteUpdateWorkspaceInput[] = []
  worker.use(
    revenueSettings,
    sendingRules,
    ...controlGroup,
    handleSiteWorkspacesList({ body: [california] }),
    handleSiteWorkspacesGet({ body: california }),
    handleSiteWorkspacesUpdate(recording(writes, { workspace, warnings: {} })),
  )
  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)
  await screen.getByRole('button', { name: 'Clear postal address' }).click()
  await expect.element(screen.getByLabelText(/^Address line 1/)).not.toBeInTheDocument()
  await generalSave(screen).click()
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
  await generalSave(screen).click()
  await expect.element(street).toHaveAccessibleDescription(/Enter a street address or PO box/)
})

test('shows a successful save warning on the postal code until it changes', async () => {
  const warning = 'This postal code does not match the usual format for the selected country.'
  // The save warnings by the postal code a save submits (none when the address is left as it is):
  // only 123 is off the country's format.
  const warningsFor = new Map<string | undefined, Record<string, string>>([
    ['123', { 'postalAddress.postalCode': warning }],
    ['94612', {}],
    [undefined, {}],
  ])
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
        warnings: answerOf(warningsFor, postalAddress?.postalCode),
      })
    }),
  )
  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)
  const code = screen.getByLabelText(/^Postal code/)
  await code.fill('123')
  const save = generalSave(screen)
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
