import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import { PostalAddressField } from '../../../generated/site-orval/models.ts'
import type {
  PostalAddressFormat,
  SiteUpdateWorkspaceInput,
  SiteWorkspaceResource,
} from '../../../generated/site-orval/models.ts'
import { getSitePostalAddressFormatsListCountriesMockHandler } from '../../../generated/site-orval/site-postal-address-formats/site-postal-address-formats.msw.ts'
import {
  getSitePostalAddressFormatsGetUrl,
  getSitePostalAddressFormatsListCountriesUrl,
} from '../../../generated/site-orval/site-postal-address-formats/site-postal-address-formats.ts'
import {
  getSiteWorkspaceResultsListMockHandler,
  getSiteWorkspaceResultsSuggestionsMockHandler,
} from '../../../generated/site-orval/site-workspace-results/site-workspace-results.msw.ts'
import {
  getSiteWorkspacesGetRevenueSettingsMockHandler,
  getSiteWorkspacesGetSendingRulesMockHandler,
  getSiteWorkspacesGetControlGroupMockHandler,
  getSiteWorkspacesGetControlGroupReportMockHandler,
  getSiteWorkspacesListMockHandler,
  getSiteWorkspacesGetMockHandler,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import {
  getSiteWorkspacesListUrl,
  getSiteWorkspacesGetUrl,
  getSiteWorkspacesUpdateUrl,
  getSiteWorkspacesDeleteUrl,
  getSiteWorkspacesDeleteMembershipUrl,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { Route as generalRoute } from '../../../routes/workspaces/$workspaceId/settings/_general/index.tsx'
import { answerOf } from '../../../test/answers.ts'
import { WAYS_TO_CLOSE } from '../../../test/closeModal.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { workspace as workspacePayload } from '../../../test/payloads.ts'
import { readAgain } from '../../../test/queryClients.ts'
import { recording } from '../../../test/recording.ts'
import type { Screen } from '../../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { revisioned } from '../../../test/revisioned.ts'
import { routeMount } from '../../../test/routeMount.ts'
import { settingOf } from '../../../test/settings.ts'
import { siteRefusal } from '../../../test/siteRefusal.ts'
import { worker } from '../../../test/worker.ts'
import { GeneralPage } from './general.tsx'

const GENERAL_ROUTE = routeMount(generalRoute, { workspaceId: '101' })

// Opens a setting's modal by its pencil and answers the modal.
async function openSetting(screen: Screen, pencil: string) {
  await screen.getByRole('button', { name: pencil }).click()
  return screen.getByRole('dialog')
}

const countries = getSitePostalAddressFormatsListCountriesMockHandler({
  items: [
    { code: 'DE', name: 'Germany' },
    { code: 'US', name: 'United States' },
    { code: 'HK', name: 'Hong Kong' },
  ],
})

const FORMATS = new Map<string, PostalAddressFormat>([
  [
    'DE',
    {
      fields: [
        PostalAddressField.line1,
        PostalAddressField.line2,
        PostalAddressField.line3,
        PostalAddressField.postalCode,
        PostalAddressField.locality,
      ],
      required: [
        PostalAddressField.line1,
        PostalAddressField.postalCode,
        PostalAddressField.locality,
      ],
      regions: [],
    },
  ],
  [
    'US',
    {
      fields: [
        PostalAddressField.line1,
        PostalAddressField.line2,
        PostalAddressField.line3,
        PostalAddressField.locality,
        PostalAddressField.region,
        PostalAddressField.postalCode,
      ],
      required: [
        PostalAddressField.line1,
        PostalAddressField.locality,
        PostalAddressField.region,
        PostalAddressField.postalCode,
      ],
      regions: [{ code: 'CA', name: 'California' }],
    },
  ],
  [
    'HK',
    {
      fields: [
        PostalAddressField.line1,
        PostalAddressField.line2,
        PostalAddressField.line3,
        PostalAddressField.locality,
        PostalAddressField.region,
      ],
      required: [PostalAddressField.line1, PostalAddressField.region],
      regions: [{ code: 'Kowloon', name: 'Kowloon' }],
    },
  ],
])

const formats = http.get<{ country: string }>(
  getSitePostalAddressFormatsGetUrl(':country'),
  ({ params }) => HttpResponse.json(answerOf(FORMATS, params.country)),
)

const revenueSettings = getSiteWorkspacesGetRevenueSettingsMockHandler({
  reportingCurrency: null,
  attributionWindowDays: 5,
  revision: 1,
  authoritativeOrderFeeds: [],
})

const sendingRules = getSiteWorkspacesGetSendingRulesMockHandler({
  frequencyCaps: [],
  sendingWindows: [],
  revision: 1,
})

const controlGroup = [
  getSiteWorkspacesGetControlGroupMockHandler({
    enabled: false,
    share: 5,
    startedAt: null,
    revision: 1,
  }),
  getSiteWorkspacesGetControlGroupReportMockHandler({ periods: [] }),
]

const results = [
  getSiteWorkspaceResultsListMockHandler({ items: [] }),
  getSiteWorkspaceResultsSuggestionsMockHandler({ items: [] }),
]

const workspace: SiteWorkspaceResource = workspacePayload({
  postalAddress: null,
  permissions: ['workspace:update', 'workspace:timezone', 'workspace:delete'],
})

beforeEach(() => {
  worker.use(countries, formats, revenueSettings, sendingRules, ...controlGroup, ...results)
})

// The handlers that serve the Workspace as the list and the read give it.
const workspaceHandlers = (ws: SiteWorkspaceResource) => [
  getSiteWorkspacesListMockHandler([ws]),
  getSiteWorkspacesGetMockHandler(ws),
]

// The same two reads over a stored Workspace, which a test's write changes.
const storedHandlers = (stored: ReturnType<typeof revisioned<SiteWorkspaceResource>>) => [
  http.get(getSiteWorkspacesListUrl(), () => HttpResponse.json([stored.current])),
  http.get<{ workspaceId: string }>(getSiteWorkspacesGetUrl(':workspaceId'), () =>
    HttpResponse.json(stored.current),
  ),
]

test('renames the workspace in its modal', async () => {
  const stored = revisioned<SiteWorkspaceResource>({ ...workspace, revision: 1 })
  const puts: SiteUpdateWorkspaceInput[] = []
  worker.use(
    ...storedHandlers(stored),
    http.put<{ workspaceId: string }, SiteUpdateWorkspaceInput>(
      getSiteWorkspacesUpdateUrl(':workspaceId'),
      async ({ request }) => {
        const body = await request.json()
        puts.push(body)
        return stored.write(
          () => ({ name: body.name }),
          (current) => HttpResponse.json({ workspace: current, warnings: {} }),
        )
      },
    ),
  )

  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)

  await expect
    .element(settingOf(screen, 'Workspace name').getByText('Acme', { exact: true }))
    .toBeInTheDocument()
  await expect.element(settingOf(screen, 'Postal address').getByText('-')).toBeInTheDocument()
  const dialog = await openSetting(screen, 'Edit workspace name')
  const nameInput = dialog.getByLabelText(/^Workspace name/)
  await expect.element(nameInput).toHaveValue('Acme')
  await expectAccessible()
  await nameInput.fill('Acme Inc')
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect
    .element(settingOf(screen, 'Workspace name').getByText('Acme Inc'))
    .toBeInTheDocument()
  await expect.element(dialog).not.toBeInTheDocument()
  expect(puts).toEqual([expect.objectContaining({ name: 'Acme Inc', postalAddress: null })])
})

test('without workspace:update the name and address show as text', async () => {
  worker.use(...workspaceHandlers({ ...workspace, role: 'member', permissions: [] }))

  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)

  await expect
    .element(settingOf(screen, 'Workspace name').getByText('Acme', { exact: true }))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Edit workspace name' }))
    .not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Edit postal address' }))
    .not.toBeInTheDocument()
  await expect
    .element(settingOf(screen, 'Workspace name').getByRole('textbox'))
    .not.toBeInTheDocument()
  await expect
    .element(settingOf(screen, 'Postal address').getByRole('textbox'))
    .not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Save' })).not.toBeInTheDocument()
})

