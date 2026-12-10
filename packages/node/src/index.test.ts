import { expect, test } from 'vitest'

import { client } from './generated/external/client.gen.ts'
import { ApiVersion, authMeGet, configure } from './index.ts'

test('every call names the API version the SDK was generated against in Sphericon-Version', async () => {
  const seen: Request[] = []
  client.setConfig({
    fetch: async (input: URL | RequestInfo, init?: RequestInit) => {
      const request = new Request(input, init)
      seen.push(request)
      await request.text()
      return new Response('{}', { status: 200, headers: { 'Content-Type': 'application/json' } })
    },
  })
  configure({ baseUrl: 'https://api.example.test', token: 'secret' })

  await authMeGet()

  const versions = Object.values(ApiVersion)
  expect(
    seen.map((request) => ({
      version: request.headers.get('Sphericon-Version'),
      authorization: request.headers.get('Authorization'),
    })),
  ).toEqual([{ version: versions[versions.length - 1], authorization: 'Bearer secret' }])
})
