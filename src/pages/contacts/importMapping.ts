import type { TFunction } from 'i18next'

import {
  ContactImportAttribute as zContactImportAttribute,
  ContactImportKey as zContactImportKey,
} from '../../generated/site-orval/forms.ts'
import type {
  ContactImportAttribute,
  ContactImportColumnInput,
  ContactImportKey,
  ContactImportMappingInput,
  ContactImportRefusalColumnInput,
  ContactImportRefusalValueInput,
  CustomFieldType,
} from '../../generated/site-orval/models.ts'
import { consent, emailVerified, engagementTracking, refusal, time } from './importFacts.ts'

// What a column of a CSV import writes, as the value of its type control: `ignore`, `tags`,
// `key:<key>`, `attribute:<attribute>`, `customField:<key>`, `newCustomField`, or a fact kind of
// importFacts.ts (`refusal`, `consent`, `engagementTracking`, `time`), or `emailVerified` (ADR 0138). Mantine's Select
// takes strings, so the control shows a column as its target and makes a column of the target
// chosen; the form holds the column as the contract writes it (ADR 0206).
export type Target = string

// A Custom field a column may write: its key and its type.
export interface FieldOption {
  key: string
  type: CustomFieldType
}

export const ignore: Target = 'ignore'
export const tags: Target = 'tags'
export const newCustomField: Target = 'newCustomField'

// A refusal choice can be blank while editing. The API requires an explicit choice on save.
type DraftRefusalColumn = Omit<ContactImportRefusalColumnInput, 'values'> & {
  values: (Omit<ContactImportRefusalValueInput, 'refusal'> & {
    refusal: ContactImportRefusalValueInput['refusal'] | null
  })[]
}
export type MappingColumn =
  | Exclude<ContactImportColumnInput, { kind: 'refusal' }>
  | DraftRefusalColumn
export type MappingDraft = Omit<ContactImportMappingInput, 'columns'> & { columns: MappingColumn[] }

// The values a mapping form's fields are typed by (withForm); a page's form starts from the
// import's mapping as read.
export const blankMapping: MappingDraft = {
  columns: [],
  decimalSeparator: 'point',
  defaultCountry: null,
  tag: '',
  onlyAddNew: false,
  asNewSignUps: false,
  emailVerified: null,
}

// The value a column of refusals starts with, and one added to it.
export const blankRefusalValue: ContactImportRefusalValueInput = {
  value: '',
  refusal: 'unsubscribeEverything',
  topicId: null,
}

// The new Custom field proposed for a column: its header as the label, the header in lower case
// with every run of other characters than letters and digits an underscore as the key, and text.
// An underscore is such a character too, so no two are left side by side to trim.
function newFieldFor(header: string): { key: string; label: string; type: CustomFieldType } {
  const label = header.trim()
  const key = label
    .toLowerCase()
    .replaceAll(/[^\p{L}\p{N}]+/gu, '_')
    .replaceAll(/^_|_$/g, '')
  return { key, label, type: 'string' }
}

// The targets a column may write, in the control's order: the alias keys, the core attributes,
// then the Workspace's Custom fields by key, each with what it names.
export function targets(fields: readonly FieldOption[]): {
  keys: { value: Target; key: ContactImportKey }[]
  attributes: { value: Target; attribute: ContactImportAttribute }[]
  customFields: { value: Target; key: string }[]
} {
  return {
    keys: zContactImportKey.options.map((key) => ({ value: `key:${key}`, key })),
    attributes: zContactImportAttribute.options.map((attribute) => ({
      value: `attribute:${attribute}`,
      attribute,
    })),
    customFields: fields.map((field) => ({ value: `customField:${field.key}`, key: field.key })),
  }
}

// The target a column writes, as its type control shows it.
export function targetOf(column: MappingColumn): Target {
  if (column.kind === 'key') {
    return `key:${column.key}`
  }
  if (column.kind === 'attribute') {
    return `attribute:${column.attribute}`
  }
  return column.kind === 'customField' ? `customField:${column.key}` : column.kind
}

// The column a type control makes of the target chosen for the column of header, in place of
// column: a fact kind starts with its settings blank, a new Custom field with the one proposed from
// the header, and a column that writes a date keeps the format the column had. Fields of the column
// the target leaves are dropped with it.
export function columnFor(target: Target, header: string, column: MappingColumn): MappingColumn {
  const dateFormat = 'dateFormat' in column ? column.dateFormat : null
  const at = target.indexOf(':')
  const name = target.slice(at + 1)
  switch (at < 0 ? target : target.slice(0, at)) {
    case 'key':
      return { kind: 'key', key: zContactImportKey.parse(name) }
    case 'attribute':
      return { kind: 'attribute', attribute: zContactImportAttribute.parse(name), dateFormat }
    case 'customField':
      return { kind: 'customField', key: name, dateFormat }
    case newCustomField:
      return { kind: 'newCustomField', ...newFieldFor(header), dateFormat }
    case tags:
      return { kind: 'tags' }
    case refusal:
      return {
        kind: 'refusal',
        channel: 'email',
        values: [blankRefusalValue],
      }
    case consent:
      return {
        kind: 'consent',
        channel: 'email',
        values: [],
        evidence: {
          wording: '',
          wordingColumn: null,
          source: '',
          sourceColumn: null,
          brand: '',
          brandColumn: null,
        },
      }
    case engagementTracking:
      return { kind: 'engagementTracking', channel: 'email', granted: [], denied: [] }
    case emailVerified:
      return { kind: 'emailVerified', values: [] }
    case time:
      return { kind: 'time', of: null, dateFormat }
    default:
      return { kind: 'ignore' }
  }
}

// Whether a column writes a date, which needs its format: the birthday, a time column, or a
// datetime Custom field, new or the Workspace's. Any other column's format is not read by the
// server (ADR 0206), and its control is not shown.
export function writesDate(column: MappingColumn, fields: readonly FieldOption[]) {
  if (column.kind === 'attribute') {
    return column.attribute === 'birthday'
  }
  if (column.kind === 'newCustomField') {
    return column.type === 'datetime'
  }
  if (column.kind === 'customField') {
    return fields.some((field) => field.key === column.key && field.type === 'datetime')
  }
  return column.kind === 'time'
}

// The position of the column of email addresses, -1 without one: what the answer for the file is
// about.
export function addressColumn(columns: readonly MappingColumn[]) {
  return columns.findIndex((column) => column.kind === 'key' && column.key === 'email')
}

// Whether the file asks for one answer about its addresses (ADR 0428): it has a column of them and
// none that says which are verified.
export function asksWhetherVerified(columns: readonly MappingColumn[]) {
  return addressColumn(columns) >= 0 && !columns.some((column) => column.kind === 'emailVerified')
}

// Duplicate or blank CSV headings are addressed by position in every mapping control.
export function columnHeading(t: TFunction, header: string[], at: number) {
  const raw = header[at] ?? ''
  const heading = raw || t(($) => $.contactImports.blankHeader)
  const position = t(($) => $.contactImports.columnPosition, { position: at + 1, heading })
  const name = raw && header.indexOf(raw) === header.lastIndexOf(raw) ? heading : position
  return { raw, position, name }
}
