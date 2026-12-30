import { useTranslation } from 'react-i18next'

import { SiteWarehouseFeedInterval } from '../../../../generated/site-orval/models.ts'

export function useIntervalLabels(): Record<SiteWarehouseFeedInterval, string> {
  const { t } = useTranslation()
  const hours = (count: number) => t(($) => $.settings.warehouseFeed.everyHours, { count })
  return {
    '30m': t(($) => $.settings.warehouseFeed.every30Minutes),
    '1h': hours(1),
    '3h': hours(3),
    '6h': hours(6),
    '12h': hours(12),
    '24h': hours(24),
  }
}

export function useIntervalOptions() {
  const labels = useIntervalLabels()
  return Object.values(SiteWarehouseFeedInterval).map((value) => ({ value, label: labels[value] }))
}
