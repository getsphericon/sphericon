import { usePrefetchQuery } from '@tanstack/react-query'

import { sitePostalAddressFormatsGetOptions } from '../../../generated/site/@tanstack/react-query.gen.ts'

// PostalFormatPrefetch starts the read of a country's address format; the fields of that country
// read it from the cache, so it is read beside the country list, not after it.
export function PostalFormatPrefetch({ country }: { country: string }) {
  usePrefetchQuery({
    ...sitePostalAddressFormatsGetOptions({ path: { country } }),
    staleTime: 'static',
  })
  return null
}
