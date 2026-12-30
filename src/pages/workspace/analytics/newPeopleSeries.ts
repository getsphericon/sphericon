import { useTranslation } from 'react-i18next'

import type { SiteNewPeoplePoint } from '../../../generated/site-orval/models.ts'

type Series = Exclude<keyof SiteNewPeoplePoint, 'from' | 'to'>

// useNewPeopleSeries is the Created via series of the New people report with their labels and
// colours, so the report and the overview's Contacts card name them alike.
export function useNewPeopleSeries(): { name: Series; label: string; color: string }[] {
  const { t } = useTranslation()
  return [
    { name: 'manual', label: t(($) => $.analytics.createdVia.manual), color: 'blue.6' },
    { name: 'api', label: t(($) => $.analytics.createdVia.api), color: 'teal.6' },
    { name: 'tracker', label: t(($) => $.analytics.createdVia.tracker), color: 'grape.6' },
    {
      name: 'eventSource',
      label: t(($) => $.analytics.createdVia.eventSource),
      color: 'cyan.6',
    },
    { name: 'dataSource', label: t(($) => $.analytics.createdVia.dataSource), color: 'pink.6' },
    { name: 'import', label: t(($) => $.analytics.createdVia.import), color: 'orange.6' },
  ]
}
