import makeEvent from '../examples/make-event.json' with { type: 'json' }

export const appsCatalog = [
  {
    id: 'make',
    example: makeEvent,
  },
] as const

export function hasDocumentedApps(catalog: readonly (typeof appsCatalog)[number][] = appsCatalog) {
  return catalog.length > 0
}
