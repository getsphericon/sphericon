import { afterEach, expect, test } from 'vitest'

import { sentryDsn } from './instance.ts'

afterEach(() => {
  Reflect.deleteProperty(window, '__SENTRY_DSN__')
})

test('reporting is off unless the page carries a DSN', () => {
  expect(sentryDsn()).toBe('')

  Reflect.set(window, '__SENTRY_DSN__', '  ')
  expect(sentryDsn()).toBe('')

  Reflect.set(window, '__SENTRY_DSN__', 42)
  expect(sentryDsn()).toBe('')

  Reflect.set(window, '__SENTRY_DSN__', ' https://key@o1.ingest.sentry.io/2 ')
  expect(sentryDsn()).toBe('https://key@o1.ingest.sentry.io/2')
})
