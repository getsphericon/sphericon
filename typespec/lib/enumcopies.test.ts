// The enum copy check (rule 6) against the fixtures in testdata/enumcopies: an enum whose own
// members repeat every member of another enum is flagged, a spread and the cases around it pass.
// Run by `mise run test:typespec`.
import assert from 'node:assert/strict'
import { join } from 'node:path'
import { test } from 'node:test'

import { compile, NodeHost } from '@typespec/compiler'

import { findContractEnumCopies, findEnumCopies } from './enumcopies.ts'

const testdata = join(import.meta.dirname, 'testdata', 'enumcopies')

async function findings(name: string): Promise<string[]> {
  const program = await compile(NodeHost, join(testdata, name), { noEmit: true })
  assert.deepEqual(program.diagnostics, [], 'the fixture compiles')
  return findEnumCopies(program, testdata)
}

await test('an enum that repeats every member of another is flagged, whatever the order', async () => {
  assert.deepEqual(await findings('bad.tsp'), [
    'bad.tsp:13: rule 6: enum CopyWithExtra repeats every member of Reason; fix: spread it (...Reason)',
    'bad.tsp:22: rule 6: enum Twin repeats every member of Reason; fix: spread it (...Reason)',
  ])
})

await test('a spread, a partial overlap, other explicit values and a short enum pass', async () => {
  assert.deepEqual(await findings('clean.tsp'), [])
})

await test("the repository's own contracts repeat no enum", async () => {
  assert.deepEqual(
    await findContractEnumCopies(join(import.meta.dirname, '..', '..'), [
      'typespec',
      'ee/typespec',
    ]),
    [],
  )
})
