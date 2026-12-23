import type links from '../../internal/kernel/docslinks/links.json' with { type: 'json' }
import { i18n } from '../i18n.ts'

// The project's site: every Docs link is a path on it (ADR 0259).
const BASE = 'https://getsphericon.com'

// A Docs link's id in the registry the Go side and the documentation site read too.
export type DocsLinkId = keyof typeof links

// docsLink is the address of a registered Docs link in the Instance's language, from the `docs`
// namespace of i18next. A caller never appends a path: a new page is a new entry of links.json, so
// the site keeps it answering.
export function docsLink(id: DocsLinkId): string {
  const path = i18n.t(($) => $[id], { ns: 'docs' })
  return BASE + path
}
