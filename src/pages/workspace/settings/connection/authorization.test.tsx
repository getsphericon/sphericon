import { http, HttpResponse } from 'msw'
import { expect, onTestFinished, test, vi } from 'vitest'

import type { SiteStartConnectionOAuthInput } from '../../../../generated/site-orval/models.ts'
import { getSiteConnectionsCatalogMockHandler } from '../../../../generated/site-orval/site-connections/site-connections.msw.ts'
import {
  getSiteConnectionsCreateOAuthAttemptUrl,
  getSiteConnectionsCreateUrl,
} from '../../../../generated/site-orval/site-connections/site-connections.ts'
import { expectAccessible } from '../../../../test/expectAccessible.ts'
import { SHOPIFY_SETUP_PROVIDER } from '../../../../test/payloads.ts'
import { renderWithRouter } from '../../../../test/renderWithRouter.tsx'
import { connection } from '../../../../test/sendingProviders.ts'
import { siteRefusal } from '../../../../test/siteRefusal.ts'
import { worker } from '../../../../test/worker.ts'
import { clearOAuthDraft, readOAuthDraft } from '../../../../utils/oauthDraft.ts'
import { ConnectionAccountSettings } from './ConnectionAccountSettings.tsx'
import { NewAccountConnection } from './NewAccountConnection.tsx'

// A scheme nothing answers: following it leaves the page where it is.
const AUTHORIZATION_URL = 'fixture-provider:authorize?state=101.attempt'

const severalProperties = {
  ...SHOPIFY_SETUP_PROVIDER,
  accountSchema: JSON.stringify({
    type: 'object',
    required: ['shop', 'zone', 'accessKey'],
    'x-identity': ['shop'],
    properties: {
      shop: { type: 'string', title: 'Shop' },
      zone: { type: 'string', title: 'Zone' },
      accessKey: { type: 'string', title: 'Access key', writeOnly: true },
    },
  }),
}

const oneProperty = {
  ...SHOPIFY_SETUP_PROVIDER,
  accountSchema: JSON.stringify({
    type: 'object',
    required: ['shop'],
    properties: { shop: { type: 'string', title: 'Shop' } },
  }),
}

const authorized = connection(1, SHOPIFY_SETUP_PROVIDER.providerId, {
  name: 'North store',
  oauthMetadata: { account: 'north.example.com', hasAuthorization: true, grantedScopes: [] },
})

// Answers each start with the next of `answers` and returns what was sent.
function serveStarts(...answers: Array<() => Response>) {
  const sent: SiteStartConnectionOAuthInput[] = []
  worker.use(
    http.post<{ workspaceId: string }, SiteStartConnectionOAuthInput>(
      getSiteConnectionsCreateOAuthAttemptUrl(':workspaceId'),
      async ({ request }) => {
        sent.push(await request.json())
        return answers[sent.length - 1]?.()
      },
    ),
  )
  return sent
}

const redirect = () => HttpResponse.json({ authorizationUrl: AUTHORIZATION_URL }, { status: 201 })

test('authorizing again asks for several settings and shows a refusal under its field', async () => {
  const sent = serveStarts(
    () =>
      siteRefusal(400, {
        fields: { 'authorization.zone': 'No such zone' },
        form: 'Check the form',
      }),
    redirect,
  )
  worker.use(getSiteConnectionsCatalogMockHandler([severalProperties]))
  const { screen } = await renderWithRouter(
    <ConnectionAccountSettings
      workspaceId="101"
      connection={authorized}
      entry={severalProperties}
      canManage
      onDelete={vi.fn<() => void>()}
    />,
  )

  await screen.getByRole('button', { name: 'Reauthorize' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Reauthorize' })
  await expect.element(dialog.getByRole('textbox', { name: 'Zone' })).toBeVisible()
  await expectAccessible()
  await dialog.getByRole('textbox', { name: 'Zone' }).fill('north')
  await dialog.getByLabelText(/^Access key/).fill('example-access-key')
  await dialog.getByRole('button', { name: 'Continue to authorization' }).click()
  await expect
    .element(dialog.getByRole('textbox', { name: 'Zone' }))
    .toHaveAccessibleDescription(/No such zone/)

  await dialog.getByRole('textbox', { name: 'Zone' }).fill('south')
  await dialog.getByRole('button', { name: 'Continue to authorization' }).click()

  await expect
    .poll(() => sent.at(-1))
    .toEqual({
      name: 'North store',
      providerId: 'shopify',
      connectionId: authorized.id,
      authorization: {
        shop: 'north.example.com',
        zone: 'south',
        accessKey: 'example-access-key',
      },
    })
})

test('authorizing again an account with one setting leaves at once', async () => {
  const sent = serveStarts(redirect)
  worker.use(getSiteConnectionsCatalogMockHandler([oneProperty]))
  const { screen } = await renderWithRouter(
    <ConnectionAccountSettings
      workspaceId="101"
      connection={authorized}
      entry={oneProperty}
      canManage
      onDelete={vi.fn<() => void>()}
    />,
  )

  await screen.getByRole('button', { name: 'Reauthorize' }).click()

  await expect
    .poll(() => sent)
    .toEqual([{ name: '', providerId: 'shopify', connectionId: authorized.id }])
})

test('a new Connection keeps its name and account for the return, and no other setting', async () => {
  onTestFinished(() => clearOAuthDraft('101'))
  serveStarts(redirect)
  const form = (
    <NewAccountConnection
      workspaceId="101"
      provider={severalProperties}
      onCancel={vi.fn<() => void>()}
      onSaved={vi.fn<() => void>()}
    />
  )
  const { screen } = await renderWithRouter(form)
  await screen.getByRole('textbox', { name: 'Name' }).fill('South store')
  await screen.getByRole('textbox', { name: 'Shop' }).fill('south.example.com')
  await screen.getByRole('textbox', { name: 'Zone' }).fill('south')
  await screen.getByLabelText(/^Access key/).fill('example-access-key')
  await screen.getByRole('button', { name: 'Continue to authorization' }).click()

  await expect
    .poll(() => readOAuthDraft('101'))
    .toEqual({
      providerId: 'shopify',
      state: '101.attempt',
      draft: { name: 'South store', account: 'south.example.com' },
    })

  // The return without an authorization opens the form anew.
  await screen.unmount()
  const again = await renderWithRouter(form)
  await expect
    .element(again.screen.getByRole('textbox', { name: 'Name' }))
    .toHaveValue('South store')
  await expect
    .element(again.screen.getByRole('textbox', { name: 'Shop' }))
    .toHaveValue('south.example.com')
})

test('a new Connection shows a setting its Provider does not take under its field', async () => {
  worker.use(
    http.post(getSiteConnectionsCreateUrl(':workspaceId'), () =>
      siteRefusal(400, { fields: { 'authorization.zone': 'This value of Zone does not work.' } }),
    ),
  )
  const { screen } = await renderWithRouter(
    <NewAccountConnection
      workspaceId="101"
      provider={{ ...severalProperties, setup: 'accountSchema' }}
      onCancel={vi.fn<() => void>()}
      onSaved={vi.fn<() => void>()}
    />,
  )
  await screen.getByRole('textbox', { name: 'Shop' }).fill('south.example.com')
  await screen.getByRole('textbox', { name: 'Zone' }).fill('south')
  await screen.getByLabelText(/^Access key/).fill('example-access-key')
  await screen.getByRole('button', { name: 'Save changes' }).click()

  await expect
    .element(screen.getByRole('textbox', { name: 'Zone' }))
    .toHaveAccessibleDescription(/This value of Zone does not work/)
})
