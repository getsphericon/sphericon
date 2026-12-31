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
  const input = route.requestTypes.includes('application/json')
    ? schema(schemas, route.operation + 'Body')
    : undefined
  return {
    ...route,
    pattern: new URLPattern({ pathname: route.pathname }),
    params: route.pathname.includes(':') ? schema(schemas, route.operation + 'Params') : undefined,
    query: schemas[route.operation + 'QueryParams'],
    // Frontend inputs are closed. Zod strips extra fields by default.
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

// Leave the contents of files to tests that understand their format.
async function checkBody(message: Request | Response, types: string[], jsonSchema?: z.ZodType) {
  if (types.length === 0) {
    if (message.body !== null && (await message.text())) {
      throw new Error('Unexpected body')
    }
    return
  }
  const actual = message.headers.get('content-type')?.split(';')[0]?.trim().toLowerCase()
  if (!actual || !types.includes(actual)) {
    throw new Error(`Expected ${types.join(' or ')}, received ${actual ?? 'no Content-Type'}`)
  }
  if (message.body === null) {
    throw new Error('Missing body')
  }
  if (actual === 'application/json' || actual === 'application/problem+json') {
    if (!jsonSchema) {
      throw new Error('Missing JSON schema')
    }
    jsonSchema.parse(await message.json())
  }
}

// The URL gives strings even for typed fields. Decode scalar parameters before
// checking their bounds. A numeric search string must remain a string.
function checkParameters(
  shape: unknown,
  params: URLSearchParams | Record<string, string | undefined>,
) {
  if (!(shape instanceof z.ZodObject)) {
    return
  }
  const values: Record<string, unknown> = {}
  const entries = params instanceof URLSearchParams ? params : Object.entries(params)
  for (const [key, value] of entries) {
    const field: unknown = shape.shape[key]
    const scalar =
      field instanceof z.ZodDefault || field instanceof z.ZodExactOptional ? field.unwrap() : field
    if (scalar instanceof z.ZodArray && params instanceof URLSearchParams) {
      values[key] = params.getAll(key)
    } else if (scalar instanceof z.ZodNumber && value && value.trim() !== '') {
      values[key] = Number(value)
    } else if (scalar instanceof z.ZodBoolean && (value === 'true' || value === 'false')) {
      values[key] = value === 'true'
    } else {
      values[key] = value
    }
  }
  shape.parse(values)
}

function routeOf(request: Request) {
  return routes.find((entry) => entry.method === request.method && entry.pattern.test(request.url))
}

// The permissions the contract requires of the person who makes the request.
export function permissionsOf(request: Request): string[] {
  return routeOf(request)?.permissions ?? []
}

export async function checkMockExchange(request: Request, response: Response) {
  const route = routeOf(request)
  if (!route) {
    return
  }
  try {
    if (route.params) {
      checkParameters(route.params, route.pattern.exec(request.url)?.pathname.groups ?? {})
    }
    checkParameters(route.query, new URL(request.url).searchParams)
    await checkBody(request, route.requestTypes, route.input)
    if (response.headers.has(malformed) || response.type === 'error') {
      return
    }
    if (response.status >= 400) {
      if (route.surface === 'site') {
        await checkBody(response, ['application/json'], site.SiteError)
      } else {
        await checkBody(response, ['application/problem+json'], staff.ProblemDetails)
      }
      return
    }
    const expected = route.responses.find(({ status }) => status === response.status)
    if (!expected) {
      const codes = route.responses.map(({ status }) => status).join(' or ')
      throw new Error(`Expected HTTP ${codes}, received ${response.status}`)
    }
    for (const header of expected.headers) {
      if (!response.headers.get(header)) {
        throw new Error(`Missing required response header ${header}`)
      }
    }
    await checkBody(response, expected.mediaTypes, route.output)
  } catch (error) {
    throw new Error(`${route.operation} mock violates the contract. ${String(error)}`, {
      cause: error,
    })
  }
}
