import { identify, initTracking, track, trackPageView } from '@sphericon/analytics'
import { hc } from 'hono/client'
import type { DataRouter, Location } from 'react-router'

import type { SiteApp } from '../server/app.ts'

// The tracker posts to the `collect.` host (SPHERICON_COLLECT_HOST), not to the `api.` host: Caddy rewrites
// every path there to /api/*, so /collect would resolve to /api/collect. On-site forms load from the
// Form host, the app host.
export function startTracking(): void {
  initTracking({
    collectKey: import.meta.env.SPHERICON_DEMO_COLLECT_KEY,
    baseUrl: import.meta.env.SPHERICON_DEMO_COLLECT_URL,
    formUrl: import.meta.env.SPHERICON_DEMO_FORM_URL,
  })
}

// A page view on load and on every navigation, and the pricing view on the pricing page. The
// router reports every change of its state; a navigation is the one that brings a new location.
export function trackNavigations(router: DataRouter): void {
  let viewed: Location | null = null
  const view = (current: Location) => {
    if (current === viewed) {
      return
    }
    viewed = current
    trackPageView({
      path: location.pathname,
      url: location.href,
      title: document.title,
      referrer: document.referrer,
      locale: navigator.language,
    })
    if (current.pathname === '/pricing') {
      track('viewed_pricing', { plan: 'pro' })
    }
  }
  view(router.state.location)
  router.subscribe((state) => view(state.location))
}

// The Upgrade nudge form (fixtures/onsite_forms.yml) opens on this event.
export function comparedPlans(): void {
  track('compared_plans')
}

export function addedToCart(course: string, price: number): void {
  track('add_to_cart', { course, price })
}

// The subject id has the shape of the Brightpath fixtures (`user:<email>`). The site's
// server sends `purchase` with the same email and subject id, so both sides land on one
// Contact (ADR 0002).
function subjectIdFor(email: string): string {
  return `user:${email}`
}

export async function signUp(email: string): Promise<void> {
  await identify({ email, subjectId: subjectIdFor(email) })
  track('signup')
}

// "Enroll" identifies the person in the browser, then asks the site's server to record the
// purchase: the server sends the same email and subject id, so front and back events share a Contact.
// A visitor who enrols without signing up first has no identity yet; `identify` gives the browser's
// earlier page views and cart events one.
export async function enroll(email: string, courses: readonly string[]): Promise<void> {
  const subjectId = subjectIdFor(email)
  await identify({ email, subjectId })
  const server = hc<SiteApp>(location.origin)
  const response = await server.enroll.$post({ json: { email, subjectId, courses: [...courses] } })
  if (!response.ok) {
    throw new Error(`Enroll failed: ${response.status}`)
  }
}
