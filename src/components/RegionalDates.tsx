import { DatesProvider } from '@mantine/dates'
import { keepPreviousData, queryOptions, useQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'

import { useFormat } from '../hooks/useFormat.ts'
import { dayjsLocaleName, firstDayOfWeek, loadDayjsLocale } from '../utils/dayjsLocale.ts'

// The locale data of dayjs for a Regional format, loaded once: it answers the locale's name.
function dayjsLocaleOptions(name: string) {
  return queryOptions({
    queryKey: ['dayjs-locale', name],
    queryFn: async () => {
      await loadDayjsLocale(name)
      return name
    },
    staleTime: Infinity,
  })
}

// RegionalDates makes the date inputs below it (the pickers) read and write dates in the User's
// Regional format (#1010): their month names, the order of the parts a typed date is read in and
// the day the week starts on. The locale data is loaded when the format is first used, and until
// it is there the pickers keep the locale they had (English at first), so an input never waits on
// it.
export function RegionalDates({ children }: { children: ReactNode }) {
  // With no Regional format the Instance's language stands in (ADR 0096), as useFormat has it. On
  // an English Instance the pickers then keep their own defaults.
  const { locale } = useFormat()
  const regionalFormat = locale === 'en' ? undefined : locale
  const name = dayjsLocaleName(regionalFormat)
  const { data: loaded = 'en' } = useQuery({
    ...dayjsLocaleOptions(name),
    placeholderData: keepPreviousData,
  })

  const firstDay = firstDayOfWeek(regionalFormat)

  return (
    <DatesProvider
      settings={{ locale: loaded, ...(firstDay === undefined ? {} : { firstDayOfWeek: firstDay }) }}
    >
      {children}
    </DatesProvider>
  )
}
