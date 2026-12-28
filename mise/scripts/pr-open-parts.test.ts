import { describe, expect, it } from 'vitest'

import { conflictMessage, generatedFiles } from './pr-open-parts.ts'

describe('generatedFiles', () => {
  it('reads the files marked generated from check-attr -z output', () => {
    const out =
      'a.gen.ts\0linguist-generated\0true\0b.go\0linguist-generated\0false\0c.go\0linguist-generated\0unspecified\0'
    expect([...generatedFiles(out)]).toEqual(['a.gen.ts'])
  })
})

describe('conflictMessage', () => {
  it('gives the recipe when every conflicted file is generated', () => {
    const msg = conflictMessage(
      ['gen/a.go', 'openapi/x.openapi.json'],
      new Set(['gen/a.go', 'openapi/x.openapi.json']),
    )
    expect(msg).toContain('  gen/a.go\n  openapi/x.openapi.json')
    expect(msg).toContain('mise run generate:*')
    expect(msg).toContain('git rebase --continue')
  })

  it('asks for a manual resolution when one file is hand-written', () => {
    const msg = conflictMessage(['gen/a.go', 'main.go'], new Set(['gen/a.go']))
    expect(msg).not.toContain('generate:*')
    expect(msg).toContain('resolve them')
  })
})
