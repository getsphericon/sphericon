import type { ProviderCategory, SiteProviderCatalogEntry } from '../generated/site-orval/models.ts'

export interface CatalogService {
  entry: Pick<SiteProviderCatalogEntry, 'displayName' | 'categories'>
  // The description the catalog shows, which the search reads.
  description: string
}

interface CatalogGroup<Service> {
  id: string
  title: string
  services: Service[]
}

// The groups of the catalog of the outside services (ADR 0422): each service once, under the first
// Category of its manifest, narrowed to those whose name or description holds the text typed, in any
// case. The groups go by their title, the one of the services with no Category last.
export function catalogGroups<Service extends CatalogService>(
  services: Service[],
  {
    query,
    locale,
    title,
  }: { query: string; locale: string; title: (category: ProviderCategory | undefined) => string },
): CatalogGroup<Service>[] {
  const lower = (text: string) => text.toLocaleLowerCase(locale)
  const needle = lower(query.trim())
  const groups = new Map<string, CatalogGroup<Service>>()
  for (const service of services) {
    const { displayName, categories } = service.entry
    if ([displayName, service.description].some((text) => lower(text).includes(needle))) {
      const [category] = categories
      // No Category has an empty id, so the services without one never join a Category's group.
      const id = category?.id ?? ''
      const group = groups.get(id) ?? { id, title: title(category), services: [] }
      group.services.push(service)
      groups.set(id, group)
    }
  }
  return [...groups.values()].toSorted(
    (a, b) => Number(!a.id) - Number(!b.id) || a.title.localeCompare(b.title, locale),
  )
}
