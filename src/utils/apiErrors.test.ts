import { describe, expect, test } from 'vitest'

import {
  getApiErrorMessage,
  getProblemFieldErrors,
  getRateLimitWait,
  isForbiddenError,
  isRateLimitedError,
} from './apiErrors.ts'

describe('getApiErrorMessage', () => {
  test('prefers detail over every other field', () => {
    const error = { code: 'invalid_request', detail: 'detail', form: 'form', title: 'title' }
    expect(getApiErrorMessage(error, 'fallback')).toBe('detail')
  })

  test('falls through detail → form → title → fallback', () => {
    expect(
      getApiErrorMessage({ code: 'invalid_request', form: 'form', title: 'title' }, 'fallback'),
    ).toBe('form')
    expect(getApiErrorMessage({ code: 'invalid_request', title: 'title' }, 'fallback')).toBe(
      'title',
    )
  })

  test('returns the fallback when error is null, undefined, or empty', () => {
    expect(getApiErrorMessage(null, 'fallback')).toBe('fallback')
    expect(getApiErrorMessage(undefined, 'fallback')).toBe('fallback')
    expect(getApiErrorMessage({}, 'fallback')).toBe('fallback')
  })
})

describe('isRateLimitedError', () => {
  test('is true only for a 429 problem body', () => {
    expect(
      isRateLimitedError({ code: 'invalid_request', status: 429, detail: 'rate limit exceeded' }),
    ).toBe(true)
    expect(isRateLimitedError({ code: 'invalid_request', status: 403 })).toBe(false)
    expect(isRateLimitedError(null)).toBe(false)
  })
})

describe('getRateLimitWait', () => {
  test('counts whole minutes (rounded up) from a minute and seconds below', () => {
    expect(getRateLimitWait({ code: 'invalid_request', status: 429, retryAfter: 3600 })).toEqual({
      unit: 'minutes',
      count: 60,
    })
    expect(getRateLimitWait({ code: 'invalid_request', status: 429, retryAfter: 61 })).toEqual({
      unit: 'minutes',
      count: 2,
    })
    expect(getRateLimitWait({ code: 'invalid_request', status: 429, retryAfter: 45 })).toEqual({
      unit: 'seconds',
      count: 45,
    })
  })

  test('is undefined without a 429 or without a wait', () => {
    expect(getRateLimitWait({ code: 'invalid_request', status: 429 })).toBeUndefined()
    expect(
      getRateLimitWait({ code: 'invalid_request', status: 403, retryAfter: 30 }),
    ).toBeUndefined()
    expect(getRateLimitWait(null)).toBeUndefined()
  })
})

describe('isForbiddenError', () => {
  test('is true only for a 403 problem body', () => {
    expect(
      isForbiddenError({ code: 'invalid_request', status: 403, detail: 'insufficient role' }),
    ).toBe(true)
    expect(isForbiddenError({ code: 'invalid_request', status: 400 })).toBe(false)
    expect(isForbiddenError({ code: 'invalid_request', detail: 'no status' })).toBe(false)
    expect(isForbiddenError(null)).toBe(false)
  })
})

describe('getProblemFieldErrors', () => {
  test('names each field as the form does, from the JSON Pointer the server wrote', () => {
    const problem = {
      code: 'invalid_request',
      status: 400,
      errors: [
        { pointer: '/entries/1/name', code: 'invalid_value', detail: 'written twice' },
        { pointer: '/name', code: 'invalid_value', detail: 'too long' },
        { pointer: '/name', code: 'invalid_value', detail: 'too short' },
        { pointer: '/a~1b/c~0d', code: 'invalid_value', detail: 'escaped' },
      ],
    }

    expect(getProblemFieldErrors(problem)).toEqual({
      'entries[1].name': ['written twice'],
      name: ['too long', 'too short'],
      'a/b.c~d': ['escaped'],
    })
  })
})
