import { usePrefetchQuery } from '@tanstack/react-query'

import { getSitePostalAddressFormatsGetSuspenseQueryOptions } from '../../generated/site-orval/site-postal-address-formats/site-postal-address-formats.ts'

// PostalFormatPrefetch starts the read of a country's address format; the fields of that country
// read it from the cache, so it is read beside the country list, not after it.
export function PostalFormatPrefetch({ country }: { country: string }) {
  usePrefetchQuery({
    ...getSitePostalAddressFormatsGetSuspenseQueryOptions(country),
    staleTime: 'static',
  })
  return null
}
