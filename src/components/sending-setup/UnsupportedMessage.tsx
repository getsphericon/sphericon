import { useTranslation } from 'react-i18next'

import type { SiteProviderCatalogEntry } from '../../generated/site-orval/models.ts'

// What a Member reads of a Provider whose setup the app cannot take (ADR 0307): the reason the
// server found in its schema, worded here, or the general text when the entry names none. `short` is
// the line under its name in the picker, `long` the one on its page.
export function useUnsupportedMessage() {
  const { t } = useTranslation()
  return (
    unsupported: SiteProviderCatalogEntry['unsupported'] | undefined,
    size: 'short' | 'long',
  ) => {
    if (!unsupported) {
      return t(($) => $.settings.providerCatalog.unsupported)
    }
    const reason = t(($) => $.settings.providerCatalog.problems[unsupported.problem], {
      property: unsupported.property ?? '',
    })
    return size === 'short'
      ? t(($) => $.settings.providerCatalog.unsupportedShort, { reason })
      : t(($) => $.settings.providerCatalog.unsupportedBecause, { reason })
  }
}
