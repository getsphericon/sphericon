import { Mark } from '@tiptap/core'
import type { EditorOptions, Extensions } from '@tiptap/core'
import { Placeholder } from '@tiptap/extensions'
import { StarterKit } from '@tiptap/starter-kit'

// Telegram's spoiler (`<tg-spoiler>`): text hidden until the reader taps it. Tiptap has no such
// mark, so it is this one, toggled by its own control (TelegramTextEditor).
const Spoiler = Mark.create({
  name: 'spoiler',
  parseHTML: () => [{ tag: 'tg-spoiler' }],
  renderHTML: ({ HTMLAttributes }) => ['tg-spoiler', HTMLAttributes, 0],
})

// The editor's schema is what Telegram's HTML holds (ADR 0078), and nothing more: bold, italic,
// underline, strikethrough, inline code and a pre block, a link, a quote, a spoiler; lines and
// paragraphs, no headings, lists or rules, which Telegram has none of. A link is made by its
// control, not out of what is typed: Telegram links a bare URL itself, and a tag would only add
// characters the limit counts.
export function telegramExtensions(placeholder = ''): Extensions {
  return [
    StarterKit.configure({
      heading: false,
      bulletList: false,
      orderedList: false,
      listItem: false,
      listKeymap: false,
      horizontalRule: false,
      trailingNode: false,
      link: {
        openOnClick: false,
        autolink: false,
        HTMLAttributes: { target: null, rel: null },
      },
    }),
    Spoiler,
    Placeholder.configure({ placeholder }),
  ]
}

// How the editor reads a stored text: with its spaces as they are. ProseMirror collapses runs of
// spaces as a browser does by default, and a message opened and saved would lose the ones it has.
export const TELEGRAM_PARSE_OPTIONS: EditorOptions['parseOptions'] = { preserveWhitespace: 'full' }
