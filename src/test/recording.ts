import { HttpResponse } from 'msw'
import type { HttpResponseResolver, JsonBodyType } from 'msw'

// recording is a handler's resolver that keeps the body of every request it is sent in `bodies`, in
// order, and answers each with `answer` as JSON (status 200 unless given), or with no content
// when there is no answer.
export function recording(
  bodies: unknown[],
  answer?: JsonBodyType,
  status = 200,
): HttpResponseResolver {
  return async ({ request }) => {
    bodies.push(await request.json())
    return answer === undefined
      ? new HttpResponse(null, { status: 204 })
      : HttpResponse.json(answer, { status })
  }
}

// requestTarget is the method, path and query of a request: what a handler records so that a test
// compares the requests a screen made with the ones it expects.
export function requestTarget(request: Request): string {
  const url = new URL(request.url)
  return `${request.method} ${url.pathname}${url.search}`
}
