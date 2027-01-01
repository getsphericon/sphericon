// Every address of a page the tracker keeps or sends is written here: cut to its origin and path, and
// for a page of the site itself with the path the site gives it (ADR 0425).
import Cookies from 'js-cookie'

import { cookieDomains } from './visitorCookie.ts'

/** Returns the path of an address of the site, which the tracker keeps and sends in place of its own. */
export type MaskPath = (url: URL) => string

/** The page's origin and path. The rest of the query, the fragment and the credentials may carry a token
 * or an email address. */
export function bareAddress(address: string): string {
  try {
    const { protocol, host, pathname } = new URL(address)
    return host && `${protocol}//${host}${pathname}`
  } catch {
    return ''
  }
}

// The browser takes a cookie for the site's own domain and refuses one for a suffix that many sites
// share, so the widest domain it takes is what the site's subdomains have in common.
function siteDomain(host: string): string | undefined {
  const probe = 'sph_site'
  return cookieDomains(host).find((domain) => {
    const attributes = { path: '/', ...(domain && { domain }) }
    Cookies.set(probe, '1', { ...attributes, sameSite: 'Lax' })
    const taken = Cookies.get(probe) !== undefined
    Cookies.remove(probe, attributes)
    return taken
  })
}

export function isOtherSite(address: string, host = location.hostname): boolean {
  const { hostname } = new URL(address)
  if (hostname === host) {
    return false
  }
  const domain = siteDomain(host)
  return !domain || (hostname !== domain && !hostname.endsWith(`.${domain}`))
}

function parse(address: string, base?: string): URL | undefined {
  try {
    return new URL(address, base)
  } catch {
    return undefined
  }
}

// A site that cannot say what to write has its page written as `/`: the real path never stands in.
function maskedPath(url: URL, maskPath: MaskPath): string {
  try {
    const path: unknown = maskPath(new URL(url))
    // A query or a fragment given as a part of the path would carry what the path was masked for.
    if (typeof path === 'string' && /^\/[^?#]*$/.test(path)) {
      return path
    }
    throw new TypeError(
      'maskPath must return a path that starts with "/", with no query or fragment',
    )
  } catch (error) {
    window.reportError(error)
    return '/'
  }
}

/** The address with the path the site gives it, when it is one of the site's own, its subdomains
 * included. The rest of it, another site's address and every address without `maskPath` stay as they are. */
export function maskAddress(
  address: string,
  maskPath: MaskPath | undefined,
  host = location.hostname,
): string {
  if (!maskPath) {
    return address
  }
  const url = parse(address)
  if (!url?.host || isOtherSite(url.href, host)) {
    return address
  }
  url.pathname = maskedPath(url, maskPath)
  return url.href
}

// An address the site's code gives may be relative, and is given back as it came: relative or whole.
function maskGiven(given: string, whole: URL | undefined, maskPath: MaskPath): string {
  if (!given || !whole) {
    return given
  }
  const masked = maskAddress(whole.href, maskPath)
  if (masked === whole.href) {
    return given
  }
  if (parse(given)) {
    return masked
  }
  const { pathname, search, hash } = new URL(masked)
  return `${pathname}${search}${hash}`
}

/** What the site's code says of a `page.view`, with its three addresses masked. */
export function maskPageView<View extends { url: string; path: string; referrer: string }>(
  view: View,
  maskPath: MaskPath | undefined,
): View {
  if (!maskPath) {
    return view
  }
  const { url, path, referrer } = view
  const page = parse(url, location.href) ?? new URL(location.href)
  // A path is one from the root of the page's site, also when it begins with `//`, which elsewhere names
  // a host, or with no slash at all.
  const wholePath =
    !path || parse(path) ? path : `${page.origin}${path.startsWith('/') ? '' : '/'}${path}`
  return {
    ...view,
    url: maskGiven(url, page, maskPath),
    path: maskGiven(path, parse(wholePath), maskPath),
    referrer: maskGiven(referrer, parse(referrer, page.href), maskPath),
  }
}
