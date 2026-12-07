import { expect, test } from 'vitest'

import {
  handleSiteBrandKitGet,
  handleSiteTemplatesCreate,
  handleSiteTemplatesGet,
  handleSiteTemplatesUpdate,
} from '../../generated/site/msw.gen.ts'
import { Route as templatesEditRoute } from '../../routes/workspaces/$workspaceId/templates/$templateId/edit.tsx'
import { Route as templatesCreateRoute } from '../../routes/workspaces/$workspaceId/templates/new.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { hex, TIMESTAMPS, UNSAVED_BRAND_KIT, testId } from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { TemplateCreatePage, TemplateEditPage } from './resource.tsx'

const EDIT_ROUTE = routeMount(templatesEditRoute, {
  workspaceId: '101',
  templateId: testId(7),
})

const DOC = {
  type: 'doc',
  content: [
    {
      type: 'container',
      content: [{ type: 'paragraph', content: [{ type: 'text', text: 'Hello there' }] }],
    },
  ],
}

const WITH_DOC = {
  id: testId(7),
  name: 'Welcome',
  subject: 'Hi',
  body: '<p>Hello there</p>',
  doc: DOC,
  editorVersion: '1.7.14',
  authors: [],
  revision: 1,
  ...TIMESTAMPS,
}

function captureUpdates(saved: object) {
  const bodies: unknown[] = []
  worker.use(handleSiteTemplatesUpdate(recording(bodies, saved)))
  return bodies
}

// A message already written keeps the look it has: its document goes back as it came, not
// rewritten in the Brand kit's palette as a new message's is. The Template is sent as read, its
// body beside the document, which the server does not read (ADR 0206).
test('saving a message written in the editor sends the Template as read, its document unchanged', async () => {
  worker.use(handleSiteTemplatesGet({ body: WITH_DOC }))
  const bodies = captureUpdates(WITH_DOC)

  const { screen } = await renderWithRouter(<TemplateEditPage />, EDIT_ROUTE)
  await expect.element(screen.getByRole('button', { name: 'Insert a merge tag' })).toBeEnabled()
  await expectAccessible()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => bodies).toEqual([WITH_DOC])
})

// The picker offers the Contact's fields and the Telegram start link alike.
test.each(['first_name', 'telegram_start_url'])(
  'the variable picker inserts the %s merge tag into the document',
  async (tag) => {
    worker.use(handleSiteTemplatesGet({ body: WITH_DOC }))
    const bodies = captureUpdates(WITH_DOC)

    const { screen } = await renderWithRouter(<TemplateEditPage />, EDIT_ROUTE)
    await expect.element(screen.getByRole('button', { name: 'Insert a merge tag' })).toBeEnabled()
    await screen.getByRole('button', { name: 'Insert a merge tag' }).click()
    await screen.getByRole('menuitem', { name: tag }).click()
    await screen.getByRole('button', { name: 'Save' }).click()

    await expect.poll(() => JSON.stringify(bodies)).toContain(`{{ ${tag} }}`)
  },
)

// A starter Template as the Brand kit makes it (brandkits.Starters): the kit's logo as an image
// above the copy, in a section of the kit's background.
const STARTER = {
  ...WITH_DOC,
  doc: {
    type: 'doc',
    content: [
      {
        type: 'container',
        content: [
          {
            type: 'section',
            attrs: { style: 'background-color:#ffffff' },
            content: [
              {
                type: 'image',
                attrs: {
                  src: 'https://cdn.example.com/logo.png',
                  alt: 'Logo',
                  alignment: 'left',
                  width: '120',
                  height: 'auto',
                },
              },
              {
                type: 'heading',
                attrs: { level: 1 },
                content: [{ type: 'text', text: 'Welcome' }],
              },
              { type: 'paragraph', content: [{ type: 'text', text: 'Glad to have you.' }] },
            ],
          },
        ],
      },
    ],
  },
}

