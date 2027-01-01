/** What a visit keeps of the page it starts on. Its addresses are held here as the browser gave them, in
 * memory only: pageAddress.ts writes them before they are stored or sent. */
export interface PageEntry {
  /** Absent for a page counted from the moment consent is given again. */
  startedAt?: number | undefined
  /** The page's address. */
  url: string
  /** The address of the page before it, empty when it is not known. */
  referrer: string
  /** The `utm_*` parameters and the click IDs of the page's address, as they are written there. */
  campaign: string
  /** Whether the browser opened the page again, by a reload or a step through the history. */
  repeated: boolean
}

// The server reads the same parameters (visitstart.Read).
const CAMPAIGN_PARAM = /^(?:utm_[^=]+|gclid|gbraid|wbraid|msclkid|fbclid|ttclid)=./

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
    url: location.href,
    referrer: document.referrer,
    campaign: campaignOf(location.search),
    repeated: isRepeated(),
  }
}

/** The page a single-page app moved to from the page `from`. Its address is the site's own to write, so
 * it names no campaign. */
export function routeEntry(from: string): PageEntry {
  return {
    startedAt: Date.now(),
    url: location.href,
    referrer: from,
    campaign: '',
    repeated: false,
  }
}
