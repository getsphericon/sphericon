import { http, HttpResponse } from 'msw'
import { onTestFinished, expect, test } from 'vitest'
import { page as browser, userEvent } from 'vitest/browser'

import { SiteEmailTemplateResource as zSiteEmailTemplateResource } from '../../generated/site-orval/forms.ts'
import type {
  SiteUpdateTemplateInput,
  SiteCreateTemplateInput,
  SitePreviewEmailInput,
} from '../../generated/site-orval/models.ts'
import { getSiteBrandKitGetMockHandler } from '../../generated/site-orval/site-brand-kit/site-brand-kit.msw.ts'
import { getSiteEmailPreviewCreateUrl } from '../../generated/site-orval/site-email-preview/site-email-preview.ts'
import { getSiteImagesCreateUrl } from '../../generated/site-orval/site-images/site-images.ts'
import { getSiteTemplatesGetMockHandler } from '../../generated/site-orval/site-templates/site-templates.msw.ts'
import {
  getSiteTemplatesUpdateUrl,
  getSiteTemplatesCreateUrl,
} from '../../generated/site-orval/site-templates/site-templates.ts'
import { i18n } from '../../i18n.ts'
import { Route as templatesEditRoute } from '../../routes/workspaces/$workspaceId/templates/$templateId/edit.tsx'
import { Route as templatesCreateRoute } from '../../routes/workspaces/$workspaceId/templates/new.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { emailTemplate, hex, testId, TIMESTAMPS, UNSAVED_BRAND_KIT } from '../../test/payloads.ts'
import {
  holdPictureUploads,
  PASTED_PICTURE_NAME,
  pastePicture,
  UPLOADED_IMAGE,
  UPLOADED_PICTURE,
} from '../../test/pictureUpload.ts'
import { recording } from '../../test/recording.ts'
import type { Screen } from '../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { TemplateCreatePage, TemplateEditPage } from './resource.tsx'

const EDIT_ROUTE = routeMount(templatesEditRoute, {
  workspaceId: '101',
  templateId: testId(7),
})

const WITH_DOC = emailTemplate()

function captureUpdates(saved: object) {
  const bodies: unknown[] = []
  worker.use(
    http.put<{ workspaceId: string; templateId: string }, SiteUpdateTemplateInput>(
      getSiteTemplatesUpdateUrl(':workspaceId', ':templateId'),
      recording(bodies, saved),
    ),
  )
  return bodies
}

// The editor of the open Template, once it has drawn its document.
async function openEditor(template = WITH_DOC) {
  worker.use(getSiteTemplatesGetMockHandler(template))
  const bodies = captureUpdates(template)
  const { screen } = await renderWithRouter(<TemplateEditPage />, EDIT_ROUTE)
  await expect.element(screen.getByText('Hello there')).toBeVisible()
  return { screen, bodies }
}

// The caret on a new empty line after the message's text.
async function newLine(screen: Screen) {
  // End can scroll instead of moving the caret. Collapse the selected line at its end.
  await screen.getByText('Hello there').tripleClick()
  await userEvent.keyboard('{ArrowRight}{Enter}')
}

// The blocks of the documents the saves sent; a save sends the Template as read.
function savedBlocks(bodies: unknown[]) {
  return bodies.flatMap((body) => zSiteEmailTemplateResource.parse(body).doc ?? [])
}

// Content pasted into the message from another application.
function paste(screen: Screen, data: DataTransfer) {
  screen
    .getByText('Hello there')
    .element()
    .dispatchEvent(
      new ClipboardEvent('paste', { clipboardData: data, bubbles: true, cancelable: true }),
    )
}

// A message already written keeps the look it has: its style and document go back as they came.
// The Template is sent as read, its body beside them, which the server does not read (ADR 0206).
test('saving a message written in the editor sends the Template as read, its document unchanged', async () => {
  const { screen, bodies } = await openEditor()
  await expectAccessible()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => bodies).toEqual([WITH_DOC])
})

const EMAIL_BLOCKS = [
  'Heading 1',
  'Heading 3',
  'Bullet List',
  'Numbered List',
  'Quote',
  'Image',
  'Divider',
  'Button',
  'Emoji',
]
const LEFT_OUT = ['Heading 4', 'Table', 'Code Block', 'Check List', 'Video']

