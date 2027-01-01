import Cookies from 'js-cookie'

// The domains a cookie set on host may name, widest first, and last none, which keeps it to the host.
export function cookieDomains(host: string): (string | undefined)[] {
  const labels = host.split('.')
  if (host.includes(':') || /^[\d.]+$/.test(host)) {
    return [undefined]
  }
  const parents = labels.slice(1).map((_, index) => labels.slice(-2 - index).join('.'))
  return [...parents, undefined]
}

export function visitorCookieName(collectKey: string): string {
  return `sph_vid_${collectKey}`
}

function attributes(domain: string | undefined): Cookies.CookieAttributes {
  return { path: '/', ...(domain && { domain }) }
}

export function readVisitorCookie(collectKey: string): string | undefined {
  return Cookies.get(visitorCookieName(collectKey))
}

// The site's subdomains share the Visitor. The browser refuses a cookie for a suffix that many sites
// share (co.uk, github.io), so the widest domain it takes is the site's own.
export function writeVisitorCookie(collectKey: string, visitorId: string): void {
  const name = visitorCookieName(collectKey)
  for (const domain of cookieDomains(window.location.hostname)) {
    Cookies.set(name, visitorId, { ...attributes(domain), expires: 365, sameSite: 'Lax' })
    if (Cookies.get(name) === visitorId) {
      return
    }
  }
}

// Which domain took the cookie is not looked up: that needs a write, and this runs once consent is withdrawn.
export function removeVisitorCookie(collectKey: string): void {
  for (const domain of cookieDomains(window.location.hostname)) {
    Cookies.remove(visitorCookieName(collectKey), attributes(domain))
  }
}
