import { hashKey, useQueryClient } from '@tanstack/react-query'
import { useCallback, useSyncExternalStore } from 'react'

import type { SiteUserResource } from '../generated/site-orval/models.ts'
import { getSiteUserGetMeQueryKey } from '../generated/site-orval/site-user/site-user.ts'
import { resolveLocale } from '../i18n.ts'
import { formatChange, formatPointChange } from '../utils/change.ts'
import {
  formatDate,
  formatDateTime,
  formatDay,
  formatLocalDateTime,
  formatLocalTime,
  formatLongDate,
  formatRelative,
  formatZonedDateTime,
} from '../utils/datetime.ts'
import { formatDuration } from '../utils/duration.ts'
import { formatMoney } from '../utils/money.ts'
import { formatNumber } from '../utils/number.ts'
import { formatPercent } from '../utils/percent.ts'

type DateInput = Parameters<typeof formatDateTime>[0]

const timeZoneOf = (me: SiteUserResource) => me.timezone ?? undefined
const regionalFormatOf = (me: SiteUserResource) => me.regionalFormat ?? undefined

// useCachedProfile reads one field of the profile in the cache and re-renders when it changes. It
// subscribes to the cache, not to the query: a query observer that leaves while the profile is on
// its way cancels that request (it is the last observer and the request took the abort signal),
// and the guard awaiting it fails the route. StrictMode leaves and comes back on every mount in
// development, so the readers at the root did it on every page load. `pick` returns a primitive,
// so a change elsewhere in the cache re-renders nothing. Only the profile's own events are listened
// to: every query's events reach a cache subscriber, and the pages hold many readers.
function useCachedProfile(pick: (me: SiteUserResource) => string | undefined): string | undefined {
  const queryClient = useQueryClient()
  // The key carries the client's base URL, set once the app starts: hashed here, not at import.
  const profileHash = hashKey(getSiteUserGetMeQueryKey())
  const subscribe = useCallback(
    (onChange: () => void) =>
      queryClient.getQueryCache().subscribe((event) => {
        if (event.query.queryHash === profileHash) {
          onChange()
        }
      }),
    [queryClient, profileHash],
  )
  const read = () => {
    const me = queryClient.getQueryCache().get<SiteUserResource>(profileHash)?.state.data
    return me === undefined ? undefined : pick(me)
  }
  return useSyncExternalStore(subscribe, read)
}

// useTimeZone is the User time zone (ADR 0068), or undefined for the browser's. It reads the
// profile from the cache and never fetches it: a signed-in page's guard has loaded it, and where
// there is none (a public page, the Staff console) or the User chose no zone, the browser's zone
// holds. A saved zone re-renders every caller through the cache.
export function useTimeZone(): string | undefined {
  return useCachedProfile(timeZoneOf)
}

// useRegionalFormat is the User's Regional format (#1010): the locale, with its region, their
// dates, times and numbers are written in, or undefined while they chose none. Read from the
// cache like the time zone, so a public page and the Staff console never have one.
export function useRegionalFormat(): string | undefined {
  return useCachedProfile(regionalFormatOf)
}

// useLocale is the locale a signed-in page writes dates, times and numbers in: the User's
// Regional format, or the Instance's language until they choose one. The UI's own language is
// the Instance's either way.
function useLocale(): string {
  return useRegionalFormat() ?? resolveLocale()
}

// useFormat formats everything a signed-in page shows in the User's Regional format and time
// zone: the one path for a date, a time, a number, a percentage, a money amount and a duration.
export function useFormat() {
  const timeZone = useTimeZone()
  const locale = useLocale()

  return {
    locale,
    formatDateTime: (value: DateInput) => formatDateTime(value, locale, timeZone),
    formatZonedDateTime: (value: DateInput) => formatZonedDateTime(value, locale, timeZone),
    formatDate: (value: DateInput) => formatDate(value, locale, timeZone),
    formatLongDate: (value: DateInput) => formatLongDate(value, locale),
    formatRelative: (value: DateInput) => formatRelative(value, locale),
    formatDay: (day: string) => formatDay(day, locale),
    formatLocalDateTime: (value: string) => formatLocalDateTime(value, locale),
    formatLocalTime: (value: string, endOfDay?: boolean) =>
      formatLocalTime(value, locale, endOfDay),
    formatNumber: (value: number) => formatNumber(value, locale),
    formatPercent: (rate: number) => formatPercent(rate, locale),
    // A rate over nothing is undefined (null): shown as a dash, never as 0%.
    formatRate: (rate: number | null) => (rate === null ? '-' : formatPercent(rate, locale)),
    formatMoney: (amount: string | number, currency: string) =>
      formatMoney(amount, currency, locale),
    formatDuration: (totalSeconds: number) => formatDuration(totalSeconds, locale),
    formatChange: (current: number, previous: number) => formatChange(current, previous, locale),
    formatPointChange: (current: number, previous: number) =>
      formatPointChange(current, previous, locale),
  }
}
