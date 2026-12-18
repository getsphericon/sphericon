import { liquidEnd } from '@sphericon/liquid'

// Liquid tags may contain spaces. A lone '{' ends the URL.
// The whitespace set matches links.go because the two regexp engines disagree on \s.
const LINK_END = new Set('\t\n\f\r {')

// The [start, end) positions of links, excluding punctuation that belongs to the sentence.
function linkSpans(text: string): [number, number][] {
  const out: [number, number][] = []
  const scheme = /https?:\/\//g
  for (let m = scheme.exec(text); m !== null; m = scheme.exec(text)) {
    const start = m.index
    const afterScheme = scheme.lastIndex
    let at = afterScheme
    for (;;) {
      const tag = text.charAt(at) === '{' ? liquidEnd(text, at) : -1
      if (tag !== -1) {
        at = tag
      } else if (at < text.length && !LINK_END.has(text.charAt(at))) {
        at++
      } else {
        break
      }
    }
    scheme.lastIndex = at
    const end = start + trim(text.slice(start, at))
    if (end > afterScheme) {
      out.push([start, end])
    }
  }
  return out
}

// The punctuation that ends a sentence rather than a link.
const TRAILING = '.,;:!?\'"'

const count = (s: string, c: string) => s.split(c).length - 1

// The length of candidate once trailing sentence marks, and a `)` with no `(` inside the link, are cut.
function trim(candidate: string): number {
  let end = candidate.length
  while (end > 0) {
    const c = candidate.charAt(end - 1)
    const head = candidate.slice(0, end)
    if (TRAILING.includes(c) || (c === ')' && count(head, '(') < count(head, ')'))) {
      end--
    } else {
      break
    }
  }
  return end
}

export function findLinks(text: string): string[] {
  return linkSpans(text).map(([start, end]) => text.slice(start, end))
}

export function rewriteLinks(text: string, replace: (link: string) => string): string {
  let out = ''
  let from = 0
  for (const [start, end] of linkSpans(text)) {
    out += text.slice(from, start) + replace(text.slice(start, end))
    from = end
  }
  return out + text.slice(from)
}