// The "/" menu offers the Email blocks and nothing else (ADR 0218), the button among them, and
// BlockNote's emoji; a button comes with its text, since a save refuses a button without one.
test('the "/" menu offers the Email blocks, and a button goes in with its text', async () => {
  const { screen, bodies } = await openEditor()
  await newLine(screen)
  await userEvent.keyboard('/')

  await expect.element(screen.getByRole('option', { name: /^Heading 1/ })).toBeVisible()
  const titles = screen
    .getByRole('option')
    .elements()
    .map((option) => option.textContent)
  const offered = (block: string) => titles.some((title) => title.startsWith(block))
  expect(EMAIL_BLOCKS.filter((block) => !offered(block))).toEqual([])
  expect(LEFT_OUT.filter((block) => offered(block))).toEqual([])
  await screen.getByRole('option', { name: /^Button/ }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => savedBlocks(bodies))
    .toContainEqual(
      expect.objectContaining({
        type: 'button',
        props: expect.objectContaining({ text: 'Learn more' }),
      }),
    )
})

// An emoji is text: BlockNote's picker, opened by ":", puts it into the message (ADR 0218).
test('an emoji picked after ":" is saved in the text', async () => {
  const { screen, bodies } = await openEditor()
  await newLine(screen)
  await userEvent.keyboard(':rocket')
  await screen.getByText('🚀', { exact: true }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => JSON.stringify(savedBlocks(bodies))).toContain('🚀')
})

// A block's text is aligned left, center, right or justified from the formatting toolbar (ADR 0218).
test('the formatting toolbar justifies a block', async () => {
  const { screen, bodies } = await openEditor()
  await screen.getByText('Hello there').click({ clickCount: 3 })
  await screen.getByRole('button', { name: 'Justify text' }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => savedBlocks(bodies))
    .toContainEqual(
      expect.objectContaining({
        props: expect.objectContaining({ textAlignment: 'justify' }),
      }),
    )
})

// BlockNote's own interface text is in the app's language (ADR 0218): its menus speak it.
test("the editor's menus are in the app's language", async () => {
  await i18n.changeLanguage('de')
  onTestFinished(async () => {
    await i18n.changeLanguage('en')
  })
  const { screen } = await openEditor()
  await newLine(screen)
  await userEvent.keyboard('/')

  await expect.element(screen.getByRole('option', { name: /^Zitat/ })).toBeVisible()
})

// "{{" offers the merge tags of email, and the one picked goes in as a variable, which the server
// sends as Liquid.
test.each(['first_name', 'telegram_start_url'])(
  '"{{" inserts the %s variable into the document',
  async (tag) => {
    const { screen, bodies } = await openEditor()
    await newLine(screen)
    await userEvent.keyboard('{{{{')
    await screen.getByRole('option', { name: tag, exact: true }).click()
    await screen.getByRole('button', { name: 'Save' }).click()

    await expect
      .poll(() => JSON.stringify(savedBlocks(bodies)))
      .toContain(JSON.stringify({ type: 'variable', props: { name: tag, fallback: '' } }))
  },
)

// A name under a source the message does not have is not offered: a Template binds no Event.
test('"{{" offers no property to a message that binds no Event', async () => {
  const { screen } = await openEditor()
  await newLine(screen)
  await userEvent.keyboard('{{{{')
  const first = screen.getByRole('option', { name: 'first_name', exact: true })
  await expect.element(first).toBeVisible()
  // The menu has answered what is typed once a variable it does not match is gone from it.
  await userEvent.keyboard('event.properties.amount')
  await expect.element(first).not.toBeInTheDocument()

  await expect
    .element(screen.getByRole('option', { name: 'event.properties.amount' }))
    .not.toBeInTheDocument()
})

// A variable's fallback is set in a popover on it (ADR 0391).
test('a click on a variable sets its fallback, which the save sends', async () => {
  const { screen, bodies } = await openEditor()
  await newLine(screen)
  await userEvent.keyboard('{{{{')
  await screen.getByRole('option', { name: 'first_name', exact: true }).click()
  await screen.getByRole('button', { name: '{{ first_name }}' }).click()
  await screen.getByRole('textbox', { name: 'Text when the contact has no value' }).fill('there')
  await userEvent.keyboard('{Escape}')
  await expect
    .element(screen.getByRole('button', { name: '{{ first_name | default: "there" }}' }))
    .toBeVisible()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => JSON.stringify(savedBlocks(bodies)))
    .toContain('"props":{"name":"first_name","fallback":"there"}')
})

