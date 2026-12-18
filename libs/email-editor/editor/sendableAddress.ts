import { liquidEnd, splitLiquid } from '@sphericon/liquid'

// The schemes the email's links may use (libs/email-editor/emailblocksrender, Schema); a picture's are
// PICTURE_SCHEMES.
export const PICTURE_SCHEMES = ['http', 'https']
export const LINK_SCHEMES = ['https', 'http', 'mailto', 'tel']

// Liquid in an address, and the tags it begins with (libs/email-editor/emailblocksrender, check.go).
const SCHEME = /^([a-zA-Z][a-zA-Z0-9+.-]*):/
// oxlint-disable-next-line no-control-regex -- the control characters an address may not hold
const UNSAFE_IN_URL = /[\x00-\x20\x7f"<>]/
// oxlint-disable-next-line no-control-regex -- the control characters Liquid in an address may not hold
const UNSAFE_IN_LIQUID = /[\x00-\x1f\x7f"<>]/

// The length of the Liquid outputs (`{{ … }}`) an address begins with.
function outputsLead(address: string): number {
  let at = 0
  while (address.startsWith('{{', at)) {
    const end = liquidEnd(address, at)
    if (end === -1) {
      break
    }
    at = end
  }
  return at
}

// Whether the server takes address as one of a link or a picture: an absolute URL of one of the
// schemes, a web one with its host, or one that begins with Liquid, which is known only at send
// (libs/email-editor/emailblocksrender, check.go's url).
export function sendable(address: string, schemes: readonly string[]): boolean {
  const parts = splitLiquid(address)
  const plain = parts.map((part, i) => (i % 2 === 1 ? 'x' : part)).join('')
  const inside = parts.filter((_, i) => i % 2 === 1).join('')
  if (address === '' || UNSAFE_IN_URL.test(plain) || UNSAFE_IN_LIQUID.test(inside)) {
    return false
  }
  const rest = address.slice(outputsLead(address))
  const scheme = (rest === address ? plain : rest).match(SCHEME)?.[1]?.toLowerCase()
  if (rest !== address) {
    return scheme === undefined || schemes.includes(scheme)
  }
  if (scheme === undefined || !schemes.includes(scheme)) {
    return false
  }
  return !(scheme === 'http' || scheme === 'https') || Boolean(URL.parse(plain)?.host)
}
