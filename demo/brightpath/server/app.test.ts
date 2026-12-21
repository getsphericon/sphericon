import { ApiVersion, configure, contactsUpdate } from '@sphericon/node'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'

import { createApp } from './app.ts'

interface Received {
  path: string
  authorization: string | null
  body: unknown
}

// The outside boundary is the external API: the stub answers like it and keeps what it was sent.
let received: Received[]

beforeEach(() => {
  received = []
  configure({ baseUrl: 'https://api.test', token: 'demo-token' })
  vi.stubGlobal('fetch', async (input: RequestInfo | URL, init?: RequestInit) => {
    const request = new Request(input, init)
    received.push({
      path: new URL(request.url).pathname,
      authorization: request.headers.get('authorization'),
      body: await request.json(),
    })

    return Response.json({})
  })
})

afterEach(() => {
  vi.unstubAllGlobals()
})

test('Enroll upserts the Contact and records purchase with the email and subject id of the request', async () => {
  const response = await createApp().request('/enroll', {
    method: 'POST',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify({
      email: 'maya.learner@example.com',
      subjectId: 'user:maya.learner@example.com',
      courses: ['git-in-a-day', 'sql-for-analysts'],
    }),
  })

  expect(response.status).toBe(200)
  expect(received).toEqual([
    {
      path: '/contacts/batch',
      authorization: 'Bearer demo-token',
      body: {
        contacts: [
          { email: 'maya.learner@example.com', subjectId: 'user:maya.learner@example.com' },
        ],
      },
    },
    {
      path: '/events',
      authorization: 'Bearer demo-token',
      body: {
        events: [
          {
            action: 'purchase',
            email: 'maya.learner@example.com',
            subjectId: 'user:maya.learner@example.com',
            properties: {
              amount: 78,
              currency: 'USD',
              courses: ['git-in-a-day', 'sql-for-analysts'],
            },
          },
        ],
      },
    },
  ])
})

test('the external SDK keeps conditional requests and refusal headers', async () => {
  const version = Object.values(ApiVersion).at(-1)
  if (version === undefined) {
    throw new Error('Expected a generated API version')
  }
  const refusal = { code: 'rate_limited', status: 429, detail: 'Retry later' }
  const fetcher = vi.fn<typeof fetch>(async () =>
    Promise.resolve(
      Response.json(refusal, {
        status: 429,
        headers: {
          'Content-Type': 'application/problem+json',
          'Retry-After': '30',
          'Sphericon-Version': version,
        },
      }),
    ),
  )
  vi.stubGlobal('fetch', fetcher)

  const result = await contactsUpdate('42', { firstName: 'Maya' }, { 'If-Match': '"5"' })

  expect(fetcher).toHaveBeenCalledOnce()
  const call = fetcher.mock.calls[0]
  if (!call) {
    throw new Error('Expected an external API request')
  }
  const request = new Request(...call)
  expect(request.url).toBe('https://api.test/contacts/42')
  expect(request.method).toBe('PATCH')
  expect(request.headers.get('Authorization')).toBe('Bearer demo-token')
  expect(request.headers.get('If-Match')).toBe('"5"')
  expect(request.headers.get('Sphericon-Version')).toBe(version)
  expect(result.status).toBe(429)
  expect(result.data).toEqual(refusal)
  expect(result.headers.get('Retry-After')).toBe('30')
  expect(result.headers.get('Sphericon-Version')).toBe(version)
})
