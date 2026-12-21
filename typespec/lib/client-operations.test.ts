import assert from 'node:assert/strict'
import { readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { test } from 'node:test'

import { orvalSiteTags } from '../../orval-tags.ts'

interface Operation {
  operationId?: string
  tags?: string[]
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

function isOrval(operation: Operation) {
  return operation.tags?.some((tag) => orvalSiteTags.includes(tag)) === true
}

await test('the generated Site clients and Orval handlers cover their respective operations once', () => {
  const operations = contractOperations('site')

  const orvalRoot = 'src/generated/site-orval'
  const orvalFiles = readdirSync(orvalRoot, { recursive: true, encoding: 'utf8' })
    .filter((path) => path.endsWith('.ts'))
    .map((path) => join(orvalRoot, path))

  const heyOperations = operations.filter((operation) => !isOrval(operation))
  expectOperations(exportedNames(['src/generated/site/sdk.gen.ts'], sdkOperation), heyOperations)
  expectOperations(
    exportedNames(['src/generated/site/msw.gen.ts'], /^export function handle(\w+)\(/gm),
    heyOperations,
  )
  expectOperations(
    exportedNames(orvalFiles, /^[ \t]*export const (\w+) = async /gm),
    operations.filter((operation) => isOrval(operation)),
  )
  expectOperations(
    exportedNames(orvalFiles, /^[ \t]*export const get(\w+)MockHandler =/gm),
    operations.filter((operation) => isOrval(operation)),
  )
})

const sdkOutputs = [
  ['staff', 'src/generated/staff'],
  ['staffee', 'src/generated/staffee'],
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
