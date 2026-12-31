// The in-memory Go server sends three responses to this process (TestSiteConsoleContract).
// Exercise Orval's real Fetch success, refusal and empty-body paths against those bytes.
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { mock } from 'node:test'

import {
  SiteError,
  SiteTopicsCreateResponse,
  SiteTopicsUpdateResponse,
} from '../../src/generated/site-orval/forms.ts'
import {
  siteTopicsCreate,
  siteTopicsUpdate,
} from '../../src/generated/site-orval/site-topics/site-topics.ts'

interface Exchange {
  Method: string
  Path: string
  ContentType: string
  Body: string
  Status: number
}

const samples: Exchange[] = JSON.parse(readFileSync(0, 'utf8'))
const workspaceId = process.argv[2]
assert.ok(workspaceId)
const statuses = [201, 409, 204]
mock.method(globalThis, 'fetch', (url: string, init: RequestInit) => {
  const sample = samples.shift()
  assert.ok(sample)
  assert.equal(init.method, sample.Method)
  assert.equal(url, sample.Path)
  assert.equal(sample.Status, statuses.shift())
  if (sample.Status === 204) {
    assert.equal(sample.Body, '')
    return new Response(null, { status: sample.Status })
  }
  assert.equal(sample.ContentType.split(';')[0], 'application/json')
  return new Response(sample.Body, {
    status: sample.Status,
    headers: { 'content-type': sample.ContentType },
  })
})

const input = { name: 'Receipts' }
const created = SiteTopicsCreateResponse.parse(await siteTopicsCreate(workspaceId, input))
await assert.rejects(siteTopicsCreate(workspaceId, input), (error: unknown) => {
  assert.ok(error instanceof Error && 'status' in error && 'info' in error)
  assert.equal(error.status, 409)
  assert.ok(SiteError.parse(error.info).fields.name)
  return true
})
SiteTopicsUpdateResponse.parse(
  await siteTopicsUpdate(workspaceId, created.id, { name: 'Invoices' }),
)
assert.deepEqual(samples, [])
