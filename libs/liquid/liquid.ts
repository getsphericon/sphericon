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

// A merge tag as it is written in a message's text, the Liquid output of the tag's name.
export function mergeTag(name: string): string {
  return `{{ ${name} }}`
}
