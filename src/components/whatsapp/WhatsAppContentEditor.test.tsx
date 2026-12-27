import { Button } from '@mantine/core'
import { http } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import { submitForm } from '../../forms/submitForm.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import { SitePreviewWhatsAppInput as zSitePreviewWhatsAppInput } from '../../generated/site-orval/forms.ts'
import type {
  SitePreviewWhatsAppInput,
  WhatsAppContent,
  WhatsAppTemplate,
} from '../../generated/site-orval/models.ts'
import { getSiteIntegrationsListWhatsAppTemplatesMockHandler } from '../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteWhatsAppPreviewCreateUrl } from '../../generated/site-orval/site-whatsapp-preview/site-whatsapp-preview.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { workspace as workspacePayload } from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { NOTHING_BOUND } from '../../utils/mergeTags.ts'
import { WhatsAppContentEditor } from './WhatsAppContentEditor.tsx'

const SPRING_SALE: WhatsAppTemplate = {
  name: 'spring_sale',
  language: 'en_US',
  header: { text: '', variables: [], mediaKind: 'image' },
  body: {
    text: 'Hi {{first_name}}, the sale is on.',
    variables: [{ placeholder: 'first_name', parameterName: 'first_name' }],
  },
  footer: 'Reply STOP to opt out',
  buttons: [
    {
      index: 0,
      kind: 'quick_reply',
      text: 'Not now',
      url: '',
      phoneNumber: '',
      variables: [],
      tracksSuffix: false,
      optOut: false,
      opensUnsubscribeLink: false,
      breaksUnsubscribeLink: false,
    },
    {
      index: 1,
      kind: 'url',
      text: 'Shop',
      url: 'https://shop.example.com/{{1}}',
      phoneNumber: '',
      variables: [{ placeholder: '1', parameterName: '' }],
      tracksSuffix: false,
      optOut: false,
      opensUnsubscribeLink: false,
      breaksUnsubscribeLink: false,
    },
  ],
}

const BLANK: WhatsAppContent = { templateName: '', templateLanguage: '', body: [], buttons: [] }

const SAVE = 'Save'

beforeEach(() => {
  worker.use(
    getSiteWorkspacesListMockHandler([
      workspacePayload({
        id: '1',
        postalAddress: null,
        mcpUrl: 'https://mcp.sphericon.test/',
      }),
    ]),
    getSiteIntegrationsListWhatsAppTemplatesMockHandler({ items: [SPRING_SALE] }),
  )
})

// The editor in a form of its own, as a surface's holds it: Save hands the content to `saved`.
function Harness({ initial, saved }: { initial: WhatsAppContent; saved: WhatsAppContent[] }) {
  const form = useAppForm({
    defaultValues: initial,
    onSubmit: ({ value }) => {
      saved.push(value)
    },
  })
  return (
    <form
      onSubmit={(event) => {
        event.preventDefault()
        void submitForm(form)
      }}
    >
      <WhatsAppContentEditor
        form={form}
        fields={{
          templateName: 'templateName',
          templateLanguage: 'templateLanguage',
          body: 'body',
          headerText: 'headerText',
          headerMedia: 'headerMedia',
          buttons: 'buttons',
        }}
        integrationId="7"
        bound={NOTHING_BOUND}
      />
      <Button type="submit">{SAVE}</Button>
    </form>
  )
}

const render = async (initial: WhatsAppContent, saved: WhatsAppContent[] = []) =>
  await renderWithRouter(
    <Harness initial={initial} saved={saved} />,
    routeMount(workspaceRoute, { workspaceId: '1' }),
  )

test('a picked template shows its text, takes a value per variable and is saved with them', async () => {
  const saved: WhatsAppContent[] = []
  const { screen } = await render(BLANK, saved)

  await screen.getByRole('combobox', { name: 'Template' }).click()
  await screen.getByRole('option', { name: 'spring_sale (en_US)' }).click()

  await expect.element(screen.getByText('Hi {{first_name}}, the sale is on.')).toBeVisible()
  await expect.element(screen.getByText('Reply STOP to opt out')).toBeVisible()
  await expectAccessible()

  const value = screen.getByRole('group', { name: 'Value of first_name' })
  await value.getByRole('button', { name: /insert/i }).click()
  await screen.getByRole('menuitem', { name: 'first_name', exact: true }).click()
  await screen
    .getByRole('textbox', { name: 'Address of the header’s image' })
    .fill('https://cdn.example.com/a.png')
  await screen.getByRole('textbox', { name: 'End of the link of the button “Shop”' }).fill('spring')
  await screen.getByRole('button', { name: SAVE }).click()

  await expect
    .poll(() => saved)
    .toEqual([
      {
        templateName: 'spring_sale',
        templateLanguage: 'en_US',
        body: [
          { placeholder: 'first_name', parameterName: 'first_name', value: '{{ first_name }}' },
        ],
        headerMedia: { kind: 'image', url: 'https://cdn.example.com/a.png' },
        buttons: [
          { index: 1, parameterName: '', url: 'https://shop.example.com/{{1}}', suffix: 'spring' },
        ],
      },
    ])
})

