import { expect, test } from 'vitest'

import { signinProvidersOptions } from './signinProvidersOptions.ts'

// A Staff member closing sign-up shows at once (ADR 0237): the answer is read again whenever a page
// asks for it, never served from the 30 s the rest of the app reuses a read for.
test('the public auth answer is never fresh', () => {
  expect(signinProvidersOptions().staleTime).toBe(0)
})