test('workspace:timezone sets the time zone in its modal', async () => {
  const stored = revisioned<SiteWorkspaceResource>({ ...workspace, revision: 1 })
  const bodies: unknown[] = []
  worker.use(
    ...storedHandlers(stored),
    http.put<{ workspaceId: string }, SiteUpdateWorkspaceInput>(
      getSiteWorkspacesUpdateUrl(':workspaceId'),
      async ({ request }) => {
        const body = await request.json()
        bodies.push(body)
        return stored.write(
          (current) => ({ timezone: body.timezone ?? current.timezone }),
          (current) => HttpResponse.json({ workspace: current, warnings: {} }),
        )
      },
    ),
  )

  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)

  await expect.element(settingOf(screen, 'Time zone').getByText('UTC')).toBeInTheDocument()
  const pencil = screen.getByRole('button', { name: 'Edit time zone' })
  await pencil.click()
  const dialog = screen.getByRole('dialog', { name: 'Time zone' })
  const zone = dialog.getByRole('combobox', { name: 'Time zone' })
  await expect.element(zone).toHaveValue('UTC')
  await expectAccessible()
  await zone.fill('Europe/Berlin')
  await screen.getByRole('option', { name: 'Europe/Berlin' }).click()
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('Workspace updated')).toBeInTheDocument()
  await expect.element(dialog).not.toBeInTheDocument()
  await expect.element(pencil).toHaveFocus()
  await expect
    .element(settingOf(screen, 'Time zone').getByText('Europe/Berlin'))
    .toBeInTheDocument()
  expect(bodies).toEqual([expect.objectContaining({ timezone: 'Europe/Berlin', name: 'Acme' })])
})

