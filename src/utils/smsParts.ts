import { liquidEnd } from '@sphericon/liquid'

import type { SiteSmsLengthLimit } from '../generated/site/types.gen.ts'

// The SMS counter (ADR 0078): what the editor shows as the marketer types. internal/kernel/smsrender
// counts the same way for the save, and both agree on internal/kernel/smsrender/testdata/parts.json.

type SmsEncoding = 'GSM-7' | 'UCS-2'

// A text as an SMS counts it: its encoding, its characters in that encoding (a GSM-7 extension
// character is two, a UCS-2 character beyond the BMP two UTF-16 code units) and its parts.
export interface SmsSize {
  encoding: SmsEncoding
  characters: number
  parts: number
}

// The GSM 03.38 default alphabet, and the extension characters sent as an escape and a second
// septet.
const GSM7_BASIC = new Set(
  '@£$¥èéùìòÇ\nØø\rÅåΔ_ΦΓΛΩΠΨΣΘΞÆæßÉ !"#¤%&\'()*+,-./0123456789:;<=>?' +
    '¡ABCDEFGHIJKLMNOPQRSTUVWXYZÄÖÑÜ§¿abcdefghijklmnopqrstuvwxyzäöñüà',
)
const GSM7_EXTENSION = new Set('\f^{}\\[~]|€')

// A GSM-7 escape and its character, or a UTF-16 surrogate pair, must fit in the same part.
function parts(text: string, units: number, encoding: SmsEncoding): number {
  const gsm = encoding === 'GSM-7'
  if (units <= (gsm ? 160 : 70)) {
    return Math.min(units, 1)
  }
  const capacity = gsm ? 153 : 67
  let count = 1
  let used = 0
  for (const char of text) {
    const width = gsm && GSM7_EXTENSION.has(char) ? 2 : char.length
    if (used + width > capacity) {
      count++
      used = 0
    }
    used += width
  }
  return count
}

// The longest text the SMS provider sends, in characters of each encoding as measureSms counts
// them: the Workspace's `smsMaxLength`.

// The most characters size's encoding allows under limit.
function smsLimitOf(size: SmsSize, limit: SiteSmsLengthLimit): number {
  return size.encoding === 'UCS-2' ? limit.ucs2 : limit.gsm7
}

// Whether a text of size is longer than the provider sends in its encoding: the editor's counter
// turns red, as the save refuses it.
export function tooLongForSms(size: SmsSize, limit: SiteSmsLengthLimit): boolean {
  return size.characters > smsLimitOf(size, limit)
}

// A link as a phone finds it: an absolute http(s) URL up to the next whitespace, a Liquid tag inside
// it, as the shared splitter finds it, part of it, a lone `{` its end. Whitespace is spelled out, as in
// internal/kernel/smsrender/links.go: the two regexp engines differ on what `\s` covers.
const SCHEME = /https?:\/\//g
const LINK_END = new Set('\t\n\f\r {')

// The [start, end) places of the links of text as written, before their trailing punctuation is cut.
function linkSpans(text: string): [number, number][] {
  const out: [number, number][] = []
  SCHEME.lastIndex = 0
  for (let m = SCHEME.exec(text); m !== null; m = SCHEME.exec(text)) {
    const start = m.index
    let at = start + m[0].length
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
    if (at > start + m[0].length) {
      out.push([start, at])
      SCHEME.lastIndex = at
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

// smsLinks are the links of text, in order: what the send turns into short tracked links (ADR 0083).
export function smsLinks(text: string): string[] {
  const out: string[] = []
  for (const [start, stop] of linkSpans(text)) {
    const link = text.slice(start, stop)
    const end = trim(link)
    if (end > link.indexOf('://') + 3) {
      out.push(link.slice(0, end))
    }
  }
  return out
}

// measureSms counts text as it goes out, each link a short link of linkLength characters (the
// Workspace's `shortLinkLength`); 0, a text whose links are not tracked, counts them as written.
// Merge tags count as their own characters. GSM-7 is 160 characters in one part or 153 per part;
// one character outside it makes the whole text UCS-2, 70 in one part or 67 per part.
export function measureSms(written: string, linkLength = 0): SmsSize {
  const short = 'x'.repeat(linkLength)
  let text = written
  if (linkLength > 0) {
    text = ''
    let from = 0
    for (const [start, stop] of linkSpans(written)) {
      const link = written.slice(start, stop)
      const end = trim(link)
      const cut = end > link.indexOf('://') + 3
      text += written.slice(from, start) + (cut ? short + link.slice(end) : link)
      from = stop
    }
    text += written.slice(from)
  }
  let septets = 0
  for (const char of text) {
    if (GSM7_BASIC.has(char)) {
      septets += 1
    } else if (GSM7_EXTENSION.has(char)) {
      septets += 2
    } else {
      return {
        encoding: 'UCS-2',
        characters: text.length,
        parts: parts(text, text.length, 'UCS-2'),
      }
    }
  }
  return { encoding: 'GSM-7', characters: septets, parts: parts(text, septets, 'GSM-7') }
}
