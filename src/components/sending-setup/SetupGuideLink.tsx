import { Anchor } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { SiteProviderCatalogEntry } from '../../generated/site-orval/models.ts'

// The guide to a Provider's setup, beside the fields it explains.
export function SetupGuideLink({ provider }: { provider: SiteProviderCatalogEntry }) {
  const { t } = useTranslation()
  const href = provider.documentationUrl
  return href ? (
    <Anchor href={href} target="_blank" rel="noreferrer" size="sm">
      {t(($) => $.settings.connections.setupGuide, { provider: provider.displayName })}
    </Anchor>
  ) : null
}
