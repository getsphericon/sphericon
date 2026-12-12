import { Editor } from '@tiptap/core'
import { describe, expect, it } from 'vitest'

import { TELEGRAM_PARSE_OPTIONS, telegramExtensions } from './telegramExtensions.ts'
import { editorToTelegram, telegramToEditor } from './telegramHtml.ts'

// Through the editor and back, as a message is opened and saved.
function roundTrip(text: string): string {
  const editor = new Editor({
    extensions: telegramExtensions(),
    parseOptions: TELEGRAM_PARSE_OPTIONS,
    content: telegramToEditor(text),
  })
  const back = editorToTelegram(editor.getHTML())
  editor.destroy()
  return back
}

describe('the Telegram text in the editor', () => {
  it.each([
    ['a plain line', 'What should we practise next?'],
    ['lines and a blank line', 'Hi {{ first_name }},\n\nthe course starts today.\nSee you there'],
    ['an empty text', ''],
    ['marks', '<b>Bold</b>, <i>italic</i>, <u>under</u>, <s>gone</s>, <code>x = 1</code>'],
    ['nested marks', '<b>all <i>of it</i></b>'],
    ['a mark over two lines', '<b>first\nsecond</b> line'],
    ['a link with a merge tag', 'Leave <a href="{{ unsubscribe_url }}">here</a>'],
    ['a link', 'Read <a href="https://example.com/a?b=1&amp;c=2">the post</a>'],
    ['a spoiler', 'The answer is <tg-spoiler>42</tg-spoiler>'],
    ['a quote between lines', 'Before\n<blockquote>quoted\nand more</blockquote>\nAfter'],
    ['a pre block', 'Run it:\n<pre>npm install\nnpm start</pre>\nDone'],
    ['escaped text', 'Tom &amp; Jerry &lt;3'],
    ['spaces inside, at the start and at the end', '  indented  and  spaced '],
    ['a Liquid condition', '{% if score > 3 %}Well done{% endif %}'],
    ['a Liquid default with markup in it', 'Hi {{ first_name | default: "<friend>" }}'],
  ])('keeps %s as it was', (_, text) => {
    expect(roundTrip(text)).toBe(text)
  })

  it.each([
    [
      'writes the tags Telegram reads for the ones it also takes',
      '<strong>a</strong> <em>b</em> <del>c</del> <ins>d</ins>',
      '<b>a</b> <i>b</i> <s>c</s> <u>d</u>',
    ],
    [
      'reads a line break written as a tag as the newline the server reads it as',
      'one<br>two',
      'one\ntwo',
    ],
    ['escapes a bare ampersand once it is saved', 'Tom & Jerry', 'Tom &amp; Jerry'],
  ])('%s', (_name, text, saved) => {
    expect(roundTrip(text)).toBe(saved)
  })
})
