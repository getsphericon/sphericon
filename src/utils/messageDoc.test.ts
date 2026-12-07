import { expect, test } from 'vitest'

import { uploading } from './messageDoc.ts'

const paragraph = { type: 'paragraph', content: [{ type: 'text', text: 'Hello' }] }
const image = (src: string) => ({ type: 'image', attrs: { src, alt: '' } })

// A picture the editor shows while its file uploads has a local blob: address, wherever it sits.
test('a document is uploading while it holds a picture at a blob: address', () => {
  const nested = {
    type: 'doc',
    content: [
      {
        type: 'container',
        content: [paragraph, { type: 'section', content: [image('blob:https://app.test/1')] }],
      },
    ],
  }

  expect(uploading(nested)).toBe(true)
})

test('a document whose pictures all have their addresses is not uploading', () => {
  const done = {
    type: 'doc',
    content: [{ type: 'container', content: [paragraph, image('https://app.test/media/a.png')] }],
  }

  expect(uploading(done)).toBe(false)
  expect(uploading(null)).toBe(false)
})
