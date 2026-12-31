import { expect, test } from 'vitest'

import { getSiteAuditExportUrl } from '../generated/site-orval/site-audit/site-audit.ts'
import { getSiteAuthSignInProviderAuthorizationGetUrl } from '../generated/site-orval/site-auth/site-auth.ts'
import { getSiteConnectionsLogoUrl } from '../generated/site-orval/site-connections/site-connections.ts'
import { getSiteContactImportsCreateUrl } from '../generated/site-orval/site-contact-imports/site-contact-imports.ts'
import {
  getSiteSegmentsPreviewUrl,
  getSiteSegmentVersionsGetUrl,
} from '../generated/site-orval/site-segments/site-segments.ts'
import {
  getSiteTopicChoicesListUrl,
  getSiteTopicsCreateUrl,
  getSiteTopicsListUrl,
} from '../generated/site-orval/site-topics/site-topics.ts'
import { getSiteUserGetMeUrl } from '../generated/site-orval/site-user/site-user.ts'
import { getStaffActivationLookupCreateUrl } from '../generated/staff-orval/staffmember-auth/staffmember-auth.ts'
import { checkMockExchange, malformedResponse } from './mockContract.ts'

function post(path: string, value: unknown) {
  return new Request(new URL(path, 'https://example.com'), {
    method: 'POST',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify(value),
  })
}

const create = (name = 'Promotions') => post(getSiteTopicsCreateUrl('101'), { name })
const created = () => Response.json({ id: '1' }, { status: 201 })

const list = (pageSize: number) =>
  new Request(
    new URL(
      getSiteTopicsListUrl('101', { pageSize, search: '123', archived: false }),
      'https://example.com',
    ),
  )
const emptyPage = () =>
  Response.json({ items: [], page: 1, pageSize: 25, totalItems: 0, totalPages: 0 })

test('the mock accepts the creation response and a field refusal', async () => {
  await expect(checkMockExchange(create(), created())).resolves.toBeUndefined()
  const conflict = Response.json({ fields: { name: 'Taken' } }, { status: 409 })
  await expect(checkMockExchange(create(), conflict)).resolves.toBeUndefined()
  const missingFields = Response.json({ form: 'Taken' }, { status: 409 })
  await expect(checkMockExchange(create(), missingFields)).rejects.toThrow(/fields/)
})

test('a request cannot exceed a field limit or submit an unknown Condition', async () => {
  await expect(checkMockExchange(create('a'.repeat(101)), created())).rejects.toThrow(/name/)
  const preview = post(getSiteSegmentsPreviewUrl('101'), {
    condition: { kind: 'group', combinator: 'and', entries: [{ kind: 'unknown' }] },
  })
  const result = Response.json({ contacts: [], count: 0, unknownEngagement: 0 })
  await expect(checkMockExchange(preview, result)).rejects.toThrow(/entries/)
})

test('the request must name an existing field and use valid path and page values', async () => {
  const extra = post(getSiteTopicsCreateUrl('101'), { name: 'Offers', hidden: true })
  await expect(checkMockExchange(extra, created())).rejects.toThrow(/hidden/)
  const badId = post(getSiteTopicsCreateUrl('x'), { name: 'Offers' })
  await expect(checkMockExchange(badId, created())).rejects.toThrow(/workspaceId/)
  await expect(checkMockExchange(list(25), emptyPage())).resolves.toBeUndefined()
  await expect(checkMockExchange(list(101), emptyPage())).rejects.toThrow(/pageSize/)
})

test('the mock must return the declared status, media type and response schema', async () => {
  await expect(checkMockExchange(create(), Response.json({ id: '1' }))).rejects.toThrow(/201/)
  await expect(checkMockExchange(create(), new Response('{}', { status: 201 }))).rejects.toThrow(
    /application\/json/,
  )
  await expect(checkMockExchange(create(), Response.json({}, { status: 201 }))).rejects.toThrow(
    /id/,
  )
  const lookup = post(getStaffActivationLookupCreateUrl(), { token: 'invitation' })
  await expect(checkMockExchange(lookup, Response.json({ email: 'invalid' }))).rejects.toThrow(
    /email/,
  )
})

test('a deliberately malformed response still checks the request', async () => {
  const empty = malformedResponse(new Response(null, { status: 201 }))
  await expect(checkMockExchange(create(), empty)).resolves.toBeUndefined()
  await expect(checkMockExchange(create(''), empty)).rejects.toThrow(/name/)
})

