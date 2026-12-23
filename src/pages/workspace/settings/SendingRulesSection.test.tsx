import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import type {
  Permission,
  SiteSendingRulesResource,
  SiteWorkspaceResource,
  SiteReplaceSendingRulesInput,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteWorkspacesListMockHandler,
  getSiteWorkspacesGetSendingRulesMockHandler,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import {
  getSiteWorkspacesGetSendingRulesUrl,
  getSiteWorkspacesReplaceSendingRulesUrl,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { workspace as workspacePayload } from '../../../test/payloads.ts'
import { recording } from '../../../test/recording.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { revisioned } from '../../../test/revisioned.ts'
import { siteRefusal } from '../../../test/siteRefusal.ts'
import { worker } from '../../../test/worker.ts'
import { SendingRulesSection } from './SendingRulesSection.tsx'

const workspace = (permissions: Permission[]): SiteWorkspaceResource =>
  workspacePayload({
    postalAddress: null,
    permissions,
  })

const open = { open: true, opens: '08:00', closes: '20:00' }
const closed = { open: false, opens: '08:00', closes: '20:00' }

const defaults: SiteSendingRulesResource = {
  frequencyCaps: [{ channel: 'sms', country: null, maxMessages: 3, periodMinutes: 1440 }],
  sendingWindows: [
    {
      channel: 'sms',
      country: null,
      days: {
        monday: open,
        tuesday: closed,
        wednesday: closed,
        thursday: closed,
        friday: closed,
        saturday: closed,
        sunday: { open: true, opens: '18:00', closes: '00:00' },
      },
    },
  ],
  revision: 3,
}

test('workspace:update changes a cap and saves the rules as read', async () => {
  const stored = revisioned(defaults)
  const bodies: unknown[] = []
  worker.use(
    getSiteWorkspacesListMockHandler([workspace(['workspace:update'])]),
    http.get<{ workspaceId: string }>(getSiteWorkspacesGetSendingRulesUrl(':workspaceId'), () =>
      HttpResponse.json(stored.current),
    ),
    http.put<{ workspaceId: string }, SiteReplaceSendingRulesInput>(
      getSiteWorkspacesReplaceSendingRulesUrl(':workspaceId'),
      async ({ request }) => {
        const body = await request.json()
        bodies.push(body)
        return stored.write(() => ({ frequencyCaps: body.frequencyCaps }))
      },
    ),
  )
  const { screen } = await renderWithRouter(
    <SendingRulesSection workspace={workspace(['workspace:update'])} />,
  )

  await expect
    .element(screen.getByText(/SMS: at most 3 marketing messages to one recipient per 1 day/))
    .toBeInTheDocument()
  const pencil = screen.getByRole('button', { name: 'Edit frequency caps' })
  await pencil.click()
  const dialog = screen.getByRole('dialog', { name: 'Frequency caps' })
  await expect.element(dialog.getByRole('checkbox', { name: 'Monday' })).not.toBeInTheDocument()
  await expectAccessible()
  await dialog.getByRole('textbox', { name: 'Maximum' }).fill('2')
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect.element(dialog).not.toBeInTheDocument()
  await expect.element(pencil).toHaveFocus()
  await expect
    .element(screen.getByText(/SMS: at most 2 marketing messages to one recipient per 1 day/))
    .toBeInTheDocument()

  expect(bodies).toEqual([
    {
      frequencyCaps: [{ channel: 'sms', country: null, maxMessages: 2, periodMinutes: 1440 }],
      sendingWindows: defaults.sendingWindows,
      revision: 3,
    },
  ])
})

test('without workspace:update the rules show and offer no change', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace([])]),
    getSiteWorkspacesGetSendingRulesMockHandler(defaults),
  )
  const { screen } = await renderWithRouter(<SendingRulesSection workspace={workspace([])} />)

  await expect
    .element(screen.getByText('SMS: Monday 8:00 AM–8:00 PM and Sunday 6:00 PM–12:00 AM'))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Edit frequency caps' }))
    .not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Edit sending windows' }))
    .not.toBeInTheDocument()
})

// Consecutive days with the same hours read as one run, and a week open alike every day as every day.
test('a window reads its days as runs of the same hours', async () => {
  const weekdays = { open: true, opens: '08:00', closes: '20:00' }
  const weekend = { open: true, opens: '10:00', closes: '18:00' }
  const allDay = { open: true, opens: '00:00', closes: '00:00' }
  worker.use(
    getSiteWorkspacesListMockHandler([workspace([])]),
    getSiteWorkspacesGetSendingRulesMockHandler({
      ...defaults,
      sendingWindows: [
        {
          channel: 'sms',
          country: null,
          days: {
            monday: allDay,
            tuesday: allDay,
            wednesday: allDay,
            thursday: allDay,
            friday: allDay,
            saturday: allDay,
            sunday: allDay,
          },
        },
        {
          channel: 'sms',
          country: 'DE',
          days: {
            monday: weekdays,
            tuesday: weekdays,
            wednesday: weekdays,
            thursday: weekdays,
            friday: weekdays,
            saturday: weekend,
            sunday: closed,
          },
        },
      ],
    }),
  )
  const { screen } = await renderWithRouter(<SendingRulesSection workspace={workspace([])} />)

  await expect.element(screen.getByText('SMS: Every day around the clock')).toBeInTheDocument()
  await expect
    .element(
      screen.getByText(
        'SMS in Germany: Monday–Friday 8:00 AM–8:00 PM and Saturday 10:00 AM–6:00 PM',
      ),
    )
    .toBeInTheDocument()
})

