import { isPlainObject, mapKeys } from 'es-toolkit'
import { toPath } from 'es-toolkit/compat'

import { getProblemFieldErrors } from '../../utils/apiErrors.ts'
import { draftNameOf, draftRowNameOf, isStepType } from './definition.ts'
import type { Flow, NodeKind } from './definition.ts'
import { TRIGGER_NODE_ID } from './flowLayout.ts'

// A refused Save places each error the server lists by field (the problem's `errors`) on the node
// it is about, by the field's location in the body the Save sent: `trigger…`, `exitEvents…` and
// `goalEvent…` are the Trigger's, and a location in `steps` the deepest Step on its way
// (`steps.steps[1]`, `steps.steps[0].paths[1].steps[2]`, `steps.steps[1].until.localTime`), found
// by the id the Step was sent with. What lies below the node's own location is the field of the
// node's panel the message is about (`until.localTime` is the form's `localTime`), which shows it
// at its input; a message about the node as a whole, or about a part of it no panel holds, is the
// node's alert.

interface Place {
  node: string
  kind: NodeKind
  // The location below the node's own, as the body names it.
  within: string[]
}

// Where a location in the sent body lies: its node, with the part below it. A node of the flow is
// a Step of a `steps` list, found by its type: an object of the document an email holds has an id
// and a type of its own and is no node.
function placeOf(sent: unknown, location: string): Place | null {
  const keys = toPath(location)
  const [first] = keys
  if (first === 'trigger' || first === 'exitEvents' || first === 'goalEvent') {
    const kind = isPlainObject(sent) && isPlainObject(sent.trigger) ? sent.trigger.kind : undefined
    return {
      node: TRIGGER_NODE_ID,
      kind: kind === 'date' || kind === 'segment' ? kind : 'event',
      within: first === 'trigger' ? keys.slice(1) : keys,
    }
  }
  let node: unknown = sent
  let found: Place | null = null
  for (const [i, key] of keys.entries()) {
    node = isPlainObject(node) || Array.isArray(node) ? Reflect.get(node, key) : undefined
    if (
      keys[i - 1] === 'steps' &&
      isPlainObject(node) &&
      typeof node.id === 'string' &&
      isStepType(node.type)
    ) {
      found = { node: node.id, kind: node.type, within: keys.slice(i + 1) }
    }
  }
  return found
}

// A refused Save as one node shows it: the refusal, the server's first message about the node as a
// whole (null when it has none), and the messages about the fields of its panel's form by the
// form's field names.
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
    const name = draftNameOf(place.kind, place.within)
    if (name === '') {
      refusal.message ??= messages[0] ?? null
    } else {
      refusal.fields[name] = [...(refusal.fields[name] ?? []), ...messages]
    }
    placed.set(place.node, refusal)
  }
  return placed.size === 0 ? null : placed
}

// atDraftRows is the refused nodes with their messages about an exit or awaited event at its row in
// the panel: the server counts the rows of the body, which the flow's blank ones are no part of.
export function atDraftRows(
  nodes: ReadonlyMap<string, NodeRefusal>,
  flow: Flow,
): Map<string, NodeRefusal> {
  return new Map(
    [...nodes].map(([node, refusal]) => [
      node,
      {
        ...refusal,
        fields: mapKeys(refusal.fields, (_, name) => draftRowNameOf(flow, node, name)),
      },
    ]),
  )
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

// What an edit leaves of a node's refusal: the messages about other fields. The messages the edit
// makes stale go, the changed field's, those about the parts it holds or the part of a field it is
// of, and the one about the node as a whole. An edit of the node as a whole (`null`: its paths
// changed, what it is switched to) leaves none; null is no refusal.
export function withoutRefusedField(
  refusal: NodeRefusal,
  field: string | null,
): NodeRefusal | null {
  if (field === null) {
    return null
  }
  const fields = Object.fromEntries(
    Object.entries(refusal.fields).filter(([name]) => !overlap(name, field)),
  )
  return Object.keys(fields).length === 0 ? null : { ...refusal, message: null, fields }
}

// The refusal of a node whose fields the panel could not show at an input (no field of that name is
// on screen, or none while a dialog is closed) with them as the node's own message: the first of
// them, unless the node has one.
export function withUnplaced(
  refusal: NodeRefusal,
  unplaced: Record<string, string[]>,
): NodeRefusal {
  const [first] = Object.values(unplaced).flat()
  return {
    ...refusal,
    message: refusal.message ?? first ?? null,
    fields: Object.fromEntries(
      Object.entries(refusal.fields).filter(([name]) => !Object.hasOwn(unplaced, name)),
    ),
  }
}

// Whether two names of a form's fields are one field or one holds the other (`headers` and
// `headers[0].value`).
function overlap(a: string, b: string): boolean {
  return holds(a, b) || holds(b, a)
}

function holds(name: string, part: string): boolean {
  return name === part || name.startsWith(`${part}.`) || name.startsWith(`${part}[`)
}
