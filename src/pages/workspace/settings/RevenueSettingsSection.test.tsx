import { omit } from 'es-toolkit'
import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  handleSiteWorkspacesGetRevenueSettings,
  handleSiteWorkspacesList,
  handleSiteWorkspacesUpdateRevenueSettings,
} from '../../../generated/site/msw.gen.ts'
import type {
  Permission,
  SiteRevenueSettingsResource,
  SiteWorkspaceResource,
} from '../../../generated/site/types.gen.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { workspace as workspacePayload } from '../../../test/payloads.ts'
import { problem } from '../../../test/problem.ts'
import type { Screen } from '../../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { revisioned } from '../../../test/revisioned.ts'
import { worker } from '../../../test/worker.ts'
import { RevenueSettingsSection } from './RevenueSettingsSection.tsx'

const workspace = (permissions: Permission[]): SiteWorkspaceResource =>
  workspacePayload({
    collectKey: 'ck',
    postalAddress: null,
    permissions,
    role: 'member',
  })

const unset: SiteRevenueSettingsResource = {
  reportingCurrency: null,
  attributionWindowDays: 5,
  revision: 1,
}

// A setting of the section: its label over its value, found by the label.
const settingOf = (screen: Screen, label: string) =>
  screen.getByRole('group', { name: label, exact: true })

test('revenue:configure chooses the reporting currency in its modal', async () => {
  const stored = revisioned<SiteRevenueSettingsResource>(unset)
  const bodies: unknown[] = []
  worker.use(
    handleSiteWorkspacesList({ body: [workspace(['revenue:configure'])] }),
    handleSiteWorkspacesGetRevenueSettings(() => HttpResponse.json(stored.current)),
    handleSiteWorkspacesUpdateRevenueSettings(async ({ request }) => {
      const body = await request.json()
      bodies.push(body)
      // The read revision is not a change: the store moves its own.
      return stored.write(() => omit(body, ['revision']))
    }),
  )
  const { screen } = await renderWithRouter(
    <RevenueSettingsSection workspace={workspace(['revenue:configure'])} />,
  )

  await expect.element(settingOf(screen, 'Reporting currency').getByText('—')).toBeInTheDocument()
  const pencil = screen.getByRole('button', { name: 'Edit reporting currency' })
  await pencil.click()
  const dialog = screen.getByRole('dialog', { name: 'Reporting currency' })
  await expectAccessible()
  await expect
    .element(dialog.getByRole('textbox', { name: /Attribution window/ }))
    .not.toBeInTheDocument()
  await dialog.getByRole('combobox', { name: 'Reporting currency' }).fill('EUR')
  await screen.getByRole('option', { name: 'EUR' }).click()
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect.element(dialog).not.toBeInTheDocument()
  await expect.element(pencil).toHaveFocus()
  await expect.element(settingOf(screen, 'Reporting currency').getByText('EUR')).toBeInTheDocument()
  expect(bodies).toEqual([{ reportingCurrency: 'EUR', attributionWindowDays: 5, revision: 1 }])
})

// A read gives a currency not chosen yet as null, which the update takes and keeps (ADR 0206).
test('revenue:configure saves the attribution window before a currency is chosen', async () => {
  const stored = revisioned<SiteRevenueSettingsResource>(unset)
  const bodies: unknown[] = []
  worker.use(
    handleSiteWorkspacesList({ body: [workspace(['revenue:configure'])] }),
    handleSiteWorkspacesGetRevenueSettings(() => HttpResponse.json(stored.current)),
    handleSiteWorkspacesUpdateRevenueSettings(async ({ request }) => {
      const body = await request.json()
      bodies.push(body)
      // The read revision is not a change: the store moves its own.
      return stored.write(() => omit(body, ['revision']))
    }),
  )
  const { screen } = await renderWithRouter(
    <RevenueSettingsSection workspace={workspace(['revenue:configure'])} />,
  )

  await expect
    .element(settingOf(screen, 'Attribution window (days)').getByText('5'))
    .toBeInTheDocument()
  await screen.getByRole('button', { name: 'Edit attribution window' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Attribution window (days)' })
  await expectAccessible()
  await dialog.getByRole('textbox', { name: /Attribution window/ }).fill('7')
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect
    .element(settingOf(screen, 'Attribution window (days)').getByText('7'))
    .toBeInTheDocument()
  expect(bodies).toEqual([{ reportingCurrency: null, attributionWindowDays: 7, revision: 1 }])
})

test('without revenue:configure both values show as text', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [workspace([])] }),
    handleSiteWorkspacesGetRevenueSettings({
      body: { reportingCurrency: 'USD', attributionWindowDays: 9, revision: 1 },
    }),
  )
  const { screen } = await renderWithRouter(<RevenueSettingsSection workspace={workspace([])} />)

  await expect.element(settingOf(screen, 'Reporting currency').getByText('USD')).toBeInTheDocument()
  await expect
    .element(settingOf(screen, 'Attribution window (days)').getByText('9'))
    .toBeInTheDocument()
  await expect.element(screen.getByRole('button')).not.toBeInTheDocument()
})

test('says why when the server refuses the currency, and keeps the modal open', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [workspace(['revenue:configure'])] }),
    handleSiteWorkspacesGetRevenueSettings({ body: unset }),
    handleSiteWorkspacesUpdateRevenueSettings(() =>
      problem(422, {
        title: 'Validation failed',
        errors: { reportingCurrency: ['unknown currency: use an ISO 4217 code such as EUR'] },
      }),
    ),
  )
  const { screen } = await renderWithRouter(
    <RevenueSettingsSection workspace={workspace(['revenue:configure'])} />,
  )

  await screen.getByRole('button', { name: 'Edit reporting currency' }).click()
  const dialog = screen.getByRole('dialog')
  const currency = dialog.getByRole('combobox', { name: 'Reporting currency' })
  await currency.fill('EUR')
  await screen.getByRole('option', { name: 'EUR' }).click()
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect.element(currency).toHaveAccessibleDescription(/unknown currency/)
  await expect.element(dialog).toBeInTheDocument()
})
