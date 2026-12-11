import { useState } from 'react'
import { beforeEach, expect, test } from 'vitest'

import {
  handleSiteSmsPreviewRender,
  handleSiteWorkspacesList,
} from '../../generated/site/msw.gen.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { workspace as workspacePayload } from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import type { SmsContent } from './SmsContentEditor.tsx'
import { SmsContentEditor } from './SmsContentEditor.tsx'

// The Workspace's short tracked links are 30 characters long.
beforeEach(() => {
  worker.use(
    handleSiteWorkspacesList({
      body: [
        workspacePayload({
          id: '1',
          postalAddress: null,
          mcpUrl: 'https://mcp.sphericon.test/',
          shortLinkLength: 30,
        }),
      ],
    }),
  )
})

function Harness({ initial }: { initial: SmsContent }) {
  const [value, setValue] = useState(initial)
  return <SmsContentEditor value={value} onChange={setValue} />
}

const render = async (text: string) =>
  await renderWithRouter(
    <Harness initial={{ text, linkTracking: true }} />,
    routeMount(workspaceRoute, { workspaceId: '1' }),
  )

test('a tracked link counts as the short link it goes out as, and as written once tracking is off', async () => {
  const { screen } = await render(`Shop https://shop.example/${'p'.repeat(100)}`)

  await expect.element(screen.getByText('35 characters · GSM-7 · 1 segment')).toBeVisible()
  await expectAccessible()

  await screen.getByRole('switch', { name: /^Track links/ }).click()

  await expect.element(screen.getByText('126 characters · GSM-7 · 1 segment')).toBeVisible()
})

test('a text longer than the provider sends in its encoding is flagged, as the save refuses it', async () => {
  const { screen } = await render('ж'.repeat(700))

  await expect.element(screen.getByText('700 characters · UCS-2 · 11 segments')).toBeVisible()
  await expect.element(screen.getByText(/Too long/)).not.toBeInTheDocument()

  await screen.getByRole('textbox', { name: 'Message' }).fill('ж'.repeat(701))

  await expect
    .element(
      screen.getByText('Too long: a text may take 700 characters in UCS-2. Shorten it to save.'),
    )
    .toBeVisible()
})

test('the Preview shows the text as the server renders the unsaved one, with its parts', async () => {
  const previews: unknown[] = []
  worker.use(
    handleSiteSmsPreviewRender(recording(previews, { text: 'Hi ALEX in Berlin & co', parts: 2 })),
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
    handleSiteSmsPreviewRender(() =>
      problem(400, {
        detail: 'The text is not valid',
        errors: { text: ['The tag "if" has no condition.'] },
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
