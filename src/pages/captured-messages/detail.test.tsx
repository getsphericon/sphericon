import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type { SiteCapturedMessageResource } from '../../generated/site-orval/models.ts'
import { getSiteCapturedMessagesGetMockHandler } from '../../generated/site-orval/site-captured-messages/site-captured-messages.msw.ts'
import { getSiteCapturedMessagesDeleteUrl } from '../../generated/site-orval/site-captured-messages/site-captured-messages.ts'
import { Route as capturedMessageRoute } from '../../routes/workspaces/$workspaceId/captured-messages/$messageId/index.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { testId } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { CapturedMessagePage } from './detail.tsx'

const MESSAGE_ROUTE = routeMount(capturedMessageRoute, {
  workspaceId: '101',
  messageId: testId(1),
})

const HTML =
  '<!DOCTYPE html><html><body><p>Hello <a href="https://t.test/e/c/abc">click</a></p>' +
  '<img src="https://t.test/e/o/abc.gif"></body></html>'

const MESSAGE: SiteCapturedMessageResource = {
  id: testId(1),
  integrationId: testId(5),
  outboundMessageId: testId(9),
  surface: 'transactional',
  sendingSource: null,
  recipient: 'alice@example.com',
  from: 'hi@acme.com',
  fromName: 'Acme',
  subject: 'Welcome aboard',
  fromUnverified: false,
  createdAt: '2026-03-04T10:15:00Z',
  html: HTML,
  text: 'Hello plain',
  headers: [{ name: 'List-Unsubscribe', value: '<https://t.test/e/u/xyz>' }],
  links: ['https://t.test/e/c/abc', 'https://t.test/e/confirm/def'],
}

const serve = () => worker.use(getSiteCapturedMessagesGetMockHandler(MESSAGE))

test('renders the message in a frame with no same-origin allowance and no script', async () => {
  serve()
  const { screen } = await renderWithRouter(<CapturedMessagePage />, MESSAGE_ROUTE)

  await expect.element(screen.getByRole('heading', { name: 'Welcome aboard' })).toBeInTheDocument()
  await expectAccessible()
  const frame = screen.getByTitle('Rendered message')
  await expect.element(frame).toHaveAttribute('sandbox', '')
})

// A sandboxed frame's requests never reach the test's service worker, so the frame is held to
// the policy its document carries: it may fetch nothing but inline styles and data: images.
const frameDocument = (frame: Element) =>
  new DOMParser().parseFromString(frame.getAttribute('srcdoc') ?? '', 'text/html')

test('keeps the images of the message from loading until they are shown', async () => {
  serve()
  const { screen } = await renderWithRouter(<CapturedMessagePage />, MESSAGE_ROUTE)

  const frame = screen.getByTitle('Rendered message')
  await expect.element(frame).toBeInTheDocument()
  const policy = frameDocument(frame.element())
    .querySelector('head meta[http-equiv="Content-Security-Policy"]')
    ?.getAttribute('content')
  expect(policy).toBe("default-src 'none'; img-src data:; style-src 'unsafe-inline'")
  // The doctype stays first, or the message renders in quirks mode.
  await expect.element(frame).toHaveAttribute('srcdoc', expect.stringMatching(/^<!DOCTYPE html>/))
  expect(frameDocument(frame.element()).querySelector('img')?.getAttribute('src')).toBe(
    'https://t.test/e/o/abc.gif',
  )

  await screen.getByRole('button', { name: 'Show images' }).click()

  const shown = frameDocument(frame.element())
  expect(shown.querySelector('meta[http-equiv="Content-Security-Policy"]')).toBeNull()
  expect(shown.body.innerHTML).toBe(
    new DOMParser().parseFromString(HTML, 'text/html').body.innerHTML,
  )
  await expect.element(screen.getByRole('button', { name: 'Show images' })).not.toBeInTheDocument()
})

test('shows a link-only receipt without an image notice', async () => {
  worker.use(
    getSiteCapturedMessagesGetMockHandler({
      ...MESSAGE,
      html: '<p>Receipt: <a href="https://t.test/">open</a></p>',
    }),
  )
  const { screen } = await renderWithRouter(<CapturedMessagePage />, MESSAGE_ROUTE)

  await expect.element(screen.getByTitle('Rendered message')).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Show images' })).not.toBeInTheDocument()
})

test('opens a link of the message in a new tab without an opener or a referrer', async () => {
  serve()
  const { screen } = await renderWithRouter(<CapturedMessagePage />, MESSAGE_ROUTE)

  await screen.getByRole('tab', { name: 'Links' }).click()

  const link = screen.getByRole('link', { name: 'https://t.test/e/c/abc' })
  await expect.element(link).toHaveAttribute('href', 'https://t.test/e/c/abc')
  await expect.element(link).toHaveAttribute('target', '_blank')
  await expect.element(link).toHaveAttribute('rel', expect.stringContaining('noreferrer'))
  await expect
    .element(screen.getByRole('link', { name: 'https://t.test/e/confirm/def' }))
    .toBeInTheDocument()
})

test('deletes the message from its menu once the confirmation is accepted', async () => {
  let deleted = false
  serve()
  worker.use(
    http.delete<{ workspaceId: string; capturedMessageId: string }>(
      getSiteCapturedMessagesDeleteUrl(':workspaceId', ':capturedMessageId'),
      () => {
        deleted = true
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )
  const { screen } = await renderWithRouter(<CapturedMessagePage />, MESSAGE_ROUTE)

  const actions = screen.getByRole('button', { name: 'Message actions' })
  await expect.element(actions).toHaveTextContent('Message actions')
  await actions.click()
  await screen.getByRole('menuitem', { name: 'Delete' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Delete captured message' })
  await expect.element(dialog.getByText('Welcome aboard', { exact: true })).toBeVisible()
  expect(deleted).toBe(false)
  await dialog.getByRole('button', { name: 'Delete' }).click()

  await expect.poll(() => deleted).toBe(true)
})

test('the confirmation names a message without a subject by its recipient', async () => {
  worker.use(getSiteCapturedMessagesGetMockHandler({ ...MESSAGE, subject: '' }))
  const { screen } = await renderWithRouter(<CapturedMessagePage />, MESSAGE_ROUTE)

  await screen.getByRole('button', { name: 'Message actions' }).click()
  await screen.getByRole('menuitem', { name: 'Delete' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Delete captured message' })
  await expect.element(dialog.getByText('alice@example.com', { exact: true })).toBeVisible()
})