test('a starter Template opens with its logo and its text, and keeps the logo through an edit', async () => {
  worker.use(handleSiteTemplatesGet({ body: STARTER }))
  const bodies = captureUpdates(STARTER)

  const { screen } = await renderWithRouter(<TemplateEditPage />, EDIT_ROUTE)
  await expect
    .element(screen.getByRole('img', { name: 'Logo' }))
    .toHaveAttribute('src', 'https://cdn.example.com/logo.png')
  // The Template's name, the page's title, is "Welcome" too: the heading is the message's.
  await expect
    .element(
      screen.getByLabelText('Message', { exact: false }).getByRole('heading', { name: 'Welcome' }),
    )
    .toBeInTheDocument()
  await expect.element(screen.getByText('Glad to have you.')).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Insert a merge tag' }).click()
  await screen.getByRole('menuitem', { name: 'first_name' }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => JSON.stringify(bodies)).toContain('{{ first_name }}')
  const doc = JSON.stringify(bodies)
  expect(doc).toContain('"src":"https://cdn.example.com/logo.png"')
  expect(doc).toContain('"alt":"Logo"')
  expect(doc).toContain('Glad to have you.')
})

// A message that ends in a picture keeps it when a tag goes in before the Member has clicked into
// the text: the tag goes at the end of the message, after the picture, not over it.
test('a merge tag inserted before any click keeps a picture that ends the message', async () => {
  const endsInPicture = {
    ...WITH_DOC,
    doc: {
      type: 'doc',
      content: [
        {
          type: 'container',
          content: [
            { type: 'paragraph', content: [{ type: 'text', text: 'See you soon.' }] },
            { type: 'image', attrs: { src: 'https://cdn.example.com/sign.png', alt: 'Signature' } },
          ],
        },
      ],
    },
  }
  worker.use(handleSiteTemplatesGet({ body: endsInPicture }))
  const bodies = captureUpdates(endsInPicture)

  const { screen } = await renderWithRouter(<TemplateEditPage />, EDIT_ROUTE)
  await expect.element(screen.getByRole('img', { name: 'Signature' })).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Insert a merge tag' }).click()
  await screen.getByRole('menuitem', { name: 'first_name' }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => JSON.stringify(bodies)).toContain('{{ first_name }}')
  const doc = JSON.stringify(bodies)
  expect(doc).toContain('"src":"https://cdn.example.com/sign.png"')
  expect(doc).toContain('See you soon.')
})

test('a refused save shows the reason the server gave', async () => {
  worker.use(
    handleSiteTemplatesGet({ body: WITH_DOC }),
    handleSiteTemplatesUpdate(() => problem(422, { detail: 'heading level 9 is not allowed' })),
  )

  const { screen } = await renderWithRouter(<TemplateEditPage />, EDIT_ROUTE)
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('heading level 9 is not allowed')).toBeInTheDocument()
})

test('a new message is authored in the Brand kit and its palette is written into the document', async () => {
  worker.use(
    handleSiteBrandKitGet({
      body: {
        ...UNSAVED_BRAND_KIT,
        saved: true,
        accentColor: hex('ff5500'),
        updatedAt: TIMESTAMPS.updatedAt,
      },
    }),
  )
  const bodies: unknown[] = []
  worker.use(handleSiteTemplatesCreate(recording(bodies, WITH_DOC, 201)))

  const { screen } = await renderWithRouter(
    <TemplateCreatePage />,
    routeMount(templatesCreateRoute, { workspaceId: '101' }),
  )
  await screen.getByLabelText('Name', { exact: false }).fill('Branded')
  await expect.element(screen.getByRole('button', { name: 'Insert a merge tag' })).toBeEnabled()
  await screen.getByRole('button', { name: 'Insert a merge tag' }).click()
  await screen.getByRole('menuitem', { name: 'first_name' }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => JSON.stringify(bodies)).toContain('globalContent')
  expect(JSON.stringify(bodies)).toContain(hex('ff5500'))
})
