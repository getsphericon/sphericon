import { http } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import { useAppForm } from '../../forms/useAppForm.ts'
import type { SitePreviewSmsInput } from '../../generated/site-orval/models.ts'
import { getSiteSmsPreviewCreateUrl } from '../../generated/site-orval/site-sms-preview/site-sms-preview.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { workspace as workspacePayload } from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { NOTHING_BOUND } from '../../utils/mergeTags.ts'
import type { SmsContent } from './SmsContentEditor.tsx'
import { SmsContentEditor } from './SmsContentEditor.tsx'

// The Workspace's short tracked links are 30 characters long.
beforeEach(() => {
  worker.use(
    getSiteWorkspacesListMockHandler([
      workspacePayload({
        id: '1',
        postalAddress: null,
        mcpUrl: 'https://mcp.sphericon.test/',
        shortLinkLength: 30,
      }),
    ]),
  )
})

// The editor in a form of its own, as a Broadcast's or an Automation step's holds it.
function Harness({ initial }: { initial: SmsContent }) {
  const form = useAppForm({ defaultValues: initial })
  return (
    <SmsContentEditor
      form={form}
      fields={{ text: 'text', linkTracking: 'linkTracking' }}
      bound={NOTHING_BOUND}
    />
  )
}

const render = async (text: string) =>
  renderWithRouter(
    <Harness initial={{ text, linkTracking: true }} />,
    routeMount(workspaceRoute, { workspaceId: '1' }),
  )

test('a tracked link counts as the short link it goes out as, and as written once tracking is off', async () => {
  const { screen } = await render(`Shop https://shop.example/${'p'.repeat(100)}`)

  await expect.element(screen.getByText('35 characters · GSM-7 · 1 segment')).toBeVisible()
  await expectAccessible()

  await screen.getByRole('checkbox', { name: /^Track links/ }).click()

  await expect.element(screen.getByText('126 characters · GSM-7 · 1 segment')).toBeVisible()
})

test('the Preview shows the text as the server renders the unsaved one, with its parts', async () => {
  const previews: unknown[] = []
  worker.use(
    http.post<{ workspaceId: string }, SitePreviewSmsInput>(
      getSiteSmsPreviewCreateUrl(':workspaceId'),
      recording(previews, { text: 'Hi ALEX in Berlin & co', parts: 2 }),
    ),
  )
  const { screen } = await render(
    'Hi {{ first_name | upcase }}{% if country %} in Berlin{% endif %}',
  )

  await screen.getByRole('button', { name: 'Preview' }).click()

  const preview = screen.getByRole('dialog', { name: 'Preview for a sample contact' })
  await expect.element(preview.getByText('Hi ALEX in Berlin & co')).toBeVisible()
  await expect.element(preview.getByText('2 segments')).toBeVisible()
  expect(previews).toEqual([
    {
      text: 'Hi {{ first_name | upcase }}{% if country %} in Berlin{% endif %}',
      linkTracking: true,
    },
  ])
})

test('a text the server cannot render is refused with its reason in the Preview', async () => {
  worker.use(
    http.post<{ workspaceId: string }, SitePreviewSmsInput>(
      getSiteSmsPreviewCreateUrl(':workspaceId'),
      () =>
        siteRefusal(400, {
          fields: { text: 'The tag "if" has no condition.' },
          form: 'The text is not valid',
        }),
    ),
  )
  const { screen } = await render('Hi {% if %}')

  await screen.getByRole('button', { name: 'Preview' }).click()

  await expect
    .element(screen.getByRole('alert').getByText(/The tag "if" has no condition/))
    .toBeVisible()
  await expectAccessible()
})
