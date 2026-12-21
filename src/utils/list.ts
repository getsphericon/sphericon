import { i18n } from '../i18n.ts'
import { listFormat } from './intlFormats.ts'

// formatList writes items as one phrase in the UI language ("a, b and c"; "a, b or c" for
// 'disjunction'). A list inside a catalog string is `{{items, list}}` instead: i18next's built-in
// formatter, which does the same. This is for a list that is not part of a catalog string (a table
// cell, a filter chip, a line built from parts).
export function formatList(items: string[], type: 'conjunction' | 'disjunction' = 'conjunction') {
  return listFormat(i18n.language, { type }).format(items)
}