test.each(WAYS_TO_CLOSE)('%s asks before it drops the edit of a setting', async (_, close) => {
  worker.use(...workspaceHandlers(workspace))
  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)
  const dialog = await openSetting(screen, 'Edit workspace name')
  const name = dialog.getByLabelText(/^Workspace name/)
  const question = screen.getByRole('dialog', { name: 'Leave without saving?' })
  await name.fill('Changed')

  await close(screen, dialog)
  await question.getByRole('button', { name: 'Keep editing' }).click()
  await expect.element(question).not.toBeInTheDocument()
  await expect.element(name).toHaveValue('Changed')

  await close(screen, dialog)
  await question.getByRole('button', { name: 'Leave' }).click()
  await expect.element(dialog).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Edit workspace name' })).toHaveFocus()
  const reopened = await openSetting(screen, 'Edit workspace name')
  await expect.element(reopened.getByLabelText(/^Workspace name/)).toHaveValue('Acme')
})

test.each(WAYS_TO_CLOSE)(
  '%s closes a setting typed back to its value at once',
  async (_, close) => {
    worker.use(...workspaceHandlers(workspace))
    const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)
    const dialog = await openSetting(screen, 'Edit workspace name')
    const name = dialog.getByLabelText(/^Workspace name/)
    await name.fill('Changed')
    await name.fill('Acme')

    await close(screen, dialog)

    await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
  },
)

test('without workspace:timezone the time zone shows as text', async () => {
  worker.use(
    ...workspaceHandlers({ ...workspace, role: 'member', permissions: ['workspace:update'] }),
  )

  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)

  await expect.element(settingOf(screen, 'Time zone').getByText('UTC')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Edit workspace name' }))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Edit time zone' }))
    .not.toBeInTheDocument()
})

test('shows an error alert when the workspaces fail to load', async () => {
  worker.use(
    http.get(getSiteWorkspacesListUrl(), () => siteRefusal(500, { fields: {}, form: 'boom' })),
  )
  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)

  await expect.element(screen.getByRole('alert', { name: /Failed to load/ })).toBeInTheDocument()
})

test('workspace:delete deletes the workspace only after typing its name, which the server never gets', async () => {
  const posts: string[] = []
  worker.use(
    ...workspaceHandlers(workspace),
    http.delete<{ workspaceId: string }>(
      getSiteWorkspacesDeleteUrl(':workspaceId'),
      async ({ request }) => {
        posts.push(await request.text())
        return HttpResponse.json({
          id: workspace.id,
          name: workspace.name,
          discardedAt: '2026-02-01T00:00:00Z',
          eraseAt: '2026-03-03T00:00:00Z',
          onlyOwner: false,
        })
      },
    ),
  )

  const { screen, router } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)

  await screen.getByRole('button', { name: 'Delete workspace' }).click()
  const confirm = screen.getByRole('dialog').getByRole('button', { name: 'Delete workspace' })
  await expect.element(confirm).toBeDisabled()
  await expectAccessible()

  await screen.getByLabelText(/^Type Acme to confirm/).fill('Acme')
  await confirm.click()

  await expect.poll(() => posts).toEqual([''])
  await expect.poll(() => router.state.location.pathname).toBe('/')
})