const GREETING = emailTemplate({
  doc: [
    {
      type: 'paragraph',
      content: [{ type: 'variable', props: { name: 'first_name', fallback: 'friend' } }],
    },
    { type: 'paragraph', content: [{ type: 'text', text: 'Hello there', styles: {} }] },
  ],
})

// The keys that take a fallback of up to ten characters out of its field, from wherever the focus
// put the caret.
const ERASE = `${'{ArrowRight}'.repeat(10)}${'{Backspace}'.repeat(10)}`

// Shift with an arrow selects a variable and Enter opens it, so its fallback is changed and cleared with
// no mouse.
test.each([
  { typed: 'you', saved: '"fallback":"you"' },
  { typed: '', saved: '"fallback":""' },
])('the keyboard changes a stored fallback to $saved', async ({ typed, saved }) => {
  const { screen, bodies } = await openEditor(GREETING)
  const badge = screen.getByRole('button', { name: '{{ first_name | default: "friend" }}' })
  await expect.element(badge).toBeVisible()
  // The caret at the start of the next line, back over the line break, then the variable selected.
  await screen.getByText('Hello there').click({ position: { x: 1, y: 5 } })
  await userEvent.keyboard('{ArrowLeft}{Shift>}{ArrowLeft}{/Shift}{Enter}')
  const field = screen.getByRole('textbox', { name: 'Text when the contact has no value' })
  await expect.element(field).toHaveFocus()
  await expectAccessible()
  await userEvent.keyboard(`${ERASE}${typed}`)
  await userEvent.keyboard('{Escape}')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => JSON.stringify(savedBlocks(bodies))).toContain(saved)
})

// A picture put into the message goes to the Workspace's image library (ADR 0078), and the message
// holds its public address.
test('a pasted picture is uploaded to the image library and saved at its address', async () => {
  const uploads: unknown[] = []
  worker.use(
    http.post<{ workspaceId: string }, Blob>(getSiteImagesCreateUrl(':workspaceId'), () => {
      uploads.push('upload')
      return HttpResponse.json(UPLOADED_IMAGE)
    }),
  )
  const { screen, bodies } = await openEditor()
  await screen.getByText('Hello there').click()
  pastePicture(screen.getByText('Hello there').element())

  await expect.poll(() => uploads).toEqual(['upload'])
  await expect
    .element(screen.getByRole('img', { name: PASTED_PICTURE_NAME }))
    .toHaveAttribute('src', UPLOADED_PICTURE)
  await screen.getByRole('button', { name: 'Save' }).click()
  await expect
    .poll(() => savedBlocks(bodies))
    .toContainEqual(
      expect.objectContaining({
        type: 'image',
        props: expect.objectContaining({ url: UPLOADED_PICTURE }),
      }),
    )
})

// While a picture uploads, the message holds no address for it yet: a save would store an empty
// picture, so Save stays disabled until the upload answers.
test('Save is disabled while a picture uploads, and saves it at its address once it has one', async () => {
  const release = holdPictureUploads()
  const { screen, bodies } = await openEditor()
  await screen.getByText('Hello there').click()
  pastePicture(screen.getByText('Hello there').element())

  await expect.element(screen.getByRole('button', { name: 'Save' })).toBeDisabled()
  expect(bodies).toEqual([])
  release()
  await expect
    .element(screen.getByRole('img', { name: PASTED_PICTURE_NAME }))
    .toHaveAttribute('src', UPLOADED_PICTURE)
  await expect.element(screen.getByRole('button', { name: 'Save' })).toBeEnabled()
  await screen.getByRole('button', { name: 'Save' }).click()
  await expect
    .poll(() => savedBlocks(bodies))
    .toContainEqual(
      expect.objectContaining({
        type: 'image',
        props: expect.objectContaining({ url: UPLOADED_PICTURE }),
      }),
    )
})

