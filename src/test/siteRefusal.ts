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

export async function refusedWith(byField: Record<string, string[]>): Promise<never> {
  return await Promise.reject({ status: 400, fields: siteFields(byField) })
}
