import { afterEach, beforeEach, expect, test, vi } from 'vitest'

import { ApiVersion, meGet, configure, contactsUpdate } from './index.ts'

beforeEach(() => configure({ baseUrl: 'https://api.example.test', token: 'secret' }))
afterEach(() => vi.unstubAllGlobals())

test('every call names the configured token and the API version the SDK was generated against', async () => {
  const seen: Request[] = []
  vi.stubGlobal('fetch', async (input: RequestInfo | URL, init?: RequestInit) => {
    seen.push(new Request(input, init))
    return Promise.resolve(Response.json({}))
  })
  await meGet()

  expect(
    seen.map((request) => ({
      url: request.url,
      version: request.headers.get('Sphericon-Version'),
      authorization: request.headers.get('Authorization'),
    })),
  ).toEqual([
    {
      url: 'https://api.example.test/me',
      version: Object.values(ApiVersion).at(-1),
      authorization: 'Bearer secret',
    },
  ])
})

test('a call goes to api.sphericon.app unless configure names an instance of your own', async () => {
  const seen: string[] = []
  vi.stubGlobal('fetch', async (input: RequestInfo | URL, init?: RequestInit) => {
    seen.push(new Request(input, init).url)
    return Promise.resolve(Response.json({}))
  })

  configure({ token: 'secret' })
  await meGet()
  configure({ token: 'secret', baseUrl: 'https://crm.example.com/api/' })
  await meGet()
  configure({ token: 'secret' })
  await meGet()

  expect(seen).toEqual([
    'https://api.sphericon.app/me',
    'https://crm.example.com/api/me',
    'https://api.sphericon.app/me',
  ])
})

test('conditional writes send If-Match and preserve the returned ETag', async () => {
  vi.stubGlobal('fetch', async (input: RequestInfo | URL, init?: RequestInit) => {
    const request = new Request(input, init)
    expect(request.headers.get('If-Match')).toBe('"2"')
    expect(request.headers.get('Content-Type')).toBe('application/merge-patch+json')
    expect(await request.json()).toEqual({ firstName: 'Ada' })
    return Response.json({}, { headers: { ETag: '"3"' } })
  })

  const response = await contactsUpdate('1', { firstName: 'Ada' }, { 'If-Match': '"2"' })

  expect(response.headers.get('ETag')).toBe('"3"')
})

test('HTTP refusals preserve Problem Details, the API version and the retry delay', async () => {
  const problem = { status: 429, title: 'Too many requests' }
  vi.stubGlobal('fetch', async () =>
    Promise.resolve(
      Response.json(problem, {
        status: 429,
        headers: {
          'Content-Type': 'application/problem+json',
          'Sphericon-Version': '2026-12-10',
          'Retry-After': '15',
        },
      }),
    ),
  )

  const result = await meGet()
  expect(result.status).toBe(429)
  expect(result.data).toEqual(problem)
  expect(result.headers.get('Sphericon-Version')).toBe('2026-12-10')
  expect(result.headers.get('Retry-After')).toBe('15')
})
