import { readFileSync, writeFileSync } from 'node:fs'

interface Schema {
  type?: string
  $ref?: string
  anyOf?: Schema[]
  oneOf?: Schema[]
  properties?: Record<string, Schema>
}

interface Variant extends Schema {
  'x-system-event': {
    filterKeys: string[]
    filterChannels?: { key: string; channels: string[] }[]
  }
}

interface Contract {
  components: {
    schemas: Record<
      string,
      Variant & {
        discriminator?: { mapping: Record<string, string> }
      }
    >
  }
}

const root = new URL('../../', import.meta.url)
const contract: Contract = JSON.parse(
  readFileSync(new URL('openapi/site.openapi.json', root), 'utf8'),
)
const schemas = contract.components.schemas
const variants = schemas.SystemHistoryEvent?.discriminator?.mapping
const schemaName = (ref: string) => ref.split('/').at(-1) ?? ''
if (!variants) {
  throw new Error('SystemHistoryEvent must declare a discriminator mapping')
}
function filterKind(field: Schema | undefined): string {
  const shape = field?.$ref ? schemas[schemaName(field.$ref)] : field
  if (shape?.type) {
    return shape.type
  }
  const alternatives = [...(shape?.anyOf ?? []), ...(shape?.oneOf ?? [])]
  return alternatives.length > 0
    ? [...new Set(alternatives.map((alternative) => filterKind(alternative)))].toSorted().join('|')
    : 'json'
}

const catalogue = Object.fromEntries(
  Object.entries(variants).map(([action, ref]) => {
    const variant = schemas[schemaName(ref)]
    const policy = variant?.['x-system-event']
    if (!policy) {
      throw new Error(`System event ${action} needs a policy`)
    }
    const properties = variant.properties?.properties
    const propertySchema = [properties, ...(properties?.anyOf ?? [])].find((p) => p?.$ref)?.$ref
    const fields = propertySchema ? schemas[schemaName(propertySchema)]?.properties : undefined
    const filterKinds = Object.fromEntries(
      policy.filterKeys.map((key) => {
        return [key, filterKind(fields?.[key])]
      }),
    )
    const { filterChannels, ...rest } = policy
    const restrictions = filterChannels
      ? Object.fromEntries(filterChannels.map(({ key, channels }) => [key, channels]))
      : undefined
    return [action, { ...rest, filterKinds, filterChannels: restrictions }]
  }),
)
writeFileSync(
  new URL('src/generated/systemEvents.ts', root),
  [
    '// Code generated from the System event TypeSpec contract. DO NOT EDIT.',
    "import type { SystemEventAction } from './site-orval/models.ts'",
    '',
    `export const systemEventCatalogue = ${JSON.stringify(catalogue, null, 2)} as const satisfies Record<SystemEventAction, object>`,
    '',
  ].join('\n'),
)
