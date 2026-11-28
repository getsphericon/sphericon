import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  handleSiteCapturedMessagesDelete,
  handleSiteCapturedMessagesGet,
} from '../../generated/site/msw.gen.ts'
import type { SiteCapturedMessageResource } from '../../generated/site/types.gen.ts'
import { Route as capturedMessageRoute } from '../../routes/workspaces/$workspaceId/captured-messages/$messageId/index.tsx'
import { testId } from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { CapturedMessagePage } from './detail.tsx'

const MESSAGE_ROUTE = routeMount(capturedMessageRoute, {
  workspaceId: 'TestWs01',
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

const serve = () => worker.use(handleSiteCapturedMessagesGet({ body: MESSAGE }))

test('renders the message in a frame with no same-origin allowance and no script', async () => {
  serve()
  const { screen } = await renderWithRouter(<CapturedMessagePage />, MESSAGE_ROUTE)

  await expect.element(screen.getByText('Welcome aboard').first()).toBeInTheDocument()
  const frame = screen.getByTitle('Rendered message')
  await expect.element(frame).toBeInTheDocument()
  expect(frame.element().getAttribute('sandbox')).toBe('')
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
  const srcdoc = frame.element().getAttribute('srcdoc') ?? ''
  const policy = frameDocument(frame.element())
    .querySelector('head meta[http-equiv="Content-Security-Policy"]')
    ?.getAttribute('content')
  expect(policy).toBe("default-src 'none'; img-src data:; style-src 'unsafe-inline'")
  // The doctype stays first, or the message renders in quirks mode.
  expect(srcdoc.startsWith('<!DOCTYPE html>')).toBe(true)
  expect(frameDocument(frame.element()).querySelector('img')?.getAttribute('src')).toBe(
    'https://t.test/e/o/abc.gif',
  )

  await screen.getByRole('button', { name: 'Show images' }).click()

  await expect.element(frame).toHaveAttribute('srcdoc', HTML)
  await expect.element(screen.getByRole('button', { name: 'Show images' })).not.toBeInTheDocument()
})

test('shows the HTML, text and headers of the message in tabs', async () => {
  serve()
  const { screen } = await renderWithRouter(<CapturedMessagePage />, MESSAGE_ROUTE)

  await screen.getByRole('tab', { name: 'HTML' }).click()
  await expect.element(screen.getByText(HTML)).toBeInTheDocument()

  await screen.getByRole('tab', { name: 'Text' }).click()
  await expect.element(screen.getByText('Hello plain')).toBeInTheDocument()

  await screen.getByRole('tab', { name: 'Headers' }).click()
  await expect.element(screen.getByText('List-Unsubscribe')).toBeInTheDocument()
  await expect.element(screen.getByText('<https://t.test/e/u/xyz>')).toBeInTheDocument()
})

test('opens a link of the message in a new tab without an opener', async () => {
  serve()
  const { screen } = await renderWithRouter(<CapturedMessagePage />, MESSAGE_ROUTE)

  await screen.getByRole('tab', { name: 'Links' }).click()

  const link = screen.getByRole('link', { name: 'https://t.test/e/c/abc' }).element()
  expect(link.getAttribute('href')).toBe('https://t.test/e/c/abc')
  expect(link.getAttribute('target')).toBe('_blank')
  expect(link.getAttribute('rel')).toContain('noopener')
  await expect
    .element(screen.getByRole('link', { name: 'https://t.test/e/confirm/def' }))
    .toBeInTheDocument()
})

test('deletes the message in one click', async () => {
  let deleted = false
  serve()
  worker.use(
    handleSiteCapturedMessagesDelete(() => {
      deleted = true
      return new HttpResponse(null, { status: 204 })
    }),
  )
  const { screen } = await renderWithRouter(<CapturedMessagePage />, MESSAGE_ROUTE)

  await screen.getByRole('button', { name: 'Delete' }).click()

  await expect.poll(() => deleted).toBe(true)
})

test('shows an error alert when the message fails to load', async () => {
  worker.use(handleSiteCapturedMessagesGet(() => problem(404)))
  const { screen } = await renderWithRouter(<CapturedMessagePage />, MESSAGE_ROUTE)

  await expect.element(screen.getByText('Failed to load the captured message')).toBeInTheDocument()
})
