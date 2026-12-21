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

test('HTTP refusals expose the status and parsed Problem Details', async () => {
  configure({ baseUrl: 'https://api.example.test', token: 'secret' })
  const problem = { status: 401, title: 'Unauthorized' }
  vi.stubGlobal('fetch', async () =>
    Promise.resolve(
      Response.json(problem, {
        status: 401,
        headers: { 'Content-Type': 'application/problem+json' },
      }),
    ),
  )

  await expect(authMeGet()).rejects.toMatchObject({ status: 401, info: problem })
})
