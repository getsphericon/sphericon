import { EmailBlocksEditor } from '@sphericon/email-editor'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import type { EmailBlock } from '../generated/site/types.gen.ts'
import { DEFAULT_STYLE, paragraphBlocks } from '../test/payloads.ts'
import { renderWithProviders } from '../test/renderWithProviders.tsx'

test('the editor applies the caller’s link policy to nested blocks when emitting a document', async () => {
  const href = 'https://example.com/old'
  const initial = [
    {
      ...paragraphBlocks('Edit this')[0],
      children: [
        {
          type: 'paragraph',
          content: [
            { type: 'link', href, content: [{ type: 'text', text: 'Read more', styles: {} }] },
          ],
        },
      ],
    },
  ]
  let written: EmailBlock[] = []
  const screen = await renderWithProviders(
    <EmailBlocksEditor
      language="en"
      labels={{
        buttonTextLabel: 'Text',
        buttonUrlLabel: 'URL',
        buttonUrlDescription: 'Button link',
        buttonAlignmentLabel: 'Alignment',
        alignLeft: 'Left',
        alignCenter: 'Center',
        alignRight: 'Right',
        placeholder: 'Write',
        label: 'Message',
        buttonItem: 'Button',
        buttonItemHint: 'Insert a button',
        buttonDefaultText: 'Click',
        collapse: 'Collapse',
      }}
      expanded={false}
      onCollapse={() => undefined}
      initial={initial}
      onChange={(doc) => {
        written = doc
      }}
      normalizeLink={(value) => value.replace('/old', '/new')}
      messageStyle={DEFAULT_STYLE}
      variables={[]}
      upload={null}
    />,
  )
  await screen.getByText('Edit this').click()
  await userEvent.keyboard('{End}!')

  expect(written[0]).toMatchObject({
    children: [{ content: [{ type: 'link', href: 'https://example.com/new' }] }],
  })
  expect(initial[0]?.children[0]?.content[0]?.href).toBe(href)
})
