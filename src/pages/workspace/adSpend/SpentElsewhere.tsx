import { Alert, Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { SpendPlaces } from '../../../components/SpendPlaces.tsx'
import type { SiteAdSpendElsewhere } from '../../../generated/site-orval/models.ts'

// The warning that spend of the same campaigns on the same days is held under another origin or
// another account. Both are kept and added up, so only the person knows whether it is one spend. A Connection may
// replace what is given beside it, as was chosen on its page.
export function SpentElsewhere({ elsewhere }: { elsewhere: SiteAdSpendElsewhere[] }) {
  const { t } = useTranslation()
  if (elsewhere.length === 0) {
    return null
  }
  const besideConnection = elsewhere.some(({ origin }) => origin === 'connection')
  return (
    <Alert color="yellow" title={t(($) => $.adSpend.elsewhere.title)}>
      <Stack gap="xs">
        <Text size="sm">
          {besideConnection
            ? t(($) => $.adSpend.elsewhere.besideConnection)
            : t(($) => $.adSpend.elsewhere.description)}
        </Text>
        <SpendPlaces places={elsewhere} />
      </Stack>
    </Alert>
  )
}
