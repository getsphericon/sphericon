import type docs from '../../internal/kernel/docslinks/links.json'
import type Core from '../../types/resources.js'
import type edition from './locales/en/edition.json'

declare module 'i18next' {
  interface CustomTypeOptions {
    enableSelector: 'optimize'
    defaultNS: 'translation'
    resources: Core & { docs: typeof docs; edition: typeof edition }
  }
}
