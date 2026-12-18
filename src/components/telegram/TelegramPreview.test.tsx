import { expect, test } from 'vitest'

import { renderWithProviders } from '../../test/renderWithProviders.tsx'
import { TelegramPreview } from './TelegramPreview.tsx'

const BASE = { text: '', imageUrl: '', buttons: [], linkPreview: true, unsubscribeButton: '' }

test('the allowed formatting is applied to the text as it is given', async () => {
  const screen = await renderWithProviders(
    <TelegramPreview
      content={{
        ...BASE,
        // The link's preview has its own test.
        linkPreview: false,
        text:
          '<b>Hi</b> <i>Alex</i> <u>u</u> <s>s</s> <a href="https://x.test">link</a>\n' +
          '<code>c</code><pre>p</pre><blockquote>q</blockquote><tg-spoiler>sp</tg-spoiler>' +
          '<em>e</em><br>after<script>alert(1)</script>',
      }}
    />,
  )

  const bubble = screen.getByRole('figure', { name: 'Preview for a sample contact' })
  await expect.element(bubble).toHaveTextContent('Hi Alex u s linkcpqspeafter')
})

test('previews the supplied image and complete buttons', async () => {
  const screen = await renderWithProviders(
    <TelegramPreview
      content={{
        ...BASE,
        text: 'Hello',
        imageUrl: 'https://cdn.example.com/a.png',
        buttons: [
          { label: 'Open', url: 'https://example.com/a' },
          { label: '', url: 'https://example.com/b' },
        ],
      }}
    />,
  )

  const bubble = screen.getByRole('figure', { name: 'Preview for a sample contact' })
  expect(screen.container.querySelector('img')?.getAttribute('src')).toBe(
    'https://cdn.example.com/a.png',
  )
  await expect.element(bubble.getByText('Hello', { exact: true })).toBeVisible()
  await expect.element(bubble.getByText('Open', { exact: true })).toBeVisible()
})

test.each([
  'Read https://first.example. Then <a href="https://later.example">this</a>',
  '<code>https://code.example</code> <pre>https://pre.example</pre> (https://first.example).',
  '<a href="mailto:info@example.com">https://label.example</a> <b>https://first.example</b>',
])('the preview follows the first usable link in reading order in %s', async (text) => {
  const screen = await renderWithProviders(<TelegramPreview content={{ ...BASE, text }} />)
  await expect.element(screen.getByText('first.example', { exact: true })).toBeVisible()
})

test("the first link's preview shows under a text message while it is on, and never under a caption", async () => {
  const text = 'Read <a href="https://blog.example.com/post">this</a>, then https://other.example'

  const on = await renderWithProviders(<TelegramPreview content={{ ...BASE, text }} />)
  await expect.element(on.getByText('blog.example.com')).toBeVisible()
  await on.unmount()

  const off = await renderWithProviders(
    <TelegramPreview content={{ ...BASE, text, linkPreview: false }} />,
  )
  await expect.element(off.getByText('blog.example.com')).not.toBeInTheDocument()
  await off.unmount()

  const caption = await renderWithProviders(
    <TelegramPreview content={{ ...BASE, text, imageUrl: 'https://cdn.example.com/a.png' }} />,
  )
  await expect.element(caption.getByText('blog.example.com')).not.toBeInTheDocument()
})
