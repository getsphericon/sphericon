import { describe, expect, it } from 'vitest'

import { handwritten, lintPackages, maxLintPackages, planFor } from './diff-checks.ts'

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

const many = (n: number) => Array.from({ length: n }, (_, i) => `p/${i}`)

describe('lintPackages', () => {
  it('lints the changed packages and their importers up to the cap', () => {
    const importers = many(maxLintPackages - 1).map((p) => `i/${p}`)
    expect(lintPackages(['a'], importers)).toEqual({
      packages: ['a', ...importers].toSorted(),
      importersLeftToCi: 0,
    })
  })

  it('lints the changed packages alone above the cap and counts the importers left out', () => {
    const importers = many(maxLintPackages).map((p) => `i/${p}`)
    expect(lintPackages(['b', 'a'], importers)).toEqual({
      packages: ['a', 'b'],
      importersLeftToCi: maxLintPackages,
    })
  })
})

describe('handwritten', () => {
  it('leaves out the generated trees and keeps the ent schema', () => {
    const packages = ['m/gen/site', 'm/ent', 'm/ent/contact', 'm/ent/schema', 'm/internal/gen', 'm']
    expect(handwritten('m', packages)).toEqual(['m/ent/schema', 'm/internal/gen', 'm'])
  })
})