test('without workspace:delete the workspace can be left but not deleted', async () => {
  worker.use(
    ...workspaceHandlers({ ...workspace, role: 'admin', permissions: ['workspace:update'] }),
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
    ...workspaceHandlers({ ...workspace, role: 'member', permissions: [] }),
    http.delete<{ workspaceId: string }>(
      getSiteWorkspacesDeleteMembershipUrl(':workspaceId'),
      () => {
        left = true
        return new HttpResponse(null, { status: 204 })
      },
    ),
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
    ...workspaceHandlers(workspace),
    http.delete<{ workspaceId: string }>(getSiteWorkspacesDeleteMembershipUrl(':workspaceId'), () =>
      siteRefusal(400, {
        fields: {},
        form: 'you are the only owner: make another member an owner or delete the workspace first',
      }),
    ),
  )
  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)

  await screen.getByRole('button', { name: 'Leave workspace' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Leave' }).click()

  await expect.element(screen.getByText(/make another member an owner/)).toBeInTheDocument()
})

// The name and the time zone are two settings of one Workspace: saving one, then the other, says
// nothing, since /ui compares no revision a save carries (ADR 0205), and the last write wins over
// a change made in another window.
test('two settings of one Workspace save in turn, and the last write wins', async () => {
  const stored = revisioned<SiteWorkspaceResource>({ ...workspace, revision: 1 })
  worker.use(
    ...storedHandlers(stored),
    // The name and the time zone are fields of the one update, which sends the Workspace as read.
    http.put<{ workspaceId: string }, SiteUpdateWorkspaceInput>(
      getSiteWorkspacesUpdateUrl(':workspaceId'),
      async ({ request }) => {
        const { name, timezone } = await request.json()
        return stored.write(
          (current) => ({ name, timezone: timezone ?? current.timezone }),
          (current) => HttpResponse.json({ workspace: current, warnings: {} }),
        )
      },
    ),
  )
  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)

  let dialog = await openSetting(screen, 'Edit workspace name')
  await dialog.getByLabelText(/^Workspace name/).fill('Acme Inc')
  await dialog.getByRole('button', { name: 'Save' }).click()
  await expect.poll(() => stored.current.revision).toBe(2)
  dialog = await openSetting(screen, 'Edit time zone')
  await dialog.getByRole('combobox', { name: 'Time zone' }).click()
  await screen.getByRole('option', { name: 'Europe/Berlin' }).click()
  await dialog.getByRole('button', { name: 'Save' }).click()
  await expect.poll(() => stored.current.timezone).toBe('Europe/Berlin')

  // Another window changes the time zone; the page reads the Workspace again when it is back.
  stored.changeElsewhere({ timezone: 'Asia/Tokyo' })
  await readAgain()

  await expect.element(settingOf(screen, 'Time zone').getByText('Asia/Tokyo')).toBeInTheDocument()
  dialog = await openSetting(screen, 'Edit workspace name')
  await dialog.getByLabelText(/^Workspace name/).fill('Acme Two')
  await dialog.getByRole('button', { name: 'Save' }).click()
  await expect.poll(() => stored.current.name).toBe('Acme Two')
  expect(stored.current.timezone).toBe('Asia/Tokyo')
})