// A day of a window opens and closes by its own inputs, and the Save sends the week as the form
// holds it: a closed day keeps the hours it shows.
test('opening a day of a window sends the week with its hours', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSiteWorkspacesListMockHandler([workspace(['workspace:update'])]),
    getSiteWorkspacesGetSendingRulesMockHandler(defaults),
    http.put<{ workspaceId: string }, SiteReplaceSendingRulesInput>(
      getSiteWorkspacesReplaceSendingRulesUrl(':workspaceId'),
      recording(bodies, defaults),
    ),
  )
  const { screen } = await renderWithRouter(
    <SendingRulesSection workspace={workspace(['workspace:update'])} />,
  )

  await screen.getByRole('button', { name: 'Edit sending windows' }).click()
  await screen.getByRole('checkbox', { name: 'Tuesday' }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  const [smsWindow] = defaults.sendingWindows
  await expect
    .poll(() => bodies)
    .toEqual([
      {
        ...defaults,
        sendingWindows: [{ ...smsWindow, days: { ...smsWindow?.days, tuesday: open } }],
      },
    ])
})

// The server names a day by the field the form shows it in: its refusal shows under it, and no
// toast repeats it.
test('a refusal of a window day shows under that day', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace(['workspace:update'])]),
    getSiteWorkspacesGetSendingRulesMockHandler(defaults),
    http.put<{ workspaceId: string }, SiteReplaceSendingRulesInput>(
      getSiteWorkspacesReplaceSendingRulesUrl(':workspaceId'),
      () =>
        siteRefusal(400, {
          fields: { 'sendingWindows[0].days.monday.closes': 'Close after it opens.' },
        }),
    ),
  )
  const { screen } = await renderWithRouter(
    <SendingRulesSection workspace={workspace(['workspace:update'])} />,
  )

  await screen.getByRole('button', { name: 'Edit sending windows' }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('Close after it opens.')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('textbox', { name: 'Monday closes at' }))
    .toHaveAttribute('aria-invalid', 'true')
  await expect.element(screen.getByText('Could not save the sending rules')).not.toBeInTheDocument()
})

// A window open on no day is the window's as a whole, which no one input shows: it shows under the
// list of windows (placeRefusals places it on the nearest field on screen), and no toast repeats
// it.
test('a window that never opens is refused under the windows', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace(['workspace:update'])]),
    getSiteWorkspacesGetSendingRulesMockHandler(defaults),
    http.put<{ workspaceId: string }, SiteReplaceSendingRulesInput>(
      getSiteWorkspacesReplaceSendingRulesUrl(':workspaceId'),
      () =>
        siteRefusal(400, {
          fields: { 'sendingWindows[0].days': 'The sending window never opens.' },
        }),
    ),
  )
  const { screen } = await renderWithRouter(
    <SendingRulesSection workspace={workspace(['workspace:update'])} />,
  )

  await screen.getByRole('button', { name: 'Edit sending windows' }).click()
  await screen.getByRole('checkbox', { name: 'Monday' }).click()
  await screen.getByRole('checkbox', { name: 'Sunday' }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('The sending window never opens.')).toBeVisible()
  await expect.element(screen.getByText('Could not save the sending rules')).not.toBeInTheDocument()
})

test('removing the last cap by keyboard keeps the focus in the list', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace(['workspace:update'])]),
    getSiteWorkspacesGetSendingRulesMockHandler({
      ...defaults,
      frequencyCaps: ['DE', 'FR'].map((country) => ({
        channel: 'sms',
        country,
        maxMessages: 3,
        periodMinutes: 1440,
      })),
    }),
  )
  const { screen } = await renderWithRouter(
    <SendingRulesSection workspace={workspace(['workspace:update'])} />,
  )
  await screen.getByRole('button', { name: 'Edit frequency caps' }).click()
  // The dialog takes the focus once it is open; a focus set before that would be lost to it.
  await expect.element(screen.getByRole('button', { name: 'Close' })).toHaveFocus()
  const removes = screen.getByRole('button', { name: 'Remove cap' })
  const second = removes.nth(1)
  await expect.element(second).toBeVisible()

  second.element().focus()
  await userEvent.keyboard('{Enter}')
  await expect.element(second).not.toBeInTheDocument()
  await expect.element(removes).toHaveFocus()

  await userEvent.keyboard('{Enter}')
  await expect.element(removes).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Add cap' })).toHaveFocus()
})

test('removing the last sending window by keyboard keeps the focus in the list', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace(['workspace:update'])]),
    getSiteWorkspacesGetSendingRulesMockHandler({
      ...defaults,
      sendingWindows: defaults.sendingWindows.flatMap((window) => [
        window,
        { ...window, country: 'DE' },
      ]),
    }),
  )
  const { screen } = await renderWithRouter(
    <SendingRulesSection workspace={workspace(['workspace:update'])} />,
  )
  await screen.getByRole('button', { name: 'Edit sending windows' }).click()
  // The dialog takes the focus once it is open; a focus set before that would be lost to it.
  await expect.element(screen.getByRole('button', { name: 'Close' })).toHaveFocus()
  const removes = screen.getByRole('button', { name: 'Remove window' })
  const second = removes.nth(1)
  await expect.element(second).toBeVisible()

  second.element().focus()
  await userEvent.keyboard('{Enter}')
  await expect.element(second).not.toBeInTheDocument()
  await expect.element(removes).toHaveFocus()

  await userEvent.keyboard('{Enter}')
  await expect.element(removes).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Add country window' })).toHaveFocus()
})
