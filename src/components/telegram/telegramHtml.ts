// A Telegram message's text is stored as Telegram writes it (ADR 0078): its HTML subset (b, i, u, s,
// code, pre, a, tg-spoiler, blockquote), where a line ends at a newline character, not at a tag.
// The editor holds a document of paragraphs instead, and its HTML (`<p>`) is none Telegram reads:
// the server would drop the tags and run the lines together. These two functions turn one into the
// other: a line is a paragraph, a quote a blockquote of lines, a pre a code block.

// Telegram's escapes for text: only these three (it reads no named entity but &quot;).
const ESCAPES: Record<string, string> = { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }
const escapeAttribute = (text: string) => text.replace(/[&<>"]/g, (c) => ESCAPES[c] ?? c)

// splitLiquid cuts text at its Liquid tags and outputs ({% if a > b %}, {{ x | default: "<none>" }}),
// which stand at the odd places of what it returns. The server renders Liquid before it reads the
// HTML, so what is inside one is Liquid's, written as it is, never escaped. A scan, not a pattern:
// an open tag with no close ends the Liquid there, in one pass.
function splitLiquid(text: string): string[] {
  const parts: string[] = []
  let start = 0
  for (;;) {
    const opens = [text.indexOf('{{', start), text.indexOf('{%', start)].filter((at) => at !== -1)
    const open = opens.length === 0 ? -1 : Math.min(...opens)
    if (open === -1) {
      break
    }
    const end = text.indexOf(text[open + 1] === '{' ? '}}' : '%}', open + 2)
    if (end === -1) {
      break
    }
    parts.push(text.slice(start, open), text.slice(open, end + 2))
    start = end + 2
  }
  parts.push(text.slice(start))
  return parts
}

// escapeHtml escapes text for the editor's HTML, all of it.
const escapeHtml = (text: string) => text.replace(/[&<>]/g, (c) => ESCAPES[c] ?? c)

// escapeText escapes text for Telegram's HTML, but for its Liquid.
const escapeText = (text: string) =>
  splitLiquid(text)
    .map((part, i) => (i % 2 === 1 ? part : part.replace(/[&<>]/g, (c) => ESCAPES[c] ?? c)))
    .join('')

// shieldLiquid escapes the markup characters inside Liquid of a stored text, so the HTML parser
// reads them as text of the Liquid, which escapeText writes back as they were.
const shieldLiquid = (html: string) =>
  splitLiquid(html)
    .map((part, i) => (i % 2 === 1 ? part.replace(/[&<>]/g, (c) => ESCAPES[c] ?? c) : part))
    .join('')

// The editor's marks as the tags Telegram takes; a tag of neither list keeps only its text.
const INLINE_TAGS: Record<string, string> = {
  b: 'b',
  strong: 'b',
  i: 'i',
  em: 'i',
  u: 'u',
  ins: 'u',
  s: 's',
  strike: 's',
  del: 's',
  code: 'code',
  'tg-spoiler': 'tg-spoiler',
}

const BLOCK_TAGS = new Set(['blockquote', 'pre'])

function fragmentOf(html: string): DocumentFragment {
  const template = document.createElement('template')
  template.innerHTML = html
  return template.content
}

const isElement = (node: Node): node is Element => node.nodeType === Node.ELEMENT_NODE

// --- Telegram to the editor ---------------------------------------------------------------------

// A run of a line: inline HTML for the editor, or one of Telegram's blocks.
type Piece = { inline: string } | { block: Element }

// inlineHtml writes node for the editor's inline content: a newline inside a mark becomes a hard
// break, so a bold run over two lines stays one bold run.
function inlineHtml(node: Node): string {
  if (node.nodeType === Node.TEXT_NODE) {
    return escapeHtml(node.textContent ?? '').replaceAll('\n', '<br>')
  }
  if (!isElement(node)) {
    return ''
  }
  if (node.localName === 'br') {
    return '<br>'
  }
  const inner = [...node.childNodes].map((child) => inlineHtml(child)).join('')
  const tag = node.localName
  if (tag === 'a') {
    const href = node.getAttribute('href')
    return href === null ? inner : `<a href="${escapeAttribute(href)}">${inner}</a>`
  }
  const mark = INLINE_TAGS[tag]
  return mark === undefined ? inner : `<${mark}>${inner}</${mark}>`
}

// linesOf splits the nodes into lines at the newlines outside any mark: each line the pieces it
// holds, a block of Telegram's a piece of its own.
function linesOf(nodes: NodeListOf<ChildNode>, blocks: boolean): Piece[][] {
  const lines: Piece[][] = [[]]
  const current = () => lines[lines.length - 1] ?? []
  for (const node of nodes) {
    if (node.nodeType === Node.TEXT_NODE) {
      const [first = '', ...rest] = (node.textContent ?? '').split('\n')
      current().push({ inline: escapeHtml(first) })
      for (const part of rest) {
        lines.push([{ inline: escapeHtml(part) }])
      }
    } else if (isElement(node) && node.localName === 'br') {
      // The server reads a <br> as a newline: it ends the line here as one does.
      lines.push([])
    } else if (blocks && isElement(node) && BLOCK_TAGS.has(node.localName)) {
      current().push({ block: node })
    } else {
      current().push({ inline: inlineHtml(node) })
    }
  }
  return lines
}

const paragraph = (inline: string) => `<p>${inline}</p>`

function blockHtml(block: Element): string {
  if (block.localName === 'pre') {
    return `<pre><code>${escapeHtml(block.textContent)}</code></pre>`
  }
  const quoted = linesOf(block.childNodes, false).map((line) =>
    paragraph(line.map((piece) => ('inline' in piece ? piece.inline : '')).join('')),
  )
  return `<blockquote>${quoted.join('')}</blockquote>`
}

// telegramToEditor turns a stored text into the HTML the editor reads. The newlines around a block
// are the ones editorToTelegram writes between blocks, so the round trip keeps the text as it was.
export function telegramToEditor(text: string): string {
  const out: string[] = []
  for (const line of linesOf(fragmentOf(shieldLiquid(text)).childNodes, true)) {
    let inline = ''
    let hasBlock = false
    for (const piece of line) {
      if ('inline' in piece) {
        inline += piece.inline
        continue
      }
      if (inline !== '') {
        out.push(paragraph(inline))
        inline = ''
      }
      out.push(blockHtml(piece.block))
      hasBlock = true
    }
    if (inline !== '' || !hasBlock) {
      out.push(paragraph(inline))
    }
  }
  return out.join('')
}

// --- The editor to Telegram ---------------------------------------------------------------------

function inlineTelegram(node: Node): string {
  if (node.nodeType === Node.TEXT_NODE) {
    return escapeText(node.textContent ?? '')
  }
  if (!isElement(node)) {
    return ''
  }
  if (node.localName === 'br') {
    return '\n'
  }
  const inner = [...node.childNodes].map((child) => inlineTelegram(child)).join('')
  if (node.localName === 'a') {
    const href = node.getAttribute('href')
    return href === null ? inner : `<a href="${escapeAttribute(href)}">${inner}</a>`
  }
  const mark = INLINE_TAGS[node.localName]
  return mark === undefined ? inner : `<${mark}>${inner}</${mark}>`
}

const linesOfBlock = (block: Element) =>
  [...block.children]
    .map((line) => [...line.childNodes].map((child) => inlineTelegram(child)).join(''))
    .join('\n')

// editorToTelegram turns the editor's HTML (editor.getHTML()) into the text stored and sent: one
// line per paragraph, a blockquote and a pre on lines of their own.
export function editorToTelegram(html: string): string {
  return [...fragmentOf(html).children]
    .map((block) => {
      switch (block.localName) {
        case 'blockquote':
          return `<blockquote>${linesOfBlock(block)}</blockquote>`
        case 'pre':
          return `<pre>${escapeText(block.textContent)}</pre>`
        default:
          return [...block.childNodes].map((child) => inlineTelegram(child)).join('')
      }
    })
    .join('\n')
}
