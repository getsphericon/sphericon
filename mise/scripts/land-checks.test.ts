import { describe, expect, it } from 'vitest'

import {
  conflictMessage,
  evidenceLine,
  generatedFiles,
  lintPackages,
  maxLintPackages,
  planFor,
} from './land-checks.ts'

describe('planFor', () => {
  it('runs nothing for a documentation change', () => {
    expect(planFor(['docs/a.md', 'README.md'])).toEqual({
      go: false,
      copies: false,
      frontend: false,
    })
  })

  it('runs the Go checks and the copy check for a Go change', () => {
    expect(planFor(['internal/foo/foo.go'])).toEqual({ go: true, copies: true, frontend: false })
  })

  it('runs only the Go checks for a Go fixture of an analyzer', () => {
    expect(planFor(['tools/analyzers/x/testdata/src/a/a.go'])).toEqual({
      go: true,
      copies: false,
      frontend: false,
    })
  })

  it('runs the copy check for a contract, a fixture or the click-to-load rule', () => {
    expect(planFor(['openapi/site.openapi.json']).copies).toBe(true)
    expect(planFor(['fixtures/a/b.yml']).copies).toBe(true)
    expect(planFor(['ast-grep/rules/remote-image-loads-on-click.yml']).copies).toBe(true)
  })

  it('leaves the frontend to CI and still runs the copy check for TypeScript', () => {
    expect(planFor(['src/pages/a.tsx'])).toEqual({ go: false, copies: true, frontend: true })
  })
})

describe('evidenceLine', () => {
  it('names what ran and what is left to CI', () => {
    expect(evidenceLine(['check:vet', 'check:adr'], ['check:fe'])).toBe(
      'ran locally before the push: check:vet, check:adr; left to CI: check:fe; CI runs the full suites',
    )
    expect(evidenceLine(['check:adr'], [])).toBe(
      'ran locally before the push: check:adr; CI runs the full suites',
    )
  })
})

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

const many = (n: number) => Array.from({ length: n }, (_, i) => `p/${i}`)

describe('lintPackages', () => {
  it('lints the changed packages and their importers up to the cap', () => {
    const importers = many(maxLintPackages - 1).map((p) => `i/${p}`)
    const { packages, importersLeftToCi } = lintPackages(['a'], importers)
    expect(packages).toHaveLength(maxLintPackages)
    expect(importersLeftToCi).toBe(0)
  })

  it('lints the changed packages alone above the cap and counts the importers left out', () => {
    const importers = many(maxLintPackages).map((p) => `i/${p}`)
    expect(lintPackages(['b', 'a'], importers)).toEqual({
      packages: ['a', 'b'],
      importersLeftToCi: maxLintPackages,
    })
  })
})
