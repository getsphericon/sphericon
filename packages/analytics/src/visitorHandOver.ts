// A Visitor goes on from one site of the Workspace to another on a different domain in the fragment of
// the link, which reaches neither a server nor a referrer (ADR 0431).
import { validate } from 'uuid'

import { isOtherSite } from './pageAddress.ts'
import { visitorCookieName } from './visitorCookie.ts'

const LIFETIME_MS = 2 * 60_000

// Named as the cookie is, so the key keeps apart the Visitors of two Workspaces on one site.
function prefixOf(collectKey: string): string {
  return `${visitorCookieName(collectKey)}=`
}

// The page's or the link's own fragment.
function ownFragment(hash: string, prefix: string): string {
  const params = hash.slice(1).split('&')
  return params.filter((param) => !param.startsWith(prefix)).join('&')
}

// A moment the clock has not reached, and one that is no number, is no click of this browser.
function readVisitor(value: string, arrivedAt: number): string | undefined {
  const [, visitorId, moment] = /^(.+)\.(\d+)$/.exec(value) ?? []
  const clickedAt = Number(moment)
  const inTime = clickedAt <= Date.now() && arrivedAt - clickedAt <= LIFETIME_MS
  return inTime && validate(visitorId) ? visitorId : undefined
}

// The browser looked for the whole fragment when it opened the page and found nothing by that name, so
// it is sent to the link's own one: it scrolls there, and a router that reads the fragment hears of it.
function writeFragment(fragment: string): void {
  const state: unknown = history.state
  const [page = ''] = location.href.split('#')
  const address = page + (fragment && `#${fragment}`)
  if (fragment) {
    location.replace(address)
  }
  // It puts the page's state back, and writes the address when the page's code refused the move above.
  history.replaceState(state, '', address)
}

/** The moment the page opened. The tracker may start long after it, as when a consent tool loads it. */
export function openedAt(): number {
  return Date.now() - performance.now()
}

/** Takes what another site handed over out of the page's address, and returns the Visitor if it is still
 * good: the person arrived within 2 minutes of the click. */
export function takeHandOver(collectKey: string, arrivedAt: number): string | undefined {
  const prefix = prefixOf(collectKey)
  const params = location.hash.slice(1).split('&')
  const found = params.find((param) => param.startsWith(prefix))
  if (found === undefined) {
    return undefined
  }
  writeFragment(ownFragment(location.hash, prefix))
  return readVisitor(found.slice(prefix.length), arrivedAt)
}

/** Takes one that comes to a page already open: a link into a named tab that shows its page changes the
 * fragment alone, and the page is not loaded again. */
export function observeHandOvers(collectKey: string, taken: (visitorId: string) => void): void {
  const take = () => {
    const visitorId = takeHandOver(collectKey, Date.now())
    if (visitorId) {
      taken(visitorId)
    }
  }
  if (typeof window.navigation !== 'undefined') {
    window.navigation.addEventListener('currententrychange', take)
    return
  }
  window.addEventListener('popstate', take)
  window.addEventListener('hashchange', take)
}

// As it is, or encoded as a part of another address, once or more.
const WRITTEN = `${visitorCookieName('[\\w-]+')}(?:=|%(?:25)*3D)[\\w.-]*`
const WITH_NEXT = new RegExp(`${WRITTEN}(?:&|%(?:25)*26)`, 'gi')
const LAST = new RegExp(`(?:#|&|%(?:25)*2[36])?${WRITTEN}`, 'gi')

/** The text without the Visitors handed over in the addresses it holds: the site's code may have read the
 * page's address before the tracker cleaned it. */
export function withoutHandOver(text: string): string {
  return text.replaceAll(WITH_NEXT, '').replaceAll(LAST, '')
}

export interface HandedVisitor {
  collectKey: string
  visitorId: string
  /** The hostnames of the Workspace's sites. */
  sites: readonly string[]
}

/** The address with the Visitor and this moment in its fragment, when it is an `https` one of a listed
 * site on another domain, and the address as it came otherwise. */
export function addHandOver(
  address: string,
  { collectKey, visitorId, sites }: HandedVisitor,
  host = location.hostname,
): string {
  if (!URL.canParse(address, document.baseURI)) {
    return address
  }
  const { protocol, hostname, href, hash } = new URL(address, document.baseURI)
  if (protocol !== 'https:' || !sites.includes(hostname) || !isOtherSite(href, host)) {
    return address
  }
  const prefix = prefixOf(collectKey)
  const [page] = href.split('#')
  const own = ownFragment(hash, prefix)
  // Before the link's own fragment: a text directive at its end would take in what follows it.
  return `${page}#${prefix}${visitorId}.${Date.now()}${own && `&${own}`}`
}

/**
 * Writes the address of a link as it is followed, so that a page left open hands over the moment of the
 * click, and puts the link's own back after it, so that a copied link carries nothing. It listens last, on
 * the window: the page's own handlers see the link as it is, and one that keeps the browser from following
 * it leaves the address to the site's code.
 */
export function observeFollowedLinks(write: (address: string) => string): void {
  const onFollow = (event: MouseEvent) => {
    const link = event
      .composedPath()
      .find((target) => target instanceof HTMLAnchorElement || target instanceof HTMLAreaElement)
    // The right button sends auxclick too, and follows no link.
    if (!link || event.defaultPrevented || event.button > 1) {
      return
    }
    const own = link.getAttribute('href')
    const address = write(link.href)
    if (own === null || address === link.href) {
      return
    }
    link.href = address
    // The browser reads the address once the event is over.
    window.setTimeout(() => {
      if (link.href === address) {
        link.setAttribute('href', own)
      }
    })
  }
  // A key press on a link and a click that opens a tab are a click. The middle button sends auxclick.
  window.addEventListener('click', onFollow)
  window.addEventListener('auxclick', onFollow)
}
