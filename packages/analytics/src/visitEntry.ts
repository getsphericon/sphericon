import Cookies from 'js-cookie'

import { cookieDomains } from './visitorCookie.ts'

/** What a visit keeps of the page it starts on. Nothing else of an address is held or sent. */
export interface PageEntry {
  /** Absent for a page counted from the moment consent is given again. */
  startedAt?: number | undefined
  /** The page's origin and path. */
  url: string
  /** The origin and path of the page before it, empty when it is not known. */
  referrer: string
  /** The `utm_*` parameters and the click IDs of the page's address, as they are written there. */
  campaign: string
  /** Whether the browser opened the page again, by a reload or a step through the history. */
  repeated: boolean
}

// The server reads the same parameters (visitstart.Read).
const CAMPAIGN_PARAM = /^(?:utm_[^=]+|gclid|gbraid|wbraid|msclkid|fbclid|ttclid)=./

// The rest of the query, the fragment and the credentials may carry a token or an email address.
function bareAddress(address: string): string {
  try {
    const { protocol, host, pathname } = new URL(address)
    return host && `${protocol}//${host}${pathname}`
  } catch {
    return ''
  }
}

function campaignOf(search: string): string {
  return search
    .slice(1)
    .split('&')
    .filter((param) => CAMPAIGN_PARAM.test(param))
    .join('&')
}

// A reload and a step through the history show again the address and the referrer of an entry made
// before it, maybe days ago.
function isRepeated(): boolean {
  const [navigation] = performance.getEntriesByType('navigation')
  return (
    navigation !== undefined &&
    'type' in navigation &&
    (navigation.type === 'reload' || navigation.type === 'back_forward')
  )
}

/** The page the browser opened. */
export function documentEntry(): PageEntry {
  return {
    startedAt: Date.now(),
    url: bareAddress(location.href),
    referrer: bareAddress(document.referrer),
    campaign: campaignOf(location.search),
    repeated: isRepeated(),
  }
}

/** The page a single-page app moved to from the page `from`. Its address is the site's own to write, so
 * it names no campaign. */
export function routeEntry(from: string): PageEntry {
  return {
    startedAt: Date.now(),
    url: bareAddress(location.href),
    referrer: from,
    campaign: '',
    repeated: false,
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
