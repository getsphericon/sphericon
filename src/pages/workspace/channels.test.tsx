import { expect, test } from 'vitest'

import {
  handleSiteIntegrationsList,
  handleSiteWorkspacesList,
} from '../../generated/site/msw.gen.ts'
import { Route } from '../../routes/workspaces/$workspaceId/settings/channels/index.tsx'
import { Route as smsRoute } from '../../routes/workspaces/$workspaceId/settings/channels/sms.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { emailIntegration, testId, workspace } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { ChannelsPage } from './channels.tsx'
import { SmsSettingsPage } from './settings/sms.tsx'

const smsMount = routeMount(smsRoute, { workspaceId: 'TestWs01' })
const mount = {
  ...routeMount(Route, { workspaceId: 'TestWs01' }),
  destinations: [{ route: smsRoute, ui: <SmsSettingsPage /> }],
}

test('shows every channel before setup and distinguishes disabled providers', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [workspace()] }),
    handleSiteIntegrationsList({ body: [emailIntegration(testId(1), 'SMTP', { enabled: false })] }),
  )
  const { screen } = await renderWithRouter(<ChannelsPage />, mount)

  const channels = [
    ['email', 'Email'],
    ['telegram', 'Telegram'],
    ['sms', 'SMS'],
  ] as const
  await Promise.all(
    channels.map(async ([channel, label]) => {
      const link = screen.getByRole('link', { name: label, exact: true })
      await expect.element(link).toHaveAttribute('href', `${mount.initialPath}/${channel}`)
      await expect.element(link).toHaveStyle({ cursor: 'pointer' })
    }),
  )
  await expectAccessible()
  await Promise.all(
    ['Web Push', 'WhatsApp', 'Mobile Push'].map(async (name) => {
      const row = screen.getByRole('row', { name: name + ' In development' })
      await expect.element(row).toBeVisible()
      await expect.element(screen.getByRole('link', { name, exact: true })).not.toBeInTheDocument()
    }),
  )
  await Promise.all(
    ['Email Disabled', 'Telegram Not connected', 'SMS Not connected'].map(async (name) => {
      const channel = screen.getByRole('row', { name })
      await expect.element(channel).toBeVisible()
    }),
  )

  await screen
    .getByRole('row', { name: 'Web Push In development' })
    .getByRole('cell', { name: 'In development' })
    .click()
  const sms = screen.getByRole('row', { name: 'SMS Not connected' })
  await sms.getByRole('cell', { name: 'Not connected' }).click()
  await expect.element(screen.getByRole('heading', { name: 'SMS', exact: true })).toBeVisible()
})

test('SMS setup offers the SMS provider', async () => {
  worker.use(
    handleSiteIntegrationsList({ body: [] }),
    handleSiteWorkspacesList({ body: [workspace({ permissions: ['integrations:manage'] })] }),
  )
  const { screen } = await renderWithRouter(<SmsSettingsPage />, smsMount)
  await screen.getByRole('button', { name: 'Add integration' }).click()
  const dialog = screen.getByRole('dialog')
  await expect.element(dialog.getByRole('button', { name: /Twilio/ })).toBeVisible()
  await expectAccessible()
  await expect.element(dialog.getByRole('button', { name: 'SMTP' })).not.toBeInTheDocument()
})
