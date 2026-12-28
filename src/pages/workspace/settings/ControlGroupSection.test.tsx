import { http } from 'msw'
import { expect, test } from 'vitest'

import type {
  ControlGroupPeriodReport,
  Permission,
  SiteControlGroupResource,
  SiteUpdateControlGroupInput,
  SiteWorkspaceResource,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteWorkspacesListMockHandler,
  getSiteWorkspacesGetControlGroupMockHandler,
  getSiteWorkspacesGetControlGroupReportMockHandler,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { getSiteWorkspacesUpdateControlGroupUrl } from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { workspace as workspacePayload } from '../../../test/payloads.ts'
import { recording } from '../../../test/recording.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { worker } from '../../../test/worker.ts'
import { ControlGroupSection } from './ControlGroupSection.tsx'

const workspace = (permissions: Permission[]): SiteWorkspaceResource =>
  workspacePayload({
    collectKey: 'ck',
    postalAddress: null,
    permissions,
    role: 'admin',
  })

const off: SiteControlGroupResource = { enabled: false, share: 5, startedAt: null, revision: 4 }

const march: ControlGroupPeriodReport = {
  startedAt: '2026-03-01T00:00:00Z',
  endedAt: '2026-04-01T00:00:00Z',
  share: 10,
  reportingCurrency: 'USD',
  controlGroupContacts: 185,
  restContacts: 1815,
  revenuePerContact: { controlGroup: 7, rest: 2.75, difference: -4.25, lower: -9, upper: 0.5 },
  orderingShare: {
    controlGroup: 0.01,
    rest: 0.0011,
    difference: -0.0089,
    lower: null,
    upper: null,
  },
  ordersPerContact: {
    controlGroup: 0.011,
    rest: 0.0017,
    difference: -0.0093,
    lower: null,
    upper: null,
  },
  results: [],
}

const marchWithResults: ControlGroupPeriodReport = {
  ...march,
  results: [
    {
      resultId: '2',
      name: 'Trial started',
      contactShare: {
        controlGroup: 0.05,
        rest: 0.09,
        difference: 0.04,
        lower: 0.01,
        upper: 0.07,
      },
    },
    {
      resultId: '1',
      name: 'Call booked',
      contactShare: {
        controlGroup: 0,
        rest: 0.02,
        difference: 0.02,
        lower: null,
        upper: null,
      },
    },
  ],
}

test('revenue:configure turns the control group on at the share it chooses', async () => {
  const sent: SiteUpdateControlGroupInput[] = []
  worker.use(
    getSiteWorkspacesListMockHandler([workspace(['revenue:configure'])]),
    getSiteWorkspacesGetControlGroupMockHandler(off),
    getSiteWorkspacesGetControlGroupReportMockHandler({ periods: [] }),
    http.put<{ workspaceId: string }, SiteUpdateControlGroupInput>(
      getSiteWorkspacesUpdateControlGroupUrl(':workspaceId'),
      recording(sent, { ...off, enabled: true, startedAt: '2026-11-28T00:00:00Z', revision: 5 }),
    ),
  )

  const { screen } = await renderWithRouter(
    <ControlGroupSection workspace={workspace(['revenue:configure'])} />,
  )

  await expect
    .element(
      screen.getByText('No figures yet: the report starts when the control group is turned on'),
    )
    .toBeInTheDocument()
  await expectAccessible()
  await screen.getByRole('button', { name: 'Turn on' }).click()
  await screen.getByRole('textbox', { name: /Share held back/ }).fill('10')
  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Turn on' }).click()

  await expect.poll(() => sent).toEqual([{ enabled: true, share: 10 }])
})

test('every member reads the report of each period, and a member changes nothing', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace([])]),
    getSiteWorkspacesGetControlGroupMockHandler(off),
    getSiteWorkspacesGetControlGroupReportMockHandler({ periods: [march] }),
  )

  const { screen } = await renderWithRouter(<ControlGroupSection workspace={workspace([])} />)

  await expect.element(screen.getByText('The control group is off')).toBeInTheDocument()
  await expect.element(screen.getByText(/10% held back/)).toBeInTheDocument()
  await expect.element(screen.getByRole('cell', { name: '185' })).toBeInTheDocument()
  await expect.element(screen.getByRole('cell', { name: '$7.00' })).toBeInTheDocument()
  await expect.element(screen.getByText('95% interval: -$9.00 to $0.50')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Turn on' })).not.toBeInTheDocument()
})

test('each period has a row for every Result, in the order the report gives them', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace([])]),
    getSiteWorkspacesGetControlGroupMockHandler(off),
    getSiteWorkspacesGetControlGroupReportMockHandler({ periods: [marchWithResults] }),
  )

  const { screen } = await renderWithRouter(<ControlGroupSection workspace={workspace([])} />)

  await expect.element(screen.getByRole('row', { name: /Trial started/ })).toBeInTheDocument()
  const names = screen
    .getByRole('row')
    .elements()
    .map((row) => row.querySelector('td')?.textContent)
  expect(names.slice(-3)).toEqual(['Orders per contact', 'Trial started', 'Call booked'])
  await expect
    .element(screen.getByRole('row', { name: /Trial started/ }))
    .toHaveTextContent('Trial started5%9%4%95% interval: 1% to 7%')
  await expect
    .element(screen.getByRole('row', { name: /Call booked/ }))
    .toHaveTextContent('Call booked0%2%2%-')
  await expectAccessible()
})

test('a reset before 30 days says the period is short, then draws a new group', async () => {
  const sent: SiteUpdateControlGroupInput[] = []
  const running: SiteControlGroupResource = {
    enabled: true,
    share: 5,
    startedAt: new Date(Date.now() - 2 * 24 * 60 * 60 * 1000).toISOString(),
    revision: 6,
  }
  worker.use(
    getSiteWorkspacesListMockHandler([workspace(['revenue:configure'])]),
    getSiteWorkspacesGetControlGroupMockHandler(running),
    getSiteWorkspacesGetControlGroupReportMockHandler({ periods: [] }),
    http.put<{ workspaceId: string }, SiteUpdateControlGroupInput>(
      getSiteWorkspacesUpdateControlGroupUrl(':workspaceId'),
      recording(sent, { ...running, revision: 7 }),
    ),
  )

  const { screen } = await renderWithRouter(
    <ControlGroupSection workspace={workspace(['revenue:configure'])} />,
  )

  await screen.getByRole('button', { name: 'Reset group' }).click()
  const dialog = screen.getByRole('dialog')
  await expect.element(dialog.getByText(/began less than 30 days ago/)).toBeInTheDocument()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Reset group' }).click()

  await expect.poll(() => sent).toEqual([{ reset: true }])
})
