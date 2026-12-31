// The in-memory Go server sends its responses to this process (TestSiteFrontendContract).
// Exercise Orval's real Fetch success, refusal and empty-body paths against those bytes.
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { mock } from 'node:test'

import { parse } from 'content-disposition-header'

import {
  SiteContactDataExportsCreateResponse,
  SiteError,
  SiteSegmentsListResponse,
  SiteTopicsCreateResponse,
  SiteTopicsUpdateResponse,
} from '../../src/generated/site-orval/forms.ts'
import { siteContactDataExportsCreate } from '../../src/generated/site-orval/site-contacts/site-contacts.ts'
import { siteSegmentsList } from '../../src/generated/site-orval/site-segments/site-segments.ts'
import {
  siteTopicsCreate,
  siteTopicsUpdate,
} from '../../src/generated/site-orval/site-topics/site-topics.ts'

interface Exchange {
  Method: string
  Path: string
  Headers: Record<string, string>
  Body: string
  Status: number
}

const samples: Exchange[] = JSON.parse(readFileSync(0, 'utf8'))
const workspaceId = process.argv[2]
assert.ok(workspaceId)
const statuses = [201, 409, 204, 200, 200]
mock.method(globalThis, 'fetch', (url: string, init: RequestInit) => {
  const sample = samples.shift()
  assert.ok(sample, `No recorded response for ${init.method} ${url}`)
  assert.equal(init.method, sample.Method)
  assert.equal(url, sample.Path)
  assert.equal(sample.Status, statuses.shift())
  const headers = new Headers(sample.Headers)
  if (sample.Status === 204) {
    assert.equal(sample.Body, '')
    return new Response(null, { status: sample.Status, headers })
  }
  assert.equal(headers.get('Content-Type')?.split(';')[0], 'application/json')
  return new Response(sample.Body, { status: sample.Status, headers })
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
const page = SiteSegmentsListResponse.parse(await siteSegmentsList(workspaceId, { pageSize: 1 }))
assert.equal(page.page, 1)
assert.equal(page.pageSize, 1)
assert.equal(page.items.length, 1)
assert.deepEqual(page.items[0]?.condition, {
  kind: 'group',
  combinator: 'and',
  entries: [{ kind: 'attribute', attribute: 'email', test: { kind: 'presence', operator: 'set' } }],
})

const contactId = process.argv[3]
assert.ok(contactId)
const download = await siteContactDataExportsCreate(workspaceId, contactId)
const document = SiteContactDataExportsCreateResponse.parse(download.data)
assert.equal(document.contact.id, contactId)
const disposition = download.headers.get('Content-Disposition')
assert.ok(disposition)
const attachment = parse(disposition)
assert.equal(attachment.type, 'attachment')
assert.equal(attachment.parameters.filename, `contact-${contactId}-export.json`)
assert.deepEqual(samples, [])
