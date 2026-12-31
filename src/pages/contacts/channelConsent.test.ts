import { expect, test } from 'vitest'

import type { ChannelConsent, SiteEmailVerification } from '../../generated/site-orval/models.ts'
import { channelConsent, optOut, TIMESTAMPS } from '../../test/payloads.ts'
import { asksForVerification } from './channelConsent.ts'

const CLICKED: SiteEmailVerification = {
  via: 'person',
  verifiedAt: TIMESTAMPS.createdAt,
  captured: false,
}
const CAPTURED = { ...CLICKED, captured: true }
const SUPPRESSED: Partial<ChannelConsent> = {
  suppression: { reason: 'bounce', suppressedAt: TIMESTAMPS.createdAt },
}
const LEFT_EVERYTHING = { optOuts: [optOut({ kind: 'everything' })] }
const LEFT_BROADCASTS = { optOuts: [optOut({ kind: 'broadcasts' })] }

test.each([
  { address: 'an unverified address', verification: null, consent: {}, asks: true },
  { address: 'one clicked in a Captured message', verification: CAPTURED, consent: {}, asks: true },
  { address: 'a verified address', verification: CLICKED, consent: {}, asks: false },
  {
    address: 'an unverified one the Workspace holds back',
    verification: null,
    consent: { state: 'not_verified' as const },
    asks: true,
  },
  {
    address: 'an unverified one that left broadcasts',
    verification: null,
    consent: LEFT_BROADCASTS,
    asks: true,
  },
  {
    address: 'an unverified one that left everything',
    verification: null,
    consent: LEFT_EVERYTHING,
    asks: false,
  },
  {
    address: 'an unverified suppressed one',
    verification: null,
    consent: SUPPRESSED,
    asks: false,
  },
  {
    address: 'a suppressed one clicked in a Captured message',
    verification: CAPTURED,
    consent: SUPPRESSED,
    asks: false,
  },
  {
    address: 'a verified one that left everything',
    verification: CLICKED,
    consent: LEFT_EVERYTHING,
    asks: false,
  },
])('$address asks for verification: $asks', ({ verification, consent, asks }) => {
  const asked = asksForVerification(verification, channelConsent(consent))

  expect(asked).toBe(asks)
})
