import { rewriteLinks } from '@sphericon/message-links'

interface SmsLengthLimit {
  gsm7: number
  ucs2: number
}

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

export function tooLongForSms(size: SmsSize, limit: SmsLengthLimit): boolean {
  return size.characters > (size.encoding === 'UCS-2' ? limit.ucs2 : limit.gsm7)
}

// A positive link length stands for the number of GSM-7 units per short link.
export function measureSms(written: string, linkLength = 0): SmsSize {
  let text = written
  if (linkLength > 0) {
    const short = 'x'.repeat(linkLength)
    text = rewriteLinks(written, () => short)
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
