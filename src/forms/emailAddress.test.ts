import { expect, test } from 'vitest'

import { EmailAddress as zSiteEmailAddress } from '../generated/site-orval/forms.ts'
import { zEmailAddress as zStaffEmailAddress } from '../generated/staff/zod.gen.ts'
import { zEmailAddress as zStaffeeEmailAddress } from '../generated/staffee/zod.gen.ts'

// The generated address rule of every console surface (openapi-ts.config.ts).
const rules = [zSiteEmailAddress, zStaffEmailAddress, zStaffeeEmailAddress]

test.each([
  'user@пример.рф',
  'user@xn--e1afmkfd.xn--p1ai',
  // The server judges these, under the field.
  'user@foo-.example',
  'user@intranet',
])('the client takes %s', (address) => {
  expect(rules.map((rule) => rule.safeParse(address).success)).toEqual([true, true, true])
})

test.each(['user', 'user@', '@example.com', 'us er@example.com', '   '])(
  'the client refuses "%s" as no email address',
  (address) => {
    expect(rules.map((rule) => rule.safeParse(address).error?.issues[0]?.message)).toEqual(
      rules.map(() => 'Invalid email address'),
    )
  },
)
