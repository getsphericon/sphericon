import { List } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { SiteAdSpendElsewhere } from '../generated/site-orval/models.ts'

// The places that hold ad spend of the same campaigns on the same days, and of which campaigns.
export function SpendPlaces({ places }: { places: SiteAdSpendElsewhere[] }) {
  const { t } = useTranslation()
  return (
    <List size="sm">
      {places.map(({ origin, accountId, campaigns, moreCampaigns }) => {
        const place = {
          origin: t(($) => $.adSpend.origins[origin]),
          account:
            accountId === null
              ? t(($) => $.adSpend.elsewhere.noAccount)
              : t(($) => $.adSpend.account, { account: accountId }),
          campaigns: campaigns.join(', '),
        }
        return (
          <List.Item key={`${origin} ${accountId ?? ''}`}>
            {moreCampaigns > 0
              ? t(($) => $.adSpend.elsewhere.placeAndMore, { ...place, n: moreCampaigns })
              : t(($) => $.adSpend.elsewhere.place, place)}
          </List.Item>
        )
      })}
    </List>
  )
}