// Paste goes around the editor's schema; what it brings in is fitted to the Email blocks before it
// is saved, since the server refuses what is outside them (ADR 0040).
test('a pasted level-4 heading is saved as a level-3 one, and a color outside the nine is dropped', async () => {
  const { screen, bodies } = await openEditor()
  const html = new DataTransfer()
  html.setData('text/html', '<h4>Deep heading</h4><p><span style="color: crimson">Red</span></p>')
  await newLine(screen)
  paste(screen, html)
  await expect.element(screen.getByText('Deep heading')).toBeVisible()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => savedBlocks(bodies))
    .toContainEqual(
      expect.objectContaining({ type: 'heading', props: expect.objectContaining({ level: 3 }) }),
    )
  const colors = JSON.stringify(savedBlocks(bodies)).match(
    /"(?:textColor|backgroundColor)":"[^"]*"/g,
  )
  expect(new Set(colors?.map((color) => color.split(':')[1]))).toEqual(new Set(['"default"']))
})

// Whatever else a paste brings in that the server refuses is brought into what it accepts, so the
// Member's save is not refused for it (ADR 0218): a link to an address the email cannot open is
// its text, a picture held in the page itself or at an address the email cannot show is left out,
// and a numbered list's start is held to the numbers a list starts at.
test.each([
  {
    what: 'a link to a relative address, an anchor or a script is its text',
    text: 'About',
    html: '<p><a href="/about">About</a> <a href="#top">Top</a> <a href="javascript:alert(1)">Run</a> <a href="https://shop.test/">Shop</a></p>',
    saved: (blocks: string) => {
      expect(blocks).toContain('About')
      expect(blocks).toContain('Run')
      expect(blocks).not.toContain('"/about"')
      expect(blocks).not.toContain('"#top"')
      expect(blocks).not.toContain('javascript:')
      expect(blocks).toContain('"href":"https://shop.test/"')
    },
  },
  {
    what: 'a picture held in the page or at an address the email cannot show is left out',
    text: 'Pictured',
    html: '<p>Pictured</p><img src="data:image/png;base64,iVBORw0KGgo="><img src="ftp://files.test/a.png"><img src="https://cdn.test/kept.png">',
    saved: (blocks: string) => {
      expect(blocks).not.toContain('data:image')
      expect(blocks).not.toContain('ftp:')
      expect(blocks).toContain('https://cdn.test/kept.png')
    },
  },
  {
    what: "a numbered list's start below one is one",
    text: 'Zeroth',
    html: '<ol start="0"><li>Zeroth</li></ol>',
    saved: (blocks: string) => {
      expect(blocks).toContain('Zeroth')
      expect(blocks).not.toMatch(/"start":(0|-)/)
    },
  },
])('a paste is saved as the server accepts it: $what', async ({ html, text, saved }) => {
  const { screen, bodies } = await openEditor()
  const data = new DataTransfer()
  data.setData('text/html', html)
  await newLine(screen)
  paste(screen, data)
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => JSON.stringify(savedBlocks(bodies))).toContain(text)
  saved(JSON.stringify(savedBlocks(bodies)))
})

test('a refused save shows the reason the server gave', async () => {
  const { screen } = await openEditor()
  worker.use(
    http.put<{ workspaceId: string; templateId: string }, SiteUpdateTemplateInput>(
      getSiteTemplatesUpdateUrl(':workspaceId', ':templateId'),
      () => siteRefusal(400, { fields: {}, form: 'The heading level is not one of 1, 2 or 3' }),
    ),
  )
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .element(screen.getByText('The heading level is not one of 1, 2 or 3'))
    .toBeInTheDocument()
})

// A new Template is authored in the Brand kit's style (ADR 0218): the style is copied into it, and
// a later change of the kit never reaches it.
test('a new Template starts in the Brand kit style and is saved with it', async () => {
  const kit = {
    ...UNSAVED_BRAND_KIT,
    saved: true,
    accentColor: hex('ff5500'),
    headingFont: 'Georgia, serif',
    updatedAt: TIMESTAMPS.updatedAt,
  }
  worker.use(getSiteBrandKitGetMockHandler(kit))
  const bodies: unknown[] = []
  worker.use(
    http.post<{ workspaceId: string }, SiteCreateTemplateInput>(
      getSiteTemplatesCreateUrl(':workspaceId'),
      recording(bodies, WITH_DOC, 201),
    ),
  )

  const { screen } = await renderWithRouter(
    <TemplateCreatePage />,
    routeMount(templatesCreateRoute, { workspaceId: '101' }),
  )
  await screen.getByLabelText('Name', { exact: false }).fill('Branded')
  await screen.getByRole('button', { name: 'Style' }).click()
  await expect.element(screen.getByLabelText('Accent color')).toHaveValue(hex('ff5500'))
  await expect.element(screen.getByLabelText('Heading font')).toHaveValue('Georgia, serif')
  await userEvent.keyboard('{Escape}')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toMatchObject([
      {
        name: 'Branded',
        style: {
          accentColor: hex('ff5500'),
          headingFont: 'Georgia, serif',
          buttonRadius: kit.buttonRadius,
        },
      },
    ])
})

