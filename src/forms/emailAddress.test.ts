import { expect, test } from 'vitest'

import { zEmailAddress as zSiteEmailAddress } from '../generated/site/zod.gen.ts'
import { zEmailAddress as zStaffEmailAddress } from '../generated/staff/zod.gen.ts'
import { zEmailAddress as zStaffeeEmailAddress } from '../generated/staffee/zod.gen.ts'

// The generated address rule of every console surface (openapi-ts.config.ts,
// `leaveEmailSyntaxToServer`).
const rules = [zSiteEmailAddress, zStaffEmailAddress, zStaffeeEmailAddress]

const TAKEN = [
  'user@пример.рф',
  'user@xn--e1afmkfd.xn--p1ai',
  // The server refuses this one, under the field.
  'user@foo-.example',
  `${'a'.repeat(308)}@example.com`,
]
const REFUSED = ['', '   ', `${'a'.repeat(309)}@example.com`]

const takes = (address: string) => rules.every((rule) => rule.safeParse(address).success)
const refuses = (address: string) => rules.every((rule) => !rule.safeParse(address).success)

test("an address's syntax is left to the server: the client takes any one that is there and fits", () => {
  const taken = TAKEN.filter((address) => takes(address))
  const refused = REFUSED.filter((address) => refuses(address))

  expect(taken).toEqual(TAKEN)
  expect(refused).toEqual(REFUSED)
})