test('checks reads beyond Topics, including a missing field on the signed-in user', async () => {
  const request = new Request(new URL(getSiteUserGetMeUrl(), 'https://example.com'))
  await expect(checkMockExchange(request, Response.json({}))).rejects.toThrow(/email/)
})

test('an exploded query array validates every entry including the first', async () => {
  const url = getSiteTopicChoicesListUrl('101', { excludeTopic: ['bad', '1'] })
  await expect(
    checkMockExchange(new Request(new URL(url, 'https://example.com')), emptyPage()),
  ).rejects.toThrow(/excludeTopic/)
})

async function readSegmentVersion(version: number) {
  const url = getSiteSegmentVersionsGetUrl('101', '7', version)
  const request = new Request(new URL(url, 'https://example.com'))
  return checkMockExchange(request, Response.json({ fields: {} }, { status: 404 }))
}

test('a numeric path parameter is decoded and must be an integer', async () => {
  await expect(readSegmentVersion(1)).resolves.toBeUndefined()
  await expect(readSegmentVersion(1.5)).rejects.toThrow(/number/)
})

test('a CSV download needs the declared media type and attachment header', async () => {
  const request = new Request(new URL(getSiteAuditExportUrl('101'), 'https://example.com'))
  const headers = { 'Content-Type': 'text/csv; charset=utf-8' }
  await expect(checkMockExchange(request, new Response('id', { headers }))).rejects.toThrow(
    /content-disposition/i,
  )
  const download = { ...headers, 'Content-Disposition': 'attachment; filename="audit.csv"' }
  await expect(
    checkMockExchange(request, new Response('id', { headers: download })),
  ).resolves.toBeUndefined()
  await expect(
    checkMockExchange(
      request,
      new Response('id', { headers: { ...download, 'Content-Type': 'text/plain' } }),
    ),
  ).rejects.toThrow(/text\/csv/)
})

test('a cached logo can answer 304 with its cache headers and no PNG', async () => {
  const request = new Request(
    new URL(getSiteConnectionsLogoUrl('101', 'logo'), 'https://example.com'),
  )
  const headers = { 'Cache-Control': 'private', ETag: '"logo"' }
  await expect(
    checkMockExchange(request, new Response(null, { status: 304, headers })),
  ).resolves.toBeUndefined()
  await expect(
    checkMockExchange(
      request,
      new Response(null, { status: 304, headers: { 'Cache-Control': 'private' } }),
    ),
  ).rejects.toThrow(/ETag/)
  await expect(checkMockExchange(request, new Response('wrong', { headers }))).rejects.toThrow(
    /image\/png/,
  )
})

function importContacts(type: string) {
  return new Request(new URL(getSiteContactImportsCreateUrl('101'), 'https://example.com'), {
    method: 'POST',
    headers: { 'Content-Type': type },
    body: 'email\nada@example.com\n',
  })
}

test('a CSV upload checks its own media type and the JSON answer independently', async () => {
  const invalid = malformedResponse(Response.json({}))
  await expect(checkMockExchange(importContacts('application/json'), invalid)).rejects.toThrow(
    /text\/csv/,
  )
  await expect(checkMockExchange(importContacts('text/csv'), Response.json({}))).rejects.toThrow(
    /id/,
  )
  const refusal = Response.json({ fields: {} }, { status: 400 })
  await expect(
    checkMockExchange(importContacts('text/csv; charset=utf-8'), refusal),
  ).resolves.toBeUndefined()
})

test('a 200 logo response cannot omit the declared image', async () => {
  const url = getSiteConnectionsLogoUrl('101', 'logo')
  const headers = { 'Content-Type': 'image/png', 'Cache-Control': 'private', ETag: '"logo"' }
  const request = new Request(new URL(url, 'https://example.com'))
  await expect(checkMockExchange(request, new Response(null, { headers }))).rejects.toThrow(/body/)
})

test('the authorization redirect needs Location and does not expose the session cookie', async () => {
  const url = getSiteAuthSignInProviderAuthorizationGetUrl('example')
  const request = new Request(new URL(url, 'https://example.com'))
  await expect(checkMockExchange(request, new Response(null, { status: 302 }))).rejects.toThrow(
    /location/i,
  )
  await expect(
    checkMockExchange(request, Response.redirect('https://example.com/sign-in')),
  ).resolves.toBeUndefined()
})