const FILLED: WhatsAppContent = {
  templateName: 'spring_sale',
  templateLanguage: 'en_US',
  body: [{ placeholder: 'first_name', parameterName: 'first_name', value: '{{ first_name }}' }],
  headerMedia: { kind: 'image', url: 'https://cdn.example.com/a.png' },
  buttons: [
    { index: 1, parameterName: '', url: 'https://shop.example.com/{{1}}', suffix: 'spring' },
  ],
}

test('the Preview writes the values rendered for a sample contact into the template', async () => {
  const previews: unknown[] = []
  worker.use(
    http.post<{ workspaceId: string }, SitePreviewWhatsAppInput>(
      getSiteWhatsAppPreviewCreateUrl(':workspaceId'),
      recording(previews, {
        body: ['Alex'],
        headerText: '',
        buttons: ['spring'],
        headerMediaUrl: 'https://cdn.example.com/a.png',
      }),
    ),
  )
  const { screen } = await render(FILLED)

  await screen.getByRole('button', { name: 'Preview' }).click()

  const preview = screen.getByRole('dialog', { name: 'Preview for a sample contact' })
  await expect.element(preview.getByText('Hi Alex, the sale is on.')).toBeVisible()
  await expect.element(preview.getByText('https://shop.example.com/spring')).toBeVisible()
  await expect.element(preview.getByText('Reply STOP to opt out')).toBeVisible()
  expect(previews).toEqual([zSitePreviewWhatsAppInput.parse({ content: FILLED })])
})

test('a saved template that Meta no longer offers is said to be gone', async () => {
  const { screen } = await render({ ...FILLED, templateName: 'winter_sale' })

  await expect
    .element(screen.getByText('The template winter_sale (en_US) is no longer available'))
    .toBeVisible()
})

const UNTRACKED =
  'Clicks on this button are not tracked: its link https://shop.example.com/{{1}} is not on your tracking domain. A full link here is added to it as it is written.'

test('a link mapped to a button on another host is said to go untracked', async () => {
  const { screen } = await render(FILLED)
  const suffix = screen.getByRole('textbox', { name: 'End of the link of the button “Shop”' })
  // The end of the template's own link is no link to track.
  await expect.element(screen.getByText(UNTRACKED)).not.toBeInTheDocument()

  await suffix.fill('https://shop.example.com/product/7')

  await expect.element(screen.getByText(UNTRACKED)).toBeVisible()
  await expect.element(suffix).toHaveAccessibleDescription(UNTRACKED)
  await expectAccessible()
})

const NO_OPT_OUT = 'No button of this template unsubscribes: a tap on its quick replies does not.'
const UNSUBSCRIBES = 'A tap unsubscribes'

test('a template whose quick replies do not unsubscribe is said to', async () => {
  const { screen } = await render(FILLED)

  await expect.element(screen.getByText(NO_OPT_OUT)).toBeVisible()
  await expectAccessible()
})

test('the button that unsubscribes is marked', async () => {
  worker.use(
    getSiteIntegrationsListWhatsAppTemplatesMockHandler({
      items: [
        {
          ...SPRING_SALE,
          buttons: SPRING_SALE.buttons.map((button) => ({
            ...button,
            optOut: button.kind === 'quick_reply',
          })),
        },
      ],
    }),
  )
  const { screen } = await render(FILLED)

  await expect.element(screen.getByText(UNSUBSCRIBES)).toBeVisible()
  await expect.element(screen.getByText(NO_OPT_OUT)).not.toBeInTheDocument()
})

test('the unsubscribe link in a button on another host is said to be added to its address', async () => {
  const { screen } = await render(FILLED)
  const suffix = screen.getByRole('textbox', { name: 'End of the link of the button “Shop”' })

  await suffix.fill('{{ unsubscribe_url }}')

  await expect
    .element(suffix)
    .toHaveAccessibleDescription(
      'This button opens the host of https://shop.example.com/{{1}} with the unsubscribe link added to its address. It does not open the unsubscribe page unless that host redirects there.',
    )
})

test('the unsubscribe link in a button that would break it is refused', async () => {
  worker.use(
    getSiteIntegrationsListWhatsAppTemplatesMockHandler({
      items: [
        {
          ...SPRING_SALE,
          buttons: SPRING_SALE.buttons.map((button) => ({
            ...button,
            breaksUnsubscribeLink: button.kind === 'url',
          })),
        },
      ],
    }),
  )
  const { screen } = await render(FILLED)
  const suffix = screen.getByRole('textbox', { name: 'End of the link of the button “Shop”' })

  await suffix.fill('{{ unsubscribe_url }}')

  await expect.element(suffix).toHaveAttribute('aria-invalid', 'true')
  await expectAccessible()
})
