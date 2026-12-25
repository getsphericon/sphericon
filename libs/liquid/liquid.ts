// The one Liquid splitter of the message editors: the Telegram editor's HTML conversion, the email
// editor's address check and the SMS counter find Liquid tags and outputs with it, so they agree on
// where one ends. A scan, not a pattern: a `>` or a `}` inside a quoted string of a tag
// (`{% if a > b %}`, `{{ x | default: "}}" }}`) does not end it, and an unterminated tag is plain
// text, found in one pass.

// The longest tag, as MaxTagBytes of libs/liquid: a longer one is text, and no render takes it. It
// keeps the scan of a text with many unterminated tags from reading the rest of it for each one.
const maxTagLength = 8192

// liquidEnd is where the Liquid tag or output that opens at `open` ends (the index after its closing
// `}}` or `%}`), or -1 when no tag opens there, it is never closed or it is longer than
// maxTagLength. A string literal of Liquid, in
// single or double quotes, has no escapes and may hold the closing delimiter.
export function liquidEnd(text: string, open: number): number {
  let close = '}}'
  if (text.startsWith('{%', open)) {
    close = '%}'
  } else if (!text.startsWith('{{', open)) {
    return -1
  }
  let quote: string | null = null
  const last = Math.min(text.length, open + maxTagLength - 1)
  for (let at = open + 2; at < last; at++) {
    const char = text.charAt(at)
    if (quote !== null) {
      if (char === quote) {
        quote = null
      }
    } else if (char === '"' || char === "'") {
      quote = char
    } else if (text.startsWith(close, at)) {
      return at + 2
    }
  }
  return -1
}

// splitLiquid cuts text at its Liquid tags and outputs, which stand at the odd places of what it
// returns (the even ones are the text between them, possibly empty). An open tag with no close ends
// the Liquid there: the rest is text.
export function splitLiquid(text: string): string[] {
  const parts: string[] = []
  let start = 0
  let at = 0
  while (at < text.length) {
    const end = text.charAt(at) === '{' ? liquidEnd(text, at) : -1
    if (end === -1) {
      at++
      continue
    }
    parts.push(text.slice(start, at), text.slice(at, end))
    start = end
    at = end
  }
  parts.push(text.slice(start))
  return parts
}

// A merge tag as it is written in a message's text, the Liquid output of the tag's name, with the
// text it shows where the variable has no value, if any. The fallback holds no double quote or
// backslash, which a Liquid string keeps only escaped.
export function mergeTag(name: string, fallback = ''): string {
  return fallback === '' ? `{{ ${name} }}` : `{{ ${name} | default: "${fallback}" }}`
}

const STRING_LITERAL = /"(?:[^"\\]|\\.)*"|'[^']*'/g

// An identifier of a Liquid expression, with what makes it no variable: a `.` before it (a
// property), a `|` before it (a filter's name) or a `:` after it (a keyword argument's).
const WORD = /(\.|\|\s*)?([\p{L}_][\p{L}\p{M}\p{N}_-]*\??)(:?)/gu

interface Mark {
  // The tag's name, or "" for an output.
  tag: string
  args: string
}

function markOf(source: string): Mark | null {
  const output = /^\{\{-?([\s\S]*?)-?\}\}$/.exec(source)
  if (output) {
    return { tag: '', args: output[1] ?? '' }
  }
  // An inline comment, `{% # ... %}`, has no name: it is text to the server's engine.
  const tag = /^\{%-?\s*(\w+)\b([\s\S]*?)-?%\}$/.exec(source)
  return tag ? { tag: tag[1] ?? '', args: tag[2] ?? '' } : null
}

// The part of a tag or output a render reads variables from: without the name an assign, a capture
// or a loop writes to.
function readExpression({ tag, args }: Mark): string {
  if (tag === 'else' || tag === 'break' || tag === 'continue' || tag === 'capture') {
    return ''
  }
  if (tag.startsWith('end')) {
    return ''
  }
  if (tag === 'assign') {
    return args.slice(args.indexOf('=') + 1)
  }
  return tag === 'for' || tag === 'tablerow' ? args.replace(/^\s*\S+\s+in\b/, '') : args
}

function writtenName({ tag, args }: Mark): string {
  const writes = tag === 'assign' || tag === 'capture' || tag === 'for' || tag === 'tablerow'
  return writes ? (args.match(WORD)?.[0] ?? '') : ''
}

// Whether a render of text would read the variable name: libs/liquid's Reads, the same rule, and
// both agree on testdata/reads.json.
export function readsVariable(text: string, name: string): boolean {
  let closing = ''
  // The tags and outputs stand at the odd places.
  for (const source of splitLiquid(text).filter((_, at) => at % 2 === 1)) {
    const mark = markOf(source)
    if (mark === null) {
      continue
    }
    if (closing !== '') {
      closing = mark.tag === closing ? '' : closing
    } else if (mark.tag === 'raw' || mark.tag === 'comment') {
      closing = `end${mark.tag}`
    } else {
      const code = readExpression(mark).replaceAll(STRING_LITERAL, '""')
      const read = [...code.matchAll(WORD)].some(
        ([, before, word, after]) => before === undefined && after === '' && word === name,
      )
      if (read) {
        return true
      }
      if (writtenName(mark) === name) {
        return false
      }
    }
  }
  return false
}
