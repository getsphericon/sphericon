import { spawnSync } from 'node:child_process'

import { describe, expect, it } from 'vitest'

// The URL rules of ADR 0330 (vacuum.urls.yaml, and the PUT rule of vacuum.external.yaml) against
// mise/testdata/url-rules.openapi.json: one violation per rule, and one PUT of the allowed form
// (`/orders/{orderId}/note`, with GET and DELETE) that must pass. The description of a tag, which
// vacuum.external.yaml requires too, is proved here as well.
const FIXTURE = 'mise/testdata/url-rules.openapi.json'

const lint = (ruleset: string) => {
  const run = spawnSync(
    'vacuum',
    [
      'lint',
      '--no-banner',
      '--no-style',
      '--no-clip',
      '-d',
      '-f',
      'vacuum-functions',
      '-r',
      ruleset,
      FIXTURE,
    ],
    { encoding: 'utf8', cwd: new URL('../../', import.meta.url) },
  )
  expect(run.error).toBeUndefined()
  return { status: run.status, out: run.stdout }
}

describe('check:openapi URL rules', () => {
  const urls = lint('vacuum.urls.yaml')
  const external = lint('vacuum.external.yaml')

  it('fails a path parameter named id', () => {
    expect(urls.status).toBe(1)
    expect(urls.out).toContain('path parameter id is named id')
  })

  it('fails a query parameter that carries personal data', () => {
    expect(urls.out).toContain('query parameter email puts personal data')
  })

  it('fails an operation with more than one 2xx response', () => {
    expect(urls.out).toContain('more than one 2xx response: 200, 201')
  })

  it('fails a PUT on a resource addressed by its id', () => {
    expect(external.status).toBe(1)
    expect(external.out).toContain('PUT /contacts/{contactId} replaces a resource')
  })

  it('fails a PUT on a sub-resource without GET and DELETE', () => {
    expect(external.out).toContain(
      'PUT /orders/{orderId}/subscription sets a value that can be absent, so the path also has GET and DELETE',
    )
  })

  it('lets a PUT that sets a value that can be absent pass', () => {
    expect(external.out).not.toContain('PUT /orders/{orderId}/note')
  })

  it('fails a tag without a description', () => {
    expect(external.out).toMatch(/✗\s+tag `Segments` must have a description/)
    expect(external.out).not.toContain('tag `Orders`')
  })

  it('lets an ordinal child number name its path parameter (ADR 0344)', () => {
    expect(urls.out).not.toContain('segmentVersionNumber')
  })
})
