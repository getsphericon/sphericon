import { expect, test } from 'vitest'

import { BACKEND_SDKS, sdkSample } from './backendSdks.ts'

test.each(BACKEND_SDKS)('the $label sample names the address of an instance of your own', (sdk) => {
  expect(sdkSample(sdk, 'https://crm.example.com/api')).toContain('https://crm.example.com/api')
})

test.each(BACKEND_SDKS)(
  'the $label sample leaves out the address the SDK calls by itself',
  (sdk) => {
    const sample = sdkSample(sdk, 'https://api.sphericon.app')
    expect(sample).toContain('SPHERICON_API_TOKEN')
    expect(sample).not.toContain('https://')
  },
)