test('choosing a country determines the required postal address fields and available regions', async () => {
  worker.use(...workspaceHandlers(workspace))
  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)
  const dialog = await openSetting(screen, 'Edit postal address')
  await expect.element(dialog.getByRole('combobox', { name: /^Country/ })).toBeVisible()
  await expectAccessible()
  await expect.element(dialog.getByLabelText(/^Address line 1/)).not.toBeInTheDocument()
  await dialog.getByRole('combobox', { name: /^Country/ }).click()
  await screen.getByRole('option', { name: 'United States' }).click()

  const line1 = dialog.getByLabelText(/^Address line 1/)
  const line2 = dialog.getByLabelText(/^Address line 2/)
  const line3 = dialog.getByLabelText(/^Address line 3/)
  const locality = dialog.getByLabelText(/^City or locality/)
  const region = dialog.getByRole('combobox', { name: /^State or region/ })
  const postalCode = dialog.getByLabelText(/^Postal code/)
  await expect.element(line1).toBeRequired()
  await expect.element(line2).not.toBeRequired()
  await expect.element(line3).not.toBeRequired()
  await expect.element(locality).toBeRequired()
  await expect.element(region).toBeRequired()
  await expect.element(postalCode).toBeRequired()
  await region.click()
  await screen.getByRole('option', { name: 'California' }).click()
  await expect.element(region).toHaveValue('California')

  await dialog.getByRole('combobox', { name: /^Country/ }).click()
  await screen.getByRole('option', { name: 'Germany' }).click()
  await expect.element(region).not.toBeInTheDocument()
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
    ...workspaceHandlers(california),
    http.put<{ workspaceId: string }, SiteUpdateWorkspaceInput>(
      getSiteWorkspacesUpdateUrl(':workspaceId'),
      () =>
        siteRefusal(400, {
          fields: {
            'postalAddress.line1': 'This field is required',
            'postalAddress.postalCode': 'This field is required',
          },
        }),
    ),
  )
  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)
  const dialog = await openSetting(screen, 'Edit postal address')
  await screen.getByRole('combobox', { name: /^Country/ }).click()
  await screen.getByRole('option', { name: 'Germany' }).click()
  await dialog.getByRole('button', { name: 'Save' }).click()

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
    ...workspaceHandlers(stored),
    http.put<{ workspaceId: string }, SiteUpdateWorkspaceInput>(
      getSiteWorkspacesUpdateUrl(':workspaceId'),
      recording(writes, { workspace: { ...stored, name: 'Renamed' }, warnings: {} }),
    ),
  )
  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)
  const dialog = await openSetting(screen, 'Edit workspace name')
  await dialog.getByLabelText(/^Workspace name/).fill('Renamed')
  await dialog.getByRole('button', { name: 'Save' }).click()
  await expect
    .poll(() => writes)
    .toEqual([expect.objectContaining({ name: 'Renamed', postalAddress: stored.postalAddress })])
})

test('the country list and the address format are read together, and a save does not read them again', async () => {
  const reads: string[] = []
  const held = Promise.withResolvers<undefined>()
  worker.use(
    ...workspaceHandlers(california),
    http.get(getSitePostalAddressFormatsListCountriesUrl(), async () => {
      reads.push('countries')
      await held.promise
      return HttpResponse.json({ items: [{ code: 'US', name: 'United States' }] })
    }),
    http.get<{ country: string }>(getSitePostalAddressFormatsGetUrl(':country'), ({ params }) => {
      reads.push(`format ${params.country}`)
      return HttpResponse.json(answerOf(FORMATS, params.country))
    }),
    http.put<{ workspaceId: string }, SiteUpdateWorkspaceInput>(
      getSiteWorkspacesUpdateUrl(':workspaceId'),
      () => HttpResponse.json({ workspace: { ...california, name: 'Renamed' }, warnings: {} }),
    ),
  )
  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)
  const dialog = await openSetting(screen, 'Edit postal address')

  // The format is asked for while the country list is still out.
  await expect.poll(() => reads).toEqual(expect.arrayContaining(['countries', 'format US']))
  held.resolve(undefined)
  await expect.element(dialog.getByLabelText(/^Postal code/)).toHaveValue('94612')
  await dialog.getByRole('button', { name: 'Save' }).click()
  await expect.element(dialog).not.toBeInTheDocument()
  // The save invalidated every query; the reference data is static, so it was not read again.
  expect(reads.toSorted()).toEqual(['countries', 'format US'])
})

