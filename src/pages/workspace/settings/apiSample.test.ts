import { expect, test } from 'vitest'

import { apiCurlCommand } from './apiSample.ts'

test('a sample request carries an apostrophe of its body through the shell', () => {
  const command = apiCurlCommand('https://api.example.com/contacts/batch', {
    email: "o'brien@example.com",
  })

  expect(command).toContain(`
  --data @- <<'JSON'
{
  "email": "o'brien@example.com"
}
JSON`)
})
