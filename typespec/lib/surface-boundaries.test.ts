import assert from 'node:assert/strict'
import { join } from 'node:path'
import { test } from 'node:test'

import { findContractSurfaceDependencies } from './surface-boundaries.ts'

const fixtures = join(import.meta.dirname, 'testdata', 'surface-boundaries')

await test('surfaces may not use shared models, enums or validation scalars', async () => {
  assert.deepEqual(await findContractSurfaceDependencies(join(fixtures, 'shared')), [
    'external/main.tsp#getContact -> common/contact.tsp#Contact',
    'site/main.tsp#getContact -> common/contact.tsp#Contact',
    'site/main.tsp#searchContacts -> common/contact.tsp#ContactNumber',
    'site/main.tsp#searchContacts.state -> common/contact.tsp#ContactState',
  ])
})

await test('surfaces may declare structurally identical transport models', async () => {
  assert.deepEqual(await findContractSurfaceDependencies(join(fixtures, 'independent')), [])
})

await test('spreading a model declared by another surface is a cross-surface dependency', async () => {
  assert.deepEqual(await findContractSurfaceDependencies(join(fixtures, 'foreign')), [
    'external/main.tsp -> site/main.tsp',
    'external/main.tsp#ContactView -> site/main.tsp#Contact',
  ])
})

await test('a surface of one root may not use a surface of another root', async () => {
  assert.deepEqual(
    await findContractSurfaceDependencies(
      join(fixtures, 'roots', 'core'),
      join(fixtures, 'roots', 'edition'),
    ),
    ['service/main.tsp -> staff/main.tsp', 'service/main.tsp#MemberView -> staff/main.tsp#Member'],
  )
})