test('choosing another country starts a blank address in it', async () => {
  const writes: SiteUpdateWorkspaceInput[] = []
  worker.use(
    ...workspaceHandlers(california),
    http.put<{ workspaceId: string }, SiteUpdateWorkspaceInput>(
      getSiteWorkspacesUpdateUrl(':workspaceId'),
      async ({ request }) => {
        const body = await request.json()
        writes.push(body)
        return HttpResponse.json({
          workspace: { ...california, postalAddress: body.postalAddress },
          warnings: {},
        })
      },
    ),
  )
  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)
  const dialog = await openSetting(screen, 'Edit postal address')
  const country = screen.getByRole('combobox', { name: /^Country/ })
  await expect.element(screen.getByLabelText(/^Postal code/)).toHaveValue('94612')
  await country.click()
  await screen.getByRole('option', { name: 'Hong Kong' }).click()
  await expect.element(screen.getByLabelText(/^Postal code/)).not.toBeInTheDocument()
  await screen.getByLabelText(/^Address line 1/).fill('18 Nathan Road')
  const region = screen.getByRole('combobox', { name: /^State or region/ })
  await region.click()
  await screen.getByRole('option', { name: 'Kowloon' }).click()
  await dialog.getByRole('button', { name: 'Save' }).click()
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
    ...workspaceHandlers(california),
    http.put<{ workspaceId: string }, SiteUpdateWorkspaceInput>(
      getSiteWorkspacesUpdateUrl(':workspaceId'),
      recording(writes, { workspace, warnings: {} }),
    ),
  )
  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)
  const dialog = await openSetting(screen, 'Edit postal address')
  await screen.getByRole('button', { name: 'Clear postal address' }).click()
  await expect.element(screen.getByLabelText(/^Address line 1/)).not.toBeInTheDocument()
  await dialog.getByRole('button', { name: 'Save' }).click()
  await expect.poll(() => writes[0]?.postalAddress).toBeNull()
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
    http.get(getSiteWorkspacesListUrl(), () => HttpResponse.json([stored])),
    http.get<{ workspaceId: string }>(getSiteWorkspacesGetUrl(':workspaceId'), () =>
      HttpResponse.json(stored),
    ),
    http.put<{ workspaceId: string }, SiteUpdateWorkspaceInput>(
      getSiteWorkspacesUpdateUrl(':workspaceId'),
      async ({ request }) => {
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
      },
    ),
  )
  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)
  const address = settingOf(screen, 'Postal address')
  await expect.element(address.getByText('94612')).toBeInTheDocument()
  let dialog = await openSetting(screen, 'Edit postal address')
  await dialog.getByLabelText(/^Postal code/).fill('123')
  await dialog.getByRole('button', { name: 'Save' }).click()
  await expect.element(screen.getByText('Workspace updated')).toBeInTheDocument()
  await expect.element(dialog).not.toBeInTheDocument()

  // The modal is gone: the advice shows under the address the Workspace now holds.
  await expect.element(address.getByText('123')).toBeInTheDocument()
  await expect.element(address.getByText(warning)).toBeInTheDocument()
  dialog = await openSetting(screen, 'Edit postal address')
  await expect.element(dialog.getByLabelText(/^Postal code/)).toHaveAccessibleDescription(warning)
  await dialog.getByRole('button', { name: 'Cancel' }).click()

  // A rename sends the address as read, whose code the answer advises on again.
  dialog = await openSetting(screen, 'Edit workspace name')
  await dialog.getByLabelText(/^Workspace name/).fill('Renamed')
  await dialog.getByRole('button', { name: 'Save' }).click()
  await expect.poll(() => stored.name).toBe('Renamed')
  await expect.element(address.getByText(warning)).toBeInTheDocument()

  dialog = await openSetting(screen, 'Edit postal address')
  const code = dialog.getByLabelText(/^Postal code/)
  await code.fill('94612')
  await expect.element(dialog.getByText(warning)).not.toBeInTheDocument()
  await dialog.getByRole('button', { name: 'Save' }).click()
  await expect.poll(() => stored.postalAddress.postalCode).toBe('94612')
  await expect.element(address.getByText('94612')).toBeInTheDocument()
  await expect.element(screen.getByText(warning)).not.toBeInTheDocument()
})

test('shows the Send cap the platform set beside the Sending rules', async () => {
  const capped = { ...workspace, sendCap: { perDay: 5000, sentLast24h: 1200 } }
  worker.use(...workspaceHandlers(capped))

  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)

  await expect.element(screen.getByRole('heading', { name: 'Send cap' })).toBeInTheDocument()
  await expect.element(screen.getByText('5,000 per 24 hours')).toBeInTheDocument()
  await expect.element(screen.getByText('Set by the platform')).toBeInTheDocument()
  await expect.element(screen.getByText('Sent in the last 24 h: 1,200 / 5,000')).toBeInTheDocument()
})

test('shows no Send cap when none applies', async () => {
  const uncapped = { ...workspace, sendCap: null }
  worker.use(...workspaceHandlers(uncapped))

  const { screen } = await renderWithRouter(<GeneralPage />, GENERAL_ROUTE)

  await expect
    .element(settingOf(screen, 'Workspace name').getByText('Acme', { exact: true }))
    .toBeInTheDocument()
  await expect.element(screen.getByRole('heading', { name: 'Send cap' })).not.toBeInTheDocument()
  await expect.element(screen.getByText('Set by the platform')).not.toBeInTheDocument()
})
