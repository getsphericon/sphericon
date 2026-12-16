import { uniq } from 'es-toolkit'

import { zStepName } from '../../generated/site/zod.gen.ts'
import { mergeTag } from '../../utils/mergeTags.ts'
import { allSteps, forkPaths, stepsBefore } from './definition.ts'
import type { FlowPath, FlowStep } from './definition.ts'

// What an Enrollment keeps for its later Steps, under the names of the Steps that received it: the
// Event a Wait for event arrived on, read as `awaited.<name>` (ADR 0136), and the response an HTTP
// step got, read as `http.<name>` (ADR 0161), in content and in a Condition. Where nothing is kept,
// on a path that never passed the Step, it renders nothing and a test of it fails, so the editor
// offers only a name that can come before a Step and warns of one not every path before it passes.
// The warning refuses nothing.

// The prefixes later Steps read what a Step kept under: a Wait for event's and an HTTP step's.
type KeptKind = 'awaited' | 'http'

// keptRef is what a Step keeps for later Steps, as they read it (`awaited.<name>`, `http.<name>`);
// null for a Step that keeps nothing, a Wait for event on an open or click among them (ADR 0136),
// and for a name not of the form the contract takes, which no later Step can read.
function keptRef(step: FlowStep): string | null {
  let kept: { kind: KeptKind; name: string }
  if (step.kind === 'wait_for_event' && step.draft.form === 'event') {
    kept = { kind: 'awaited', name: step.draft.name }
  } else if (step.kind === 'http') {
    kept = { kind: 'http', name: step.draft.name }
  } else {
    return null
  }
  return zStepName.safeParse(kept.name).success ? `${kept.kind}.${kept.name}` : null
}

// keptBefore are the names under the prefix that an Enrollment may have passed a Step keeping when
// it reaches the Step of the id (stepsBefore), in the canvas's order.
function keptBefore(root: FlowPath, id: string, kind: KeptKind): string[] {
  return stepsBefore(root, id).flatMap((step) => {
    const ref = keptRef(step)
    return ref?.startsWith(`${kind}.`) ? [ref.slice(kind.length + 1)] : []
  })
}

// awaitedBefore are the names of the Wait for events an Enrollment may have passed when it reaches
// the Step of the id, in the canvas's order: the ones its merge tags and its Conditions may read.
export function awaitedBefore(root: FlowPath, id: string): string[] {
  return keptBefore(root, id, 'awaited')
}

// httpBefore are the names of the HTTP steps an Enrollment may have passed when it reaches the Step
// of the id, in the canvas's order: the ones its merge tags and a Branch's Conditions may read.
export function httpBefore(root: FlowPath, id: string): string[] {
  return keptBefore(root, id, 'http')
}

// What closes a Liquid output or tag, by its opening.
const CLOSING: Readonly<Record<string, string>> = { '{{': '}}', '{%': '%}' }

