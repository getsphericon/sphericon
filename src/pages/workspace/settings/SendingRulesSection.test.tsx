import { expect, test } from 'vitest'

import {
  handleSiteWorkspacesGetSendingRules,
  handleSiteWorkspacesList,
  handleSiteWorkspacesReplaceSendingRules,
} from '../../../generated/site/msw.gen.ts'
import type {
  Permission,
  SiteSendingRulesResource,
  SiteWorkspaceResource,
} from '../../../generated/site/types.gen.ts'
import { workspace as workspacePayload } from '../../../test/payloads.ts'
import { problem } from '../../../test/problem.ts'
import { recording } from '../../../test/recording.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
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
  const bodies: unknown[] = []
  worker.use(
    handleSiteWorkspacesList({ body: [workspace(['workspace:update'])] }),
    handleSiteWorkspacesGetSendingRules({ body: defaults }),
    handleSiteWorkspacesReplaceSendingRules(recording(bodies, defaults)),
  )
  const { screen } = await renderWithRouter(
    <SendingRulesSection workspace={workspace(['workspace:update'])} />,
  )

  await expect
    .element(screen.getByText(/SMS: at most 3 marketing messages to one recipient per 1 day/))
    .toBeInTheDocument()
  await expect.element(screen.getByText(/no table of laws/)).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Change' }).click()
  await screen.getByRole('textbox', { name: 'Maximum' }).fill('2')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        frequencyCaps: [{ channel: 'sms', country: null, maxMessages: 2, periodMinutes: 1440 }],
        sendingWindows: defaults.sendingWindows,
        revision: 3,
      },
    ])
})

test('without workspace:update the rules show and offer no change', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [workspace([])] }),
    handleSiteWorkspacesGetSendingRules({ body: defaults }),
  )
  const { screen } = await renderWithRouter(<SendingRulesSection workspace={workspace([])} />)

  await expect
    .element(screen.getByText('SMS: Monday 08:00–20:00, Sunday 18:00–24:00'))
    .toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Change' })).not.toBeInTheDocument()
})

// A day of a window opens and closes by its own inputs, and the Save sends the week as the form
// holds it: a closed day keeps the hours it shows.
test('opening a day of a window sends the week with its hours', async () => {
  const bodies: unknown[] = []
  worker.use(
    handleSiteWorkspacesList({ body: [workspace(['workspace:update'])] }),
    handleSiteWorkspacesGetSendingRules({ body: defaults }),
    handleSiteWorkspacesReplaceSendingRules(recording(bodies, defaults)),
  )
  const { screen } = await renderWithRouter(
    <SendingRulesSection workspace={workspace(['workspace:update'])} />,
  )

  await screen.getByRole('button', { name: 'Change' }).click()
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
    handleSiteWorkspacesList({ body: [workspace(['workspace:update'])] }),
    handleSiteWorkspacesGetSendingRules({ body: defaults }),
    handleSiteWorkspacesReplaceSendingRules(() =>
      problem(422, {
        title: 'Unprocessable',
        errors: { 'sendingWindows[0].days.monday.closes': ['Close after it opens.'] },
      }),
    ),
  )
  const { screen } = await renderWithRouter(
    <SendingRulesSection workspace={workspace(['workspace:update'])} />,
  )

  await screen.getByRole('button', { name: 'Change' }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('Close after it opens.')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('textbox', { name: 'Monday closes at' }))
    .toHaveAttribute('aria-invalid', 'true')
  await expect.element(screen.getByText('Could not save the sending rules')).not.toBeInTheDocument()
})

// A window open on no day is the window's as a whole, which no one input shows: it shows under the
// list of windows (showFieldErrors places it on the nearest field on screen), and no toast repeats
// it.
test('a window that never opens is refused under the windows', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [workspace(['workspace:update'])] }),
    handleSiteWorkspacesGetSendingRules({ body: defaults }),
    handleSiteWorkspacesReplaceSendingRules(() =>
      problem(422, {
        title: 'Unprocessable',
        detail: 'The sending window never opens.',
        errors: { 'sendingWindows[0].days': ['The sending window never opens.'] },
      }),
    ),
  )
  const { screen } = await renderWithRouter(
    <SendingRulesSection workspace={workspace(['workspace:update'])} />,
  )

  await screen.getByRole('button', { name: 'Change' }).click()
  await screen.getByRole('checkbox', { name: 'Monday' }).click()
  await screen.getByRole('checkbox', { name: 'Sunday' }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('The sending window never opens.')).toBeVisible()
  await expect.element(screen.getByText('Could not save the sending rules')).not.toBeInTheDocument()
})
