import { expect, test } from 'vitest'

import { stepSchemas } from './stepSchemas.ts'

const HTTP = { stored: true, name: 'notify', url: '', headers: [], body: '{}', secret: '' }

test('the HTTP step form takes a base64 signing secret, or none to keep the stored one', () => {
  const taken = ['', 'whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw', 'dGVzdC1zZWNyZXQ=']
  const refused = ['whsec_', 'whsec_x', 'whsec_not base64', 'submitted-secret']

  const takenRefused = taken.filter(
    (secret) => !stepSchemas.http.safeParse({ ...HTTP, secret }).success,
  )
  const refusedTaken = refused.filter(
    (secret) => stepSchemas.http.safeParse({ ...HTTP, secret }).success,
  )

  expect(takenRefused).toEqual([])
  expect(refusedTaken).toEqual([])
})

test('a malformed signing secret is refused in the words of the field', () => {
  const malformed = stepSchemas.http.safeParse({ ...HTTP, secret: 'submitted-secret' })

  expect(malformed.error?.issues.map((issue) => [issue.path, issue.message])).toEqual([
    [['secret'], 'The secret is not a valid base64 key'],
  ])
})

test('a new HTTP step needs its URL, a stored one keeps the stored URL when left empty', () => {
  const fresh = stepSchemas.http.safeParse({ ...HTTP, stored: false })
  const stored = stepSchemas.http.safeParse(HTTP)

  expect(fresh.error?.issues.map((issue) => [issue.path, issue.message])).toEqual([
    [['url'], 'This field is required'],
  ])
  expect(stored.success).toBe(true)
})

// A Save would write a blank wait as zero seconds (definitionOf), so the form must refuse it.
test('a wait takes zero seconds and refuses a blank', () => {
  expect(stepSchemas.wait.safeParse({ seconds: 0 }).success).toBe(true)
  expect(stepSchemas.wait.safeParse({ seconds: null }).success).toBe(false)
})
