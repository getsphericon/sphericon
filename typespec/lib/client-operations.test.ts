import assert from 'node:assert/strict'
import { readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { test } from 'node:test'

interface Operation {
  operationId?: string
}

function contractOperations(surface: string) {
  const { paths }: { paths: Record<string, Record<string, Operation>> } = JSON.parse(
    readFileSync(`openapi/${surface}.openapi.json`, 'utf8'),
  )
  return Object.values(paths)
    .flatMap((path) => Object.values(path))
    .filter((operation) => operation.operationId !== undefined)
}

// Hey API and Orval turn separators in operation IDs into different identifier casing.
function operationName(id: string) {
  return id.replaceAll('_', '').toLowerCase()
}

function exportedNames(paths: string[], declaration: RegExp) {
  return paths.flatMap((path) =>
    [...readFileSync(path, 'utf8').matchAll(declaration)].map((match) =>
      operationName(match[1] ?? ''),
    ),
  )
}

function expectOperations(actual: string[], operations: Operation[]) {
  assert.deepEqual(
    actual.toSorted(),
    operations.map((operation) => operationName(operation.operationId ?? '')).toSorted(),
  )
}

const sdkOperation = /^[ \t]*export const (\w+) =/gm

await Promise.all(
  ['site', 'staff', 'staffee'].map(async (surface) =>
    test(`the generated ${surface} client and handlers each cover every operation once`, () => {
      const operations = contractOperations(surface)

      const orvalRoot = `src/generated/${surface}-orval`
      const orvalFiles = readdirSync(orvalRoot, { recursive: true, encoding: 'utf8' })
        .filter((path) => path.endsWith('.ts'))
        .map((path) => join(orvalRoot, path))

      expectOperations(
        exportedNames(orvalFiles, /^[ \t]*export const (\w+) = async /gm),
        operations,
      )
      expectOperations(
        exportedNames(orvalFiles, /^[ \t]*export const get(\w+)MockHandler =/gm),
        operations,
      )
    }),
  ),
)

const sdkOutputs = [
  ['collect', 'packages/analytics/src/generated/collect'],
  ['external', 'packages/node/src/generated/external'],
] as const

await Promise.all(
  sdkOutputs.map(async ([surface, output]) =>
    test(`the generated ${surface} SDK covers every operation once`, () => {
      expectOperations(
        exportedNames([join(output, 'sdk.gen.ts')], sdkOperation),
        contractOperations(surface),
      )
    }),
  ),
)

await test('the tracker form types cover every form operation', () => {
  expectOperations(
    exportedNames(
      ['packages/analytics/src/generated/forms/types.gen.ts'],
      /^export type (\w+)Data =/gm,
    ),
    contractOperations('forms'),
  )
})

await test('the editor contract contains only reusable document types', () => {
  const dir = 'libs/email-editor/editor/src/generated'
  assert.deepEqual(readdirSync(dir).toSorted(), ['index.ts', 'types.gen.ts'])
  assert.deepEqual(
    exportedNames([join(dir, 'types.gen.ts')], /^export type (\w+) =/gm).toSorted(),
    ['clientoptions', 'emailblock', 'fontfamily', 'hexcolor', 'messagestyle'],
  )
})
