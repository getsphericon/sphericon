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

// The generated identifiers drop separators and normalize the operation ID's casing.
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

const sdkOperation = /^[ \t]*(?:export )?const (\w+) = async /gm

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
  ['forms', 'packages/analytics/src/generated/forms'],
  ['collect', 'packages/analytics/src/generated/collect'],
  ['external', 'packages/node/src/generated/external'],
] as const

await Promise.all(
  sdkOutputs.map(async ([surface, output]) =>
    test(`the generated ${surface} SDK covers every operation once`, () => {
      expectOperations(
        exportedNames([join(output, 'client.ts')], sdkOperation),
        contractOperations(surface),
      )
    }),
  ),
)

await test('the editor contract contains only reusable document types', () => {
  const dir = 'libs/email-editor/editor/src/generated'
  assert.deepEqual(readdirSync(dir).toSorted(), ['models.ts'])
  assert.deepEqual(
    exportedNames([join(dir, 'models.ts')], /^export (?:type|interface) (\w+) /gm).toSorted(),
    ['emailblock', 'fontfamily', 'hexcolor', 'messagestyle'],
  )
})

await test('Site exposes only the Topic inputs for creation and replacement', () => {
  const { components }: { components: { schemas: Record<string, { required?: string[] }> } } =
    JSON.parse(readFileSync('openapi/site.openapi.json', 'utf8'))
  const inputs = Object.keys(components.schemas).filter((name) =>
    /(?:Create|Update)TopicInput$/.test(name),
  )
  assert.deepEqual(inputs.toSorted(), ['SiteCreateTopicInput', 'SiteUpdateTopicInput'])
  assert.deepEqual(components.schemas.SiteUpdateTopicInput?.required, ['name'])

  const models = exportedNames(
    ['src/generated/site-orval/models.ts'],
    /^export (?:type|interface) (\w*(?:Create|Update)TopicInput) /gm,
  )
  assert.deepEqual(models.toSorted(), ['sitecreatetopicinput', 'siteupdatetopicinput'])
})