// liquidTexts are the texts of a text's Liquid outputs and tags, `{{ … }}` and `{% … %}`, where a
// merge tag lives. It finds each closing with indexOf rather than a lazy regexp, which rescans the
// rest of the text from every opening left unclosed (quadratic in the text being typed); a closing
// that is not there is looked for once.
function liquidTexts(text: string): string[] {
  const texts: string[] = []
  const unclosed = new Set<string>()
  const openings = /\{[{%]/g
  for (let opening = openings.exec(text); opening !== null; opening = openings.exec(text)) {
    const close = CLOSING[opening[0]] ?? ''
    const start = opening.index + 2
    const end = unclosed.has(close) ? -1 : text.indexOf(close, start)
    if (end === -1) {
      unclosed.add(close)
      openings.lastIndex = opening.index + 1
    } else {
      texts.push(text.slice(start, end))
      openings.lastIndex = end + 2
    }
  }
  return texts
}
// `awaited.<word>` or `http.<word>` within it, not as a part of a longer path: a word that is a name
// of the form the contract takes (zStepName) is a name read.
const KEPT = /(?<![\w.])(awaited|http)\.(\w+)/g

// refsInText are what a text's Liquid reads as `awaited.<name>` or `http.<name>`.
function refsInText(text: string): string[] {
  return liquidTexts(text).flatMap((liquid) =>
    [...liquid.matchAll(KEPT)]
      .filter((match) => zStepName.safeParse(match[2] ?? '').success)
      .map((match) => `${match[1] ?? ''}.${match[2] ?? ''}`),
  )
}

// textsOf are the strings of a draft at any depth, its email document's texts and links included.
// A variable of the document (ADR 0218) is the Liquid output it is written into the email as.
function textsOf(value: unknown): string[] {
  if (typeof value === 'string') {
    return [value]
  }
  if (typeof value !== 'object' || value === null) {
    return []
  }
  const variable = variableName(value)
  if (variable !== null) {
    return [mergeTag(variable)]
  }
  return Object.values(value).flatMap((item) => textsOf(item))
}

// variableName is the name of an email document's variable, `{ type: 'variable', props: { name } }`;
// null for any other value.
function variableName(value: object): string | null {
  if (Reflect.get(value, 'type') !== 'variable') {
    return null
  }
  const props: unknown = Reflect.get(value, 'props')
  const name: unknown =
    typeof props === 'object' && props !== null ? Reflect.get(props, 'name') : null
  return typeof name === 'string' ? name : null
}

// refsInCondition are what a Condition (complete or still being typed) tests a property of, at any
// depth: an awaited Event or an HTTP step's response. Each such test holds its source
// `{ kind: 'awaited' | 'http', name }`, at whatever depth of the draft.
function refsInCondition(value: unknown): string[] {
  if (Array.isArray(value)) {
    return value.flatMap((item) => refsInCondition(item))
  }
  if (typeof value !== 'object' || value === null) {
    return []
  }
  const kind: unknown = Reflect.get(value, 'kind')
  const name: unknown = Reflect.get(value, 'name')
  if ((kind === 'awaited' || kind === 'http') && typeof name === 'string') {
    return [`${kind}.${name}`]
  }
  return Object.values(value).flatMap((item) => refsInCondition(item))
}

// A Set field copying a property of an awaited Event or an HTTP step's response reads it.
function setFieldRefs({
  write,
  source,
}: Extract<FlowStep, { kind: 'set_field' }>['draft']): string[] {
  return write === 'property' && source.kind !== 'trigger' ? [`${source.kind}.${source.name}`] : []
}

// refsUsed are what a Step reads of what earlier Steps kept: in the content a send or HTTP step
// renders, in a Branch path's Condition and in a Wait for event's own, each once, in the order it
// first appears.
function refsUsed(step: FlowStep): string[] {
  let names: string[]
  switch (step.kind) {
    case 'email':
    case 'telegram':
    case 'sms':
    case 'http':
      // Every text the draft holds is content its Step renders, the merge tags in it included. Each
      // is read on its own: a tag still being typed in one ends there, not at a brace of the
      // email's document around it.
      names = textsOf(step.draft).flatMap((text) => refsInText(text))
      break
    case 'branch':
      names = step.paths.flatMap((path) => refsInCondition(path.condition))
      break
    case 'wait_for_event':
      // Only the Event form saves its Condition.
      names = step.draft.form === 'event' ? refsInCondition(step.draft.condition) : []
      break
    case 'notify':
      names = refsInText(step.draft.text)
      break
    case 'set_field':
      names = setFieldRefs(step.draft)
      break
    case 'wait':
    case 'wait_until':
    case 'enroll':
    case 'record_opt_out':
    case 'apply_tag':
    case 'remove_tag':
    case 'split':
    case 'end':
    case 'kept':
      names = []
      break
  }
  return uniq(names)
}

// Where the walk of a path stands: it found the Step, with what every path to it keeps, or it left
// the path with what every path through it keeps, none (null) when every way through it ends.
type Walk = { found: Set<string> } | { out: Set<string> | null }

// passed walks the path for the Step of the id, `sure` being what every path into it keeps. What a
// fork keeps is kept in each of its paths; after the fork, it is kept when every path that goes on
// past it kept it.
function passed(path: FlowPath, id: string, sure: Set<string>): Walk {
  let sofar = sure
  for (const step of path.steps) {
    if (step.id === id) {
      return { found: sofar }
    }
    if (step.kind === 'end') {
      return { out: null }
    }
    const name = keptRef(step)
    const inside = name === null ? sofar : new Set([...sofar, name])
    const outs: Set<string>[] = []
    for (const nested of forkPaths(step)) {
      const walk = passed(nested, id, inside)
      if ('found' in walk) {
        return walk
      }
      if (walk.out !== null) {
        outs.push(walk.out)
      }
    }
    // A Step that is no fork, or a fork every path of which ends, leaves what was passed into it.
    const [first] = outs
    sofar =
      first === undefined
        ? inside
        : new Set([...first].filter((one) => outs.every((out) => out.has(one))))
  }
  return { out: sofar }
}

// keptWarnings are, by Step id, what a Step reads that not every path before it keeps
// (`awaited.<name>`, `http.<name>`): on a path that skips the Step keeping it, the Step renders it
// empty and a test of it fails. A Step with nothing to warn of is not listed.
export function keptWarnings(root: FlowPath): Map<string, string[]> {
  const warnings = new Map<string, string[]>()
  for (const step of allSteps(root)) {
    const used = refsUsed(step)
    if (used.length > 0) {
      const walk = passed(root, step.id, new Set())
      const sure = 'found' in walk ? walk.found : new Set<string>()
      const missing = used.filter((name) => !sure.has(name))
      if (missing.length > 0) {
        warnings.set(step.id, missing)
      }
    }
  }
  return warnings
}
