import { isPlainObject } from 'es-toolkit'
import { toPath } from 'es-toolkit/compat'

import { getProblemFieldErrors } from '../../utils/apiErrors.ts'
import { TRIGGER_NODE_ID } from './flowLayout.ts'

// A refused Save places each error the server lists by field (the problem's `errors`) on the node it
// is about, by the field's location in the body the Save sent: `trigger…` is the Trigger's, and a
// location in `steps` the deepest Step on its way (`steps.steps[1]`,
// `steps.steps[0].paths[1].steps[2]`, `steps.steps[1].until.localTime`), found by the id the Step
// was sent with. What lies below the node's own location is the field of the node's panel form the
// message is about (`until.localTime` is the form's `localTime`), which shows it under its input; a
// message about the node as a whole, or about a part of it no form holds, is the node's alert.

interface Place {
  node: string
  // The type of the Step, or the kind of the Trigger.
  kind: string
  // The location below the node's own, as the body names it.
  within: string[]
}

// Where a location in the sent body lies: its node, with the part below it.
function placeOf(sent: unknown, location: string): Place | null {
  const keys = toPath(location)
  if (keys[0] === 'trigger') {
    const kind = isPlainObject(sent) && isPlainObject(sent.trigger) ? sent.trigger.kind : undefined
    return { node: TRIGGER_NODE_ID, kind: String(kind), within: keys.slice(1) }
  }
  let node: unknown = sent
  let found: Place | null = null
  for (const [i, key] of keys.entries()) {
    node = isPlainObject(node) || Array.isArray(node) ? Reflect.get(node, key) : undefined
    if (isPlainObject(node) && typeof node.id === 'string' && 'type' in node) {
      found = { node: node.id, kind: String(node.type), within: keys.slice(i + 1) }
    }
  }
  return found
}

// What a node's body holds under a name of its own that its panel form's draft holds as the part
// below it (definition.ts): a Wait until's moment under `until`, a Set field's write under `value`
// and what a Wait for event awaits under `awaits`.
const HELD_UNDER: Partial<Record<string, string>> = {
  wait_until: 'until',
  set_field: 'value',
  wait_for_event: 'awaits',
}

// The parts of a draft the body names otherwise: a moment's offset is the form's days and its
// sign, a Set field's write is its kind, and a Wait for event's message is its Step.
const DRAFT_NAMES: Partial<Record<string, Record<string, string>>> = {
  date: { offsetDays: 'days' },
  wait_until: { offsetDays: 'days' },
  set_field: { kind: 'write', value: 'literal', subject: 'source' },
  wait_for_event: { step: 'messageStep' },
}

// formNameOf is the name of the field of the node's panel form that a place below the node is about,
// or '' when no form holds it: nothing below the node, or an Event Trigger, whose controls are no
// form's.
function formNameOf({ kind, within }: Place): string {
  const held = HELD_UNDER[kind]
  const [head, ...rest] = held !== undefined && within[0] === held ? within.slice(1) : within
  if (head === undefined || kind === 'event') {
    return ''
  }
  let name = DRAFT_NAMES[kind]?.[head] ?? head
  for (const part of rest) {
    name += /^\d+$/.test(part) ? `[${part}]` : `.${part}`
  }
  return name
}

// A refused Save as one node shows it: the refusal, the server's first message about the node as a
// whole (null when it has none), and the messages about the fields of its panel's form by the form's
// field names.
export interface NodeRefusal {
  error: unknown
  message: string | null
  fields: Record<string, string[]>
}

// refusedNodes is each node a refused Save's errors are about, in the order the server listed them;
// null when the refusal lists none, or one no node holds (the name's), which the page then shows as
// it shows any refusal.
export function refusedNodes(error: unknown, sent: unknown): Map<string, NodeRefusal> | null {
  const errors = Object.entries(getProblemFieldErrors(error) ?? {})
  const placed = new Map<string, NodeRefusal>()
  for (const [location, messages] of errors) {
    const place = placeOf(sent, location)
    if (place === null || messages.length === 0) {
      return null
    }
    const refusal = placed.get(place.node) ?? { error, message: null, fields: {} }
    const name = formNameOf(place)
    if (name === '') {
      refusal.message ??= messages[0] ?? null
    } else {
      refusal.fields[name] = [...(refusal.fields[name] ?? []), ...messages]
    }
    placed.set(place.node, refusal)
  }
  return placed.size === 0 ? null : placed
}

// The message a node's refusal says of the node on the canvas: its own, else the first of its
// fields'; null for a node not refused.
export function refusalMessage(refusal: NodeRefusal | undefined): string | null {
  return refusal?.message ?? Object.values(refusal?.fields ?? {})[0]?.[0] ?? null
}

// The messages of a node's refusal about the fields of its panel's form.
export function refusalFields(refusal: NodeRefusal | undefined): Record<string, string[]> {
  return refusal?.fields ?? {}
}
