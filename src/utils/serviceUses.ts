import type { SiteProviderCatalogEntry } from '../generated/site-orval/models.ts'
import { takesWarehouseFeed } from './catalogEntry.ts'

export type ServiceUse = 'imports' | 'events' | 'adAudiences' | 'warehouseFeed'

// What an outside service that does not send does for the Workspace, by what the catalog says of its
// Provider: nothing for one the catalog no longer lists.
export function serviceUses(entry: SiteProviderCatalogEntry | undefined): ServiceUse[] {
  const source = entry?.dataSource
  const uses: [ServiceUse, boolean][] = [
    ['imports', Boolean(source?.importStreams.length)],
    ['events', Boolean(source?.receiveEvents ?? source?.subscriptionTopics.length)],
    ['adAudiences', Boolean(entry?.adAudiences)],
    ['warehouseFeed', Boolean(entry && takesWarehouseFeed(entry))],
  ]
  return uses.filter(([, does]) => does).map(([use]) => use)
}

// A guide is a service that is set up at its own side: the app holds nothing of it.
export function isGuide(entry: SiteProviderCatalogEntry) {
  return Boolean(entry.dataSource) && serviceUses(entry).length === 0
}
