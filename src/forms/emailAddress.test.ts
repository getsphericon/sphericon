import { expect, test } from 'vitest'

import { zEmailAddress as zSiteEmailAddress } from '../generated/site/zod.gen.ts'
import { EmailAddress as zStaffEmailAddress } from '../generated/staff-orval/forms.ts'
import { EmailAddress as zStaffeeEmailAddress } from '../generated/staffee-orval/forms.ts'

// The generated address rule of every console surface.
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
    expect(rules.map((rule) => rule.safeParse(address).success)).toEqual([false, false, false])
  },
)
