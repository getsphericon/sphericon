import { Anchor } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { siteConnectionsCatalogOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import { setupGuide } from './providerSetup.ts'

// The guide to a Provider's setup, beside the fields it explains.
export function SetupGuideLink({
  workspaceId,
  providerId,
}: {
  workspaceId: string
  providerId: string
}) {
  const { t } = useTranslation()
  const catalog = useQuery(siteConnectionsCatalogOptions({ path: { workspaceId } }))
  const entry = catalog.data?.find((provider) => provider.providerId === providerId)
  const href = entry && setupGuide(entry)
  return href ? (
    <Anchor href={href} target="_blank" rel="noreferrer" size="sm">
      {t(($) => $.settings.connections.setupGuide, { provider: entry.displayName })}
    </Anchor>
  ) : null
}
