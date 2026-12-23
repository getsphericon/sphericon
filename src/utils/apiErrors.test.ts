import { describe, expect, test } from 'vitest'

import { requestError } from '../test/siteRefusal.ts'
import {
  getApiErrorMessage,
  getSiteFieldErrors,
  getStaffFieldErrors,
  getRateLimitWait,
  isEmailVerificationRequiredError,
  isForbiddenError,
  isRateLimitedError,
  isSecondFactorRequiredError,
} from './apiErrors.ts'

describe('getApiErrorMessage', () => {
  test('uses the general Site refusal message', () => {
    const error = { fields: { name: 'Name is taken' }, form: 'Choose another name' }
    expect(getApiErrorMessage(error, 'fallback')).toBe('Choose another name')
  })

  test('returns the fallback when error is null, undefined, or empty', () => {
    expect(getApiErrorMessage(null, 'fallback')).toBe('fallback')
    expect(getApiErrorMessage(undefined, 'fallback')).toBe('fallback')
    expect(getApiErrorMessage({}, 'fallback')).toBe('fallback')
  })
})

describe('isRateLimitedError', () => {
  test('is true only for a 429 response', () => {
    expect(isRateLimitedError(requestError(429, { fields: {}, form: 'rate limit exceeded' }))).toBe(
      true,
    )
    expect(isRateLimitedError(requestError(403, { fields: {} }))).toBe(false)
    expect(isRateLimitedError(null)).toBe(false)
  })
})

describe('getRateLimitWait', () => {
  test('counts whole minutes (rounded up) from a minute and seconds below', () => {
    expect(getRateLimitWait(requestError(429, { fields: {}, retryAfter: 3600 }))).toEqual({
      unit: 'minutes',
      count: 60,
    })
    expect(getRateLimitWait(requestError(429, { fields: {}, retryAfter: 61 }))).toEqual({
      unit: 'minutes',
      count: 2,
    })
    expect(getRateLimitWait(requestError(429, { fields: {}, retryAfter: 45 }))).toEqual({
      unit: 'seconds',
      count: 45,
    })
  })

  test('is undefined without a 429 or without a wait', () => {
    expect(getRateLimitWait(requestError(429, { fields: {} }))).toBeUndefined()
    expect(getRateLimitWait(requestError(403, { fields: {}, retryAfter: 30 }))).toBeUndefined()
    expect(getRateLimitWait(null)).toBeUndefined()
  })
})

describe('isForbiddenError', () => {
  test('is true only for a 403 response', () => {
    expect(isForbiddenError(requestError(403, { fields: {}, form: 'insufficient role' }))).toBe(
      true,
    )
    expect(isForbiddenError(requestError(400, { fields: {} }))).toBe(false)
    expect(isForbiddenError({ fields: {}, form: 'no status' })).toBe(false)
    expect(isForbiddenError(null)).toBe(false)
  })
})

test.each([
  {
    response: { status: 403, code: 'second_factor_required' },
    enrollment: true,
    verification: false,
  },
  {
    response: { status: 403, code: 'email_verification_required' },
    enrollment: false,
    verification: true,
  },
  { response: { status: 403 }, enrollment: false, verification: false },
  {
    response: { status: 409, code: 'second_factor_required' },
    enrollment: false,
    verification: false,
  },
])('matches the recovery flow for $response', ({ response, enrollment, verification }) => {
  const error = requestError(response.status, {
    code: response.code,
    fields: {},
    form: 'You must set up two-factor authentication or verify your email address',
  })
  expect(isSecondFactorRequiredError(error)).toBe(enrollment)
  expect(isEmailVerificationRequiredError(error)).toBe(verification)
})

describe('field refusals', () => {
  test('preserves the Site form field path and message', () => {
    expect(getSiteFieldErrors({ fields: { 'entries[1].name': 'Name is taken' } })).toEqual({
      'entries[1].name': 'Name is taken',
    })
  })

  test('reads Staff field pointers for the Staff forms', () => {
    const error = Object.assign(new Error(), {
      status: 400,
      info: {
        code: 'invalid_request',
        status: 400,
        errors: [
          { pointer: '/entries/1/name', code: 'invalid_value', detail: 'written twice' },
          { pointer: '/a~1b/c~0d', code: 'invalid_value', detail: 'escaped' },
        ],
      },
    })
    expect(getStaffFieldErrors(error)).toEqual({
      'entries[1].name': ['written twice'],
      'a/b.c~d': ['escaped'],
    })
  })
})

test('a generated Fetch refusal uses the HTTP status and the Site body', () => {
  const error = Object.assign(new Error('Request failed'), {
    status: 403,
    info: { code: 'second_factor_required', fields: {} },
  })
  expect(isSecondFactorRequiredError(error)).toBe(true)
})
