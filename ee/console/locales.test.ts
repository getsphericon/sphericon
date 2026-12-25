import { flattenObject } from 'es-toolkit'
import { expect, test } from 'vitest'

import en from './locales/en/edition.json' with { type: 'json' }

// As in the core's texts (src/locales.test.ts): a quantity follows the User's Regional format.
test('a count in a string is always written with the number format', () => {
  const bare = Object.entries(flattenObject(en)).filter(([, text]) =>
    String(text).includes('{{count}}'),
  )

  expect(bare.map(([key]) => key)).toEqual([])
})
