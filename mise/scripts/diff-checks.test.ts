import { describe, expect, it } from 'vitest'

import type { Plan } from './diff-checks.ts'
import {
  handwritten,
  importsChanged,
  lintPackages,
  maxLintPackages,
  planFor,
} from './diff-checks.ts'

const nothing: Plan = {
  go: false,
  lintConfig: false,
  ast: false,
  deps: false,
  providers: false,
  boundaries: false,
  copies: false,
  frontend: false,
}

describe('planFor', () => {
  it('runs nothing for a documentation change', () => {
    expect(planFor(['docs/a.md', 'README.md'])).toEqual(nothing)
  })

  it('runs the Go checks, the syntax rules, the Provider guard and the copy check for a Go change', () => {
    expect(planFor(['internal/foo/foo.go'])).toEqual({
      ...nothing,
      go: true,
      ast: true,
      providers: true,
      copies: true,
    })
  })

  it('leaves the copy check out for a Go fixture of an analyzer', () => {
    expect(planFor(['tools/analyzers/x/testdata/src/a/a.go'])).toEqual({
      ...nothing,
      go: true,
      ast: true,
      providers: true,
    })
  })

  it('runs the copy check for a contract, a fixture or the click-to-load rule', () => {
    expect(planFor(['openapi/site.openapi.json']).copies).toBe(true)
    expect(planFor(['fixtures/a/b.yml']).copies).toBe(true)
    expect(planFor(['ast-grep/rules/remote-image-loads-on-click.yml']).copies).toBe(true)
  })

  it('leaves the types and the lint of the frontend to CI and runs its quick checks', () => {
    expect(planFor(['src/pages/a.tsx'])).toEqual({
      ...nothing,
      ast: true,
      deps: true,
      providers: true,
      copies: true,
      frontend: true,
    })
  })

  it('lints the whole module when the config of the linter changed', () => {
    expect(planFor(['.golangci.yml'])).toEqual({ ...nothing, lintConfig: true, providers: true })
  })

  it('looks for unused dependencies when a package manifest changed', () => {
    expect(planFor(['package.json']).deps).toBe(true)
    expect(planFor(['packages/analytics/package.json']).deps).toBe(true)
  })

  it('runs the syntax rules when a rule or their config changed', () => {
    expect(planFor(['ast-grep/rules/a.yml']).ast).toBe(true)
    expect(planFor(['sgconfig.yml']).ast).toBe(true)
  })

  it('checks the package boundaries when their list changed', () => {
    expect(planFor(['easement.yml']).boundaries).toBe(true)
  })
})

describe('importsChanged', () => {
  it.each([
    ['a Go import', '+\t"github.com/getsphericon/sphericon/internal/foo"'],
    ['a named Go import', '-\tfoo "github.com/getsphericon/sphericon/internal/foo"'],
    ['a Go import of one line', '+import _ "embed"'],
    ['a TypeScript import', "+import { a } from './a.ts'"],
    ['the last line of a long TypeScript import', "+} from '@/components/a'"],
    ['a re-export', "-export * from './a.ts'"],
    ['an import for its effect', "+import './a.css'"],
    ['a dynamic import', "+const a = await import('./a.ts')"],
  ])('sees %s', (_, line) => {
    expect(importsChanged(`@@ -1 +1 @@\n${line}\n`)).toBe(true)
  })

  it.each([
    ['code', '+\treturn nil'],
    ['a Go string in a list', '+\t\t"internal/foo",'],
    ['a Go string that is returned', '+\treturn "foo"'],
    ['an import nobody changed', ' import { a } from "./a.ts"'],
    ['the names of the files', '--- a/src/import.ts\n+++ b/src/import.ts'],
  ])('passes over %s', (_, line) => {
    expect(importsChanged(line)).toBe(false)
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
    const packages = [
      'm/gen/site',
      'm/ee/gen/service',
      'm/ent',
      'm/ent/contact',
      'm/ent/schema',
      'm/internal/gen',
      'm',
    ]
    expect(handwritten('m', packages)).toEqual(['m/ent/schema', 'm/internal/gen', 'm'])
  })
})
