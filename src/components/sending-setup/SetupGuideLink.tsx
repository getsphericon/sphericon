import { Anchor } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { getSiteConnectionsCatalogQueryOptions } from '../../generated/site-orval/site-connections/site-connections.ts'
import { catalogEntry } from '../../utils/catalogEntry.ts'

// The guide to a Provider's setup, beside the fields it explains.
export function SetupGuideLink({
  workspaceId,
  providerId,
}: {
  workspaceId: string
  providerId: string
}) {
  const { t } = useTranslation()
  const catalog = useQuery(getSiteConnectionsCatalogQueryOptions(workspaceId))
  const entry = catalogEntry(catalog.data, providerId)
  const href = entry?.documentationUrl
  return href ? (
    <Anchor href={href} target="_blank" rel="noreferrer" size="sm">
      {t(($) => $.settings.connections.setupGuide, { provider: entry.displayName })}
    </Anchor>
  ) : null
}
