import { readFileSync } from 'node:fs'

import { pascal } from 'orval'
import type { OpenApiOperationObject } from 'orval'
import type { TestProject } from 'vitest/node'

interface MockRoute {
  surface: 'site' | 'staff'
  method: string
  pathname: string
  operation: string
  requestTypes: string[]
  responses: { status: number; mediaTypes: string[]; headers: string[] }[]
  // What the operation asks of the person who calls it (`x-required-permissions`).
  permissions: string[]
}

declare module 'vitest' {
  interface ProvidedContext {
    mockRoutes: MockRoute[]
  }
}

// The same operation may supply an image on 200 and no body on 304.
// The browser hides Set-Cookie from JavaScript. The server tests cover cookies.
function declaredResponses(operation: OpenApiOperationObject) {
  const responses: MockRoute['responses'] = []
  for (const code of Object.keys(operation.responses ?? {})) {
    if (!code.startsWith('2') && !code.startsWith('3')) {
      continue
    }
    const response = operation.responses?.[code]
    if (!response || '$ref' in response) {
      throw new Error(`Unresolved response for ${operation.operationId} ${code}`)
    }
    const headers: string[] = []
    for (const name of Object.keys(response.headers ?? {})) {
      const header = response.headers?.[name]
      if (
        header &&
        name.toLowerCase() !== 'set-cookie' &&
        'required' in header &&
        header.required
      ) {
        headers.push(name)
      }
    }
    responses.push({
      status: Number(code),
      mediaTypes: Object.keys(response.content ?? {}),
      headers,
    })
  }
  return responses
}

// Read the documents once in Node. Only matching information travels to each browser test.
function routes(surface: MockRoute['surface'], prefix: string): MockRoute[] {
  const source = new URL(`../../openapi/${surface}.openapi.json`, import.meta.url)
  const {
    paths,
  }: {
    paths: Record<
      string,
      Record<string, OpenApiOperationObject & { 'x-required-permissions'?: string[] }>
    >
  } = JSON.parse(readFileSync(source, 'utf8'))
  const result: MockRoute[] = []
  for (const [path, methods] of Object.entries(paths)) {
    for (const [method, operation] of Object.entries(methods)) {
      const id = operation.operationId
      if (!id) {
        continue
      }
      const body = operation.requestBody
      if (body && '$ref' in body) {
        throw new Error(`Unresolved request body for ${id}`)
      }
      result.push({
        surface,
        method: method.toUpperCase(),
        pathname: prefix + path.replaceAll(/\{(\w+)\}/g, ':$1'),
        operation: pascal(id),
        requestTypes: Object.keys(body?.content ?? {}),
        responses: declaredResponses(operation),
        permissions: operation['x-required-permissions'] ?? [],
      })
    }
  }
  // A literal path wins over a template such as /contacts/{contactId}.
  return result.toSorted((a, b) => a.pathname.split(':').length - b.pathname.split(':').length)
}

export function setup(project: TestProject) {
  project.provide('mockRoutes', [...routes('site', '/ui'), ...routes('staff', '/ui-staff')])
}
