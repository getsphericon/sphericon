import { Alert, List, Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { SiteAdSpendElsewhere } from '../../../generated/site-orval/models.ts'

// The warning that spend of the same campaigns on the same days is held under another origin or
// another account. Both are kept and added up, so only the person knows whether it is one spend.
export function SpentElsewhere({ elsewhere }: { elsewhere: SiteAdSpendElsewhere[] }) {
  const { t } = useTranslation()
  if (elsewhere.length === 0) {
    return null
  }
  return (
    <Alert color="yellow" title={t(($) => $.adSpend.elsewhere.title)}>
      <Stack gap="xs">
        <Text size="sm">{t(($) => $.adSpend.elsewhere.description)}</Text>
        <List size="sm">
          {elsewhere.map(({ origin, accountId, campaigns, moreCampaigns }) => {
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
      </Stack>
    </Alert>
  )
}
