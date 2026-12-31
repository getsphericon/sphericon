import type { ServiceUse, SiteProviderCatalogEntry } from '../generated/site-orval/models.ts'
import { takesWarehouseFeed } from './catalogEntry.ts'

// What an outside service that does not send offers, by what the catalog says of its Provider:
// nothing for one the catalog no longer lists. What the Workspace uses is in the service's summary.
export function serviceUses(entry: SiteProviderCatalogEntry | undefined): ServiceUse[] {
  const source = entry?.dataSource
  const uses: [ServiceUse, boolean][] = [
    ['imports', Boolean(source?.importStreams.length)],
    ['events', Boolean(source?.receiveEvents ?? source?.subscriptionTopics.length)],
    ['adAudiences', Boolean(entry?.adAudiences)],
    ['warehouseFeed', Boolean(entry && takesWarehouseFeed(entry))],
    ['adSpend', Boolean(entry?.adSpend)],
  ]
  return uses.filter(([, does]) => does).map(([use]) => use)
}

// A guide is a service that is set up at its own side: the app holds nothing of it.
export function isGuide(entry: SiteProviderCatalogEntry) {
  return Boolean(entry.dataSource) && serviceUses(entry).length === 0
}
