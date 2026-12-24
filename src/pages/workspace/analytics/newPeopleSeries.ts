import { useTranslation } from 'react-i18next'

import type { SiteNewPeoplePoint } from '../../../generated/site-orval/models.ts'

type Source = Exclude<keyof SiteNewPeoplePoint, 'from' | 'to'>

// useNewPeopleSeries is the Contact sources of the New people series with their labels and
// colours, so the report and the overview's Contacts card name them alike.
export function useNewPeopleSeries(): { name: Source; label: string; color: string }[] {
  const { t } = useTranslation()
  return [
    { name: 'manual', label: t(($) => $.analytics.sources.manual), color: 'blue.6' },
    { name: 'api', label: t(($) => $.analytics.sources.api), color: 'teal.6' },
    { name: 'tracker', label: t(($) => $.analytics.sources.tracker), color: 'grape.6' },
    {
      name: 'eventSource',
      label: t(($) => $.analytics.sources.eventSource),
      color: 'cyan.6',
    },
    { name: 'dataSource', label: t(($) => $.analytics.sources.dataSource), color: 'pink.6' },
    { name: 'import', label: t(($) => $.analytics.sources.import), color: 'orange.6' },
  ]
}
