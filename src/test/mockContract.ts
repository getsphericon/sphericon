import { inject } from 'vitest'
import { z } from 'zod'

import * as site from '../generated/site-orval/forms.ts'
import * as staff from '../generated/staff-orval/forms.ts'

const surfaces = { site, staff }

function schema(schemas: Record<string, unknown>, name: string) {
  const value = schemas[name]
  if (!(value instanceof z.ZodType)) {
    throw new Error(`Missing generated schema ${name}`)
  }
  return value
}

const routes = inject('mockRoutes').map((route) => {
  const schemas: Record<string, unknown> = surfaces[route.surface]
  const input = route.body ? schema(schemas, route.operation + 'Body') : undefined
  return {
    ...route,
    pattern: new URLPattern({ pathname: route.pathname }),
    params: route.pathname.includes(':') ? schema(schemas, route.operation + 'Params') : undefined,
    query: schemas[route.operation + 'QueryParams'],
    // Console inputs are closed. Zod strips extra fields by default.
    input: input instanceof z.ZodObject ? input.strict() : input,
    output: schema(schemas, route.operation + 'Response'),
  }
})

const malformed = 'X-MSW-Malformed-Response'

// The marker survives the service worker's serialization. It exempts just this response.
export function malformedResponse<T extends Response>(response: T): T {
  response.headers.set(malformed, 'true')
  return response
}

async function json(message: Request | Response, type = 'application/json') {
  const actual = message.headers.get('content-type')?.split(';')[0]?.trim().toLowerCase()
  if (actual !== type) {
    throw new Error(`Expected ${type}, received ${actual ?? 'no Content-Type'}`)
  }
  return message.json()
}

// URLSearchParams gives strings even for typed fields. Decode scalar parameters before
// checking their bounds. A numeric search string must remain a string.
function checkQuery(query: unknown, url: string) {
  if (!(query instanceof z.ZodObject)) {
    return
  }
  const values: Record<string, unknown> = {}
  for (const [key, value] of new URL(url).searchParams) {
    const field: unknown = query.shape[key]
    const scalar =
      field instanceof z.ZodDefault || field instanceof z.ZodExactOptional ? field.unwrap() : field
    if (scalar instanceof z.ZodNumber && value !== '') {
      values[key] = Number(value)
    } else if (scalar instanceof z.ZodBoolean && (value === 'true' || value === 'false')) {
      values[key] = value === 'true'
    } else {
      values[key] = value
    }
  }
  query.parse(values)
}

export async function checkMockExchange(request: Request, response: Response) {
  const route = routes.find(
    (entry) => entry.method === request.method && entry.pattern.test(request.url),
  )
  if (!route) {
    return
  }
  try {
    route.params?.parse(route.pattern.exec(request.url)?.pathname.groups)
    checkQuery(route.query, request.url)
    if (route.input) {
      route.input.parse(await json(request))
    } else if (request.body !== null && (await request.text()) !== '') {
      throw new Error('Unexpected request body')
    }
    if (response.headers.has(malformed) || response.type === 'error') {
      return
    }
    if (response.status >= 400) {
      if (route.surface === 'site') {
        site.SiteError.parse(await json(response))
      } else {
        staff.ProblemDetails.parse(await json(response, 'application/problem+json'))
      }
      return
    }
    if (response.status !== route.status) {
      throw new Error(`Expected HTTP ${route.status}, received ${response.status}`)
    }
    route.output.parse(response.status === 204 ? undefined : await json(response))
  } catch (error) {
    throw new Error(`${route.operation} mock violates the contract. ${String(error)}`, {
      cause: error,
    })
  }
}
