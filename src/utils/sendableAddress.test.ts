import { expect, it } from 'vitest'

import addresses from '../../internal/kernel/emailblocksrender/testdata/addresses.json' with { type: 'json' }
import { PICTURE_SCHEMES } from './pictures.ts'
import { LINK_SCHEMES, sendable } from './sendableAddress.ts'

// The table internal/vocabulary/emailblocks reads too: the editor takes an address as the server does.
function schemesOf(kind: string) {
  return kind === 'image' ? PICTURE_SCHEMES : LINK_SCHEMES
}

it.each(addresses.cases)('$name', ({ kind, address, ok }) => {
  expect(sendable(address, schemesOf(kind))).toBe(ok)
})