test('edits survive expanding and collapsing the editor', async () => {
  const { screen } = await openEditor()
  await newLine(screen)
  await userEvent.keyboard('Started inline')
  await screen.getByRole('button', { name: 'Expand editor' }).click()

  const dialog = screen.getByRole('dialog', { name: 'Message' })
  await expect.element(dialog.getByText('Started inline')).toBeVisible()
  await dialog.getByText('Started inline').tripleClick()
  await userEvent.keyboard('{ArrowRight}{Enter}Continued in expanded view')
  await dialog.getByRole('button', { name: 'Collapse editor' }).click()

  await expect.element(screen.getByText('Continued in expanded view')).toBeVisible()
  await expect.element(screen.getByText('Started inline')).toBeVisible()
})

// The Preview is the message being edited as the server renders it (ADR 0218): its unsaved
// document, style and preview text go to the render a save runs, and the body comes back in the
// desktop and phone previews.
test('the Preview shows the server render of the unsaved message, footer included, at desktop and phone width', async () => {
  await browser.viewport(1280, 900)
  const RENDERED =
    '<!doctype html><html><body><p>Rendered by the server</p>' +
    '<p>Unsubscribe here. 100 Market Street</p></body></html>'
  const previews: unknown[] = []
  worker.use(
    http.post<{ workspaceId: string }, SitePreviewEmailInput>(
      getSiteEmailPreviewCreateUrl(':workspaceId'),
      recording(previews, { body: RENDERED }),
    ),
  )
  const { screen, bodies } = await openEditor()
  await screen.getByLabelText('Preview text').fill('Our spring sale starts today')
  await newLine(screen)
  await userEvent.keyboard('Not saved yet')
  await screen.getByRole('button', { name: 'Preview', exact: true }).click()

  const desktop = screen.getByTitle('Preview at desktop width')
  await expect.element(desktop).toBeVisible()
  await expect
    .element(desktop)
    .toHaveAttribute('srcdoc', expect.stringContaining('Rendered by the server'))
  await expect
    .element(desktop)
    .toHaveAttribute('srcdoc', expect.stringContaining('Unsubscribe here. 100 Market Street'))
  await expectAccessible()
  await screen.getByRole('tab', { name: 'Phone' }).click()
  const phone = screen.getByTitle('Preview at phone width')
  await expect.element(phone).toBeVisible()
  await expect
    .element(phone)
    .toHaveAttribute('srcdoc', expect.stringContaining('Rendered by the server'))
  await expect
    .element(phone)
    .toHaveAttribute('srcdoc', expect.stringContaining('Unsubscribe here. 100 Market Street'))

  expect(previews).toMatchObject([
    {
      previewText: 'Our spring sale starts today',
      style: WITH_DOC.style,
      doc: expect.arrayContaining([
        expect.objectContaining({
          content: [expect.objectContaining({ text: 'Not saved yet' })],
        }),
      ]),
    },
  ])
  expect(bodies).toEqual([])
})

// A document the server cannot render is refused as its save would be, and the Preview shows every
// reason the server gave, worded for a person, not the paths it names them under.
test('a refused Preview shows the reasons the server gave', async () => {
  worker.use(
    http.post<{ workspaceId: string }, SitePreviewEmailInput>(
      getSiteEmailPreviewCreateUrl(':workspaceId'),
      () =>
        siteRefusal(400, {
          fields: {
            'doc[0].props.level': 'The heading level is not one of 1, 2 or 3.',
            'style.accentColor': 'The accent color is not a hex color.',
          },
          form: 'The document is not valid',
        }),
    ),
  )
  const { screen } = await openEditor()
  await screen.getByRole('button', { name: 'Preview', exact: true }).click()

  const alert = screen.getByRole('alert')
  await expect.element(alert.getByText(/The heading level is not one of 1, 2 or 3/)).toBeVisible()
  await expect.element(alert.getByText(/The accent color is not a hex color/)).toBeVisible()
  await expect.element(alert.getByText(/doc\[0\]/)).not.toBeInTheDocument()
})
