import { HttpResponse } from 'msw'

import type { SiteError } from '../generated/site-orval/models.ts'

// The Site sends form-ready fields and puts the status on the HTTP response.
export function siteRefusal(status: number, body: SiteError = { fields: {}, form: 'Boom' }) {
  return HttpResponse.json(body, { status })
}

export function siteFields(byField: Record<string, readonly string[]>) {
  return Object.fromEntries(
    Object.entries(byField).map(([name, details]) => [name, details.join('\n')]),
  )
}

// What the generated client throws for a refused request: the HTTP status and the parsed body.
export function requestError(status: number, info: object) {
  return Object.assign(new Error('Request failed'), { status, info })
}

export async function refusedWith(byField: Record<string, string[]>): Promise<never> {
  return await Promise.reject(requestError(400, { fields: siteFields(byField) }))
}
