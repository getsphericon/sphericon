import { readFileSync } from 'node:fs'

import { pascal } from 'orval'
import type { OpenApiOperationObject } from 'orval'
import type { TestProject } from 'vitest/node'

interface MockRoute {
  surface: 'site' | 'staff'
  method: string
  pathname: string
  operation: string
  body: boolean
  status: number
  jsonResponse: boolean
}

declare module 'vitest' {
  interface ProvidedContext {
    mockRoutes: MockRoute[]
  }
}

// Read the documents once in Node. Only matching information travels to each browser test.
// Both consoles use JSON or no body. Leave streams, images, CSV and redirects to
// their own tests. The URL rules allow only one success status per operation.
function routes(surface: MockRoute['surface'], prefix: string): MockRoute[] {
  const source = new URL(`../../openapi/${surface}.openapi.json`, import.meta.url)
  const { paths }: { paths: Record<string, Record<string, OpenApiOperationObject>> } = JSON.parse(
    readFileSync(source, 'utf8'),
  )
  const result: MockRoute[] = []
  for (const [path, methods] of Object.entries(paths)) {
    for (const [method, operation] of Object.entries(methods)) {
      const id = operation.operationId
      if (!id) {
        continue
      }
      const body = operation.requestBody
      if (body && !('content' in body && body.content['application/json'])) {
        continue
      }
      const success = Object.keys(operation.responses ?? {}).find((status) =>
        status.startsWith('2'),
      )
      const response = success && operation.responses?.[success]
      if (!response || ('content' in response && !response.content['application/json'])) {
        continue
      }
      result.push({
        surface,
        method: method.toUpperCase(),
        pathname: prefix + path.replaceAll(/\{(\w+)\}/g, ':$1'),
        operation: pascal(id),
        body: Boolean(body),
        status: Number(success),
        jsonResponse: 'content' in response,
      })
    }
  }
  // A literal path wins over a template such as /contacts/{contactId}.
  return result.toSorted((a, b) => a.pathname.split(':').length - b.pathname.split(':').length)
}

export function setup(project: TestProject) {
  project.provide('mockRoutes', [...routes('site', '/ui'), ...routes('staff', '/ui-staff')])
}
