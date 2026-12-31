import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type { SiteCapturedMessageResource } from '../../generated/site-orval/models.ts'
import { getSiteCapturedMessagesGetMockHandler } from '../../generated/site-orval/site-captured-messages/site-captured-messages.msw.ts'
import { getSiteCapturedMessagesDeleteUrl } from '../../generated/site-orval/site-captured-messages/site-captured-messages.ts'
import { Route as capturedMessageRoute } from '../../routes/workspaces/$workspaceId/captured-messages/$messageId/index.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { testId } from '../../test/payloads.ts'
import { idle } from '../../test/queryClients.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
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

// The deletion, held until `gate` lets it answer, confirmed from the page's menu.
async function confirmDeletion(gate: ReturnType<typeof requestGate>) {
  let asked = false
  serve()
  worker.use(
    http.delete<{ workspaceId: string; capturedMessageId: string }>(
      getSiteCapturedMessagesDeleteUrl(':workspaceId', ':capturedMessageId'),
      async () => {
        asked = true
        await gate.hold()
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )
  const { screen, router } = await renderWithRouter(<CapturedMessagePage />, MESSAGE_ROUTE)
  await screen.getByRole('button', { name: 'Message actions' }).click()
  await screen.getByRole('menuitem', { name: 'Delete' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Delete captured message' })
  await expect.element(dialog.getByText('Welcome aboard', { exact: true })).toBeVisible()
  await idle()
  expect(asked).toBe(false)
  await dialog.getByRole('button', { name: 'Delete' }).click()
  await gate.received
  return { screen, router }
}

test('a deleted message leaves its page for the list', async () => {
  const gate = requestGate()
  const { router } = await confirmDeletion(gate)

  gate.release()

  await expect.poll(() => router.state.location.pathname).toBe('/workspaces/101/captured-messages')
})

test('a deletion that succeeds after the person left the page does not pull them back', async () => {
  const gate = requestGate()
  const { screen, router } = await confirmDeletion(gate)
  await router.navigate({ to: '/account' })

  gate.release()

  await expect.element(screen.getByText('Captured message deleted')).toBeVisible()
  await idle()
  expect(router.state.location.pathname).toBe('/account')
})

test('a deletion that succeeds once the person reads another message leaves them there', async () => {
  const gate = requestGate()
  const { screen, router } = await confirmDeletion(gate)
  const other = routeMount(capturedMessageRoute, { workspaceId: '101', messageId: testId(2) })
  worker.use(
    getSiteCapturedMessagesGetMockHandler({ ...MESSAGE, id: testId(2), subject: 'Your receipt' }),
  )
  await router.navigate({ to: other.initialPath })
  await expect.element(screen.getByRole('heading', { name: 'Your receipt' })).toBeVisible()

  gate.release()

  await expect.element(screen.getByText('Captured message deleted')).toBeVisible()
  await idle()
  expect(router.state.location.pathname).toBe(other.initialPath)
})
