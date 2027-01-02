import { defaultParseSearch } from '@tanstack/react-router'
import type { AnyRoute } from '@tanstack/react-router'

// The address of a route with its `$param`s filled in: where a link to it leads, and where a test
// enters it.
export function routePath(route: AnyRoute, params: Record<string, string> = {}): string {
  const fullPath: string = route.fullPath
  const filled = fullPath.replaceAll(/\$(\w+)/g, (_, name: string) => {
    const value = params[name]
    if (value === undefined) {
      throw new Error(`missing route param ${name}`)
    }
    return encodeURIComponent(value)
  })
  // The router drops the trailing slash of an index route from its links; so does the entry.
  return filled.length > 1 ? filled.replace(/\/$/, '') : filled
}

// Where renderWithRouter mounts a page: the real route (so the test router mirrors its
// ancestry and ids, and `Route.useParams()` resolves) and its address.
export function routeMount(route: AnyRoute, params: Record<string, string> = {}) {
  return { route, initialPath: routePath(route, params) }
}

// The same mount entered with a search: the page reads it as the person's link would carry it.
export function withSearch<Mount extends { initialPath: string }>(
  mount: Mount,
  search: Record<string, string>,
): Mount {
  return { ...mount, initialPath: `${mount.initialPath}?${new URLSearchParams(search).toString()}` }
}

// Where a link leads: its path and its search as the router reads it back. The router quotes a
// value that would read as JSON (an id of digits) in the URL, and reads it back as the string it
// was, so a test compares what the page it leads to reads, not how the URL spells it.
export function linkTarget(link: Element) {
  const url = new URL(link.getAttribute('href') ?? '', window.location.origin)
  return { path: url.pathname, search: defaultParseSearch(url.search) }
}
