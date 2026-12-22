// TypeSpec's OpenAPI emitter writes no `webhooks` object, so an SDK would have no types for what a
// Webhook endpoint receives (ADR 0345). This adds one entry per member of the WebhookEvent union:
// named by the member's event type (a customer's own action, which has none, is `customer`),
// posting the member as its body. It runs on the emitted document, after oxfmt, and rewrites it.
import { readFileSync, writeFileSync } from 'node:fs'

interface Schema {
  $ref?: string
  enum?: string[]
  oneOf?: Schema[]
  properties?: Record<string, Schema>
}

const path = new URL('../../openapi/external.openapi.json', import.meta.url)
interface Contract {
  webhooks?: Record<string, unknown>
  components: { schemas: Record<string, Schema> }
}

const contract: Contract = JSON.parse(readFileSync(path, 'utf8'))
const schemas = contract.components.schemas
const members = schemas.WebhookEvent?.oneOf
if (!members?.length) {
  throw new Error('WebhookEvent must be a union of the event models')
}

const webhooks: Record<string, unknown> = {}
for (const member of members) {
  const ref = member.$ref ?? ''
  const types = schemas[ref.split('/').at(-1) ?? '']?.properties?.type?.enum
  const [only] = types ?? []
  const name = types?.length === 1 && only ? only : 'customer'
  if (name in webhooks) {
    throw new Error(`two WebhookEvent members are named ${name}`)
  }
  webhooks[name] = {
    post: {
      operationId: `receive-${name.replaceAll(/[._]/g, '-')}`,
      summary: `Receive ${name}`,
      description: `A delivery of the event type \`${name}\` to a Webhook endpoint. Answer any 2xx status to acknowledge it.`,
      requestBody: {
        required: true,
        content: { 'application/json': { schema: { $ref: ref } } },
      },
      responses: { '2XX': { description: 'The delivery is acknowledged.' } },
    },
  }
}

const { webhooks: _previous, ...rest } = contract
const at = Object.keys(rest).indexOf('paths') + 1
const keys: [string, unknown][] = Object.entries(rest)
keys.splice(at, 0, ['webhooks', webhooks])
writeFileSync(path, `${JSON.stringify(Object.fromEntries(keys), null, 2)}\n`)
