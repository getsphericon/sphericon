import { afterEach, expect, test, vi } from 'vitest'

import { ApiVersion, authMeGet, configure, contactsUpdate } from './index.ts'

afterEach(() => vi.unstubAllGlobals())

test('every call names the configured token and the API version the SDK was generated against', async () => {
  const seen: Request[] = []
  vi.stubGlobal('fetch', async (input: RequestInfo | URL, init?: RequestInit) => {
    seen.push(new Request(input, init))
    return Promise.resolve(Response.json({}))
  })
  configure({ baseUrl: 'https://api.example.test', token: 'secret' })

  await authMeGet()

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

test('conditional writes send If-Match and preserve the returned ETag', async () => {
  configure({ baseUrl: 'https://api.example.test', token: 'secret' })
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
  configure({ baseUrl: 'https://api.example.test', token: 'secret' })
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

  const result = await authMeGet()
  expect(result.status).toBe(429)
  expect(result.data).toEqual(problem)
  expect(result.headers.get('Sphericon-Version')).toBe('2026-12-10')
  expect(result.headers.get('Retry-After')).toBe('15')
})
