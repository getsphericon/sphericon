import { Button } from '@mantine/core'
import type { StandardSchemaV1 } from '@tanstack/react-form'
import { http } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import { refusedBy } from '../../forms/refusals.ts'
import { submitForm } from '../../forms/submitForm.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import { SitePreviewSmsInput as zSitePreviewSmsInput } from '../../generated/site-orval/forms.ts'
import type { SitePreviewSmsInput } from '../../generated/site-orval/models.ts'
import { getSiteSmsPreviewCreateUrl } from '../../generated/site-orval/site-sms-preview/site-sms-preview.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { workspace as workspacePayload } from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal, refusedWith } from '../../test/siteRefusal.ts'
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

// The Save button's label: a test's own word, not the app's catalog.
const SAVE = 'Save'

// What the server refuses unless a test says otherwise: no field.
const NO_REFUSAL: Record<string, string[]> = {}

// The editor in a form of its own, as a Broadcast's or an Automation step's holds it: Save submits
// it, checked by schema (the contract's own unless a test gives one), and the server refuses it at the fields refusal names
// (none unless a test names some).
function Harness({
  initial,
  schema = zSitePreviewSmsInput,
  refusal = NO_REFUSAL,
}: {
  initial: SmsContent
  schema?: StandardSchemaV1<SmsContent, unknown>
  refusal?: Record<string, string[]>
}) {
  const form = useAppForm({
    defaultValues: initial,
    validators: {
      onDynamic: schema,
      onSubmitAsync: async ({ formApi }) => refusedBy(formApi, refusedWith(refusal)),
    },
  })
  return (
    <form
      onSubmit={(event) => {
        event.preventDefault()
        void submitForm(form)
      }}
    >
      <SmsContentEditor
        form={form}
        fields={{ text: 'text', linkTracking: 'linkTracking' }}
        bound={NOTHING_BOUND}
      />
      <Button type="submit">{SAVE}</Button>
    </form>
  )
}

const render = async (text: string, form: Omit<Parameters<typeof Harness>[0], 'initial'> = {}) =>
  await renderWithRouter(
    <Harness initial={{ text, linkTracking: true }} {...form} />,
    routeMount(workspaceRoute, { workspaceId: '1' }),
  )

test('a tracked link counts as the short link it goes out as, and as written once tracking is off', async () => {
  const { screen } = await render(`Shop https://shop.example/${'p'.repeat(100)}`)

  await expect.element(screen.getByText('35 characters · GSM-7 · 1 segment')).toBeVisible()
  await expectAccessible()

  await screen.getByRole('switch', { name: /^Track links/ }).click()

  await expect.element(screen.getByText('126 characters · GSM-7 · 1 segment')).toBeVisible()
})

// The counter measures the text as it goes out, past what the provider sends too: it is a measure,
// and an error is the form's alone (ADR 0203).
test('the counter measures a text longer than the provider sends', async () => {
  const { screen } = await render('ж'.repeat(700))
  const message = screen.getByRole('textbox', { name: 'Message' })

  await expect.element(screen.getByText('700 characters · UCS-2 · 11 segments')).toBeVisible()

  await message.fill('ж'.repeat(701))

  await expect.element(screen.getByText('701 characters · UCS-2 · 11 segments')).toBeVisible()
})

test("the form's error at the text shows on it, from its schema and from a refusal", async () => {
  const schema = zSitePreviewSmsInput.refine(({ text }) => text !== '', {
    error: 'Write the text',
    path: ['text'],
  })
  const checked = await render('', { schema })

  await checked.screen.getByRole('button', { name: SAVE }).click()

  await expect.element(checked.screen.getByText('Write the text')).toBeVisible()
  await expect
    .element(checked.screen.getByRole('textbox', { name: 'Message' }))
    .toHaveAttribute('aria-invalid', 'true')
  await checked.screen.unmount()

  const refused = await render('Hi', { refusal: { text: ['The text is too long for this route'] } })

  await refused.screen.getByRole('button', { name: SAVE }).click()

  await expect
    .element(refused.screen.getByText('The text is too long for this route'))
    .toBeVisible()
  await expect
    .element(refused.screen.getByRole('textbox', { name: 'Message' }))
    .toHaveAttribute('aria-invalid', 'true')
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
