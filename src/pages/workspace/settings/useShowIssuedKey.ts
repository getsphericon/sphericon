import { createSafeContext } from '@mantine/core'

import type { SiteEventSourceKeyResponse } from '../../../generated/site-orval/models.ts'

// Hands a Key the server has just issued to the platform page, which shows it. The mutation that
// issues one takes `gcTime: 0`, so the Key does not stay in the client's cache either.
export const [ShowIssuedKeyProvider, useShowIssuedKey] = createSafeContext<
  (issued: SiteEventSourceKeyResponse) => void
>('a dialog that hands on its Key is mounted without the page that shows it')
