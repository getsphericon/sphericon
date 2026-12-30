import { Badge } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { ServiceUse } from '../../../generated/site-orval/models.ts'

// What a service does here, as labels: in the list of the services in use and in the catalog.
export function ServiceUseBadges({ uses }: { uses: ServiceUse[] }) {
  const { t } = useTranslation()
  return uses.map((use) => (
    <Badge key={use} variant="light" color="gray">
      {t(($) => $.settings.outsideServices.uses[use])}
    </Badge>
  ))
}
