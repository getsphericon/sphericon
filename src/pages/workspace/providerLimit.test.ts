import { expect, test } from 'vitest'

import { requiresProviderLimit } from '../../components/sending-setup/providerLimit.ts'
import type { SiteIntegrationConfig } from '../../generated/site/types.gen.ts'

const amazon: SiteIntegrationConfig = {
  kind: 'ses',
  region: 'ru-central1',
  accessKeyId: '',
  secretAccessKey: '',
  accessKeyIdLast4: '1234',
  from: 'news@acme.test',
  fromName: '',
  configurationSet: '',
  configurationSetMissing: false,
}

test('an SES-compatible service requires the Provider limit', () => {
  expect(
    requiresProviderLimit({
      ...amazon,
      kind: 'sesCompatible',
      endpoint: 'https://email.example.com',
    }),
  ).toBe(true)
})

test('Amazon SES reports its own limits', () => {
  expect(requiresProviderLimit(amazon)).toBe(false)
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
