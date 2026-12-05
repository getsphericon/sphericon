import { expect, test } from 'vitest'

import type { SiteIntegrationConfig } from '../../generated/site/types.gen.ts'
import { requiresProviderLimit } from './providerLimit.ts'

function ses(endpoint: string): SiteIntegrationConfig {
  return {
    kind: 'ses',
    region: 'ru-central1',
    accessKeyId: '',
    secretAccessKey: '',
    accessKeyIdLast4: '1234',
    from: 'news@acme.test',
    fromName: '',
    endpoint,
    configurationSet: '',
    configurationSetMissing: false,
  }
}

test('an SES Integration with its own endpoint requires the Provider limit', () => {
  expect(requiresProviderLimit(ses('https://postbox.cloud.yandex.net'))).toBe(true)
})

test('AWS SES, with no endpoint, reports its own limits', () => {
  expect(requiresProviderLimit(ses(''))).toBe(false)
  expect(requiresProviderLimit(ses('   '))).toBe(false)
})

test('SMTP and the Test inbox never require it', () => {
  expect(
    requiresProviderLimit({
      kind: 'smtp',
      host: 'smtp.acme.test',
      port: 587,
      username: '',
      password: '',
      from: 'news@acme.test',
      fromName: '',
    }),
  ).toBe(false)
  expect(requiresProviderLimit({ kind: 'inbox' })).toBe(false)
})
