import { readFileSync, writeFileSync } from 'node:fs'

interface Operation {
  operationId: string
}

interface FormContract {
  servers: { url: string }[]
  paths: Record<string, { get?: Operation; post?: Operation }>
}

const root = new URL('../../', import.meta.url)
const spec: FormContract = JSON.parse(
  readFileSync(new URL('openapi/forms.openapi.json', root), 'utf8'),
)
const server = spec.servers[0]
if (!server) {
  throw new Error('The Form contract must declare its server prefix')
}
const prefix = new URL(server.url).pathname
const constants = Object.entries(spec.paths).flatMap(([path, item]) =>
  Object.values(item).map(
    ({ operationId }) => `export const ${operationId}Path = '${prefix}${path}'`,
  ),
)
writeFileSync(
  new URL('packages/analytics/src/generated/forms/paths.gen.ts', root),
  [
    '// @ts-nocheck',
    '// Code generated from the Form TypeSpec contract. DO NOT EDIT.',
    ...constants,
    '',
  ].join('\n'),
)
