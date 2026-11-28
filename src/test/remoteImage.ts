import { http, HttpResponse } from 'msw'

import { worker } from './worker.ts'

// A one-pixel GIF, so the image a test serves loads and the photo never falls back to initials.
const GIF = Uint8Array.from(
  atob('R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7'),
  (char) => char.charCodeAt(0),
)

// Serves an image at an address someone outside the Workspace wrote (a Contact's avatar) and
// records every request the page made for it, so a test can tell whether the page asked.
export function serveRemoteImage(url: string): string[] {
  const requests: string[] = []
  worker.use(
    http.get(url, ({ request }) => {
      requests.push(request.url)
      return new HttpResponse(GIF, { headers: { 'Content-Type': 'image/gif' } })
    }),
  )
  return requests
}
