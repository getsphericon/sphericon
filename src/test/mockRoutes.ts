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
}

declare module 'vitest' {
  interface ProvidedContext {
    mockRoutes: MockRoute[]
  }
}

// Read the documents once in Node. Only matching information travels to each browser test.
// Check the console POST reads and the reference resource (Topics), where JSON writes,
// empty successes and refusals all occur. Binary uploads need their own decoding.
function routes(surface: MockRoute['surface'], prefix: string): MockRoute[] {
  const source = new URL(`../../openapi/${surface}.openapi.json`, import.meta.url)
  const { paths }: { paths: Record<string, Record<string, OpenApiOperationObject>> } = JSON.parse(
    readFileSync(source, 'utf8'),
  )
  const result: MockRoute[] = []
  for (const [path, methods] of Object.entries(paths)) {
    for (const [method, operation] of Object.entries(methods)) {
      const id = operation.operationId
      if (!id || (operation['x-effect'] !== 'read' && !id.startsWith('SiteTopics_'))) {
        continue
      }
      const body = operation.requestBody
      if (body && !('content' in body && body.content['application/json'])) {
        continue
      }
      const success = Object.keys(operation.responses ?? {}).find((status) =>
        status.startsWith('2'),
      )
      if (!success) {
        throw new Error(`Missing success response for ${id}`)
      }
      result.push({
        surface,
        method: method.toUpperCase(),
        pathname: prefix + path.replaceAll(/\{(\w+)\}/g, ':$1'),
        operation: pascal(id),
        body: Boolean(body),
        status: Number(success),
      })
    }
  }
  return result
}

export function setup(project: TestProject) {
  project.provide('mockRoutes', [...routes('site', '/ui'), ...routes('staff', '/ui-staff')])
}
