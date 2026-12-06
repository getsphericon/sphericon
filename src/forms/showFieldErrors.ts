import type { AnyFormApi } from '@tanstack/react-form'
import { omit } from 'es-toolkit'

import { getProblemFieldErrors } from '../utils/apiErrors.ts'

// A refused write's message as it lands on a field: about the field itself (`path` ''), or about a
// part of its value that no field of its own renders, at the path below the field (`user` of
// `params.user`, `[0].days` of `sendingWindows[0].days`). The field shows the first, its own
// first (shownError reads `message`).
export interface Refusal {
  path: string
  message: string
}

// showFieldErrors shows a refused write's messages under the fields they name
// (docs/standards/ui.md, "Forms and validation"): a problem's `errors` keys are the form's field
// names as they are (ADR 0206), so each message becomes the submit error of the field the form
// renders at that path, or else at the nearest path above it (`params.user` → `params`,
// `a[0].b` → `a[0]` → `a`), shown at once (touched) and dropped by that field's next change.
//
// TanStack Form's own route, a form validator's `onSubmitAsync` returning `{ fields }`, takes a
// refusal of the form's submit only: Send and a review are writes of the Broadcast's form that its
// submit does not make. It is called from the mutation's onError instead (useResourceMutation's
// `form`), and submitForm clears what it put (see there).
//
// It hands back what it could not place, for the caller's toast: the messages of paths with no
// field on screen at or above them (a message put on such a name would leave the form invalid
// without a word), or an empty object when the problem names no field. Undefined means every
// message shows under a field, and useResourceMutation's `form` then shows no toast.
export function showFieldErrors(form: AnyFormApi, error: unknown) {
  const fieldErrors = getProblemFieldErrors(error) ?? {}
  const placed: string[] = []
  const refusals = new Map<string, Refusal[]>()
  for (const [name, [message]] of Object.entries(fieldErrors)) {
    const field = renderedAt(form, name)
    if (field === undefined || message === undefined) {
      continue
    }
    placed.push(name)
    const path = name.slice(field.length).replace(/^\./, '')
    refusals.set(field, [...(refusals.get(field) ?? []), { path, message }])
  }
  for (const [name, onSubmit] of refusals) {
    form.setFieldMeta(name, (meta) => ({
      ...meta,
      isTouched: true,
      errorMap: { ...meta.errorMap, onSubmit: onSubmit.toSorted((a, b) => ownFirst(a, b)) },
    }))
  }
  const unplaced = omit(fieldErrors, placed)
  return placed.length > 0 && Object.keys(unplaced).length === 0 ? undefined : unplaced
}

// refusalsOf reads the refusals showFieldErrors put on a field from its submit error, for a field
// that shows them its own way (a generated form, each part's under its input).
export function refusalsOf(onSubmit: unknown): Refusal[] {
  return Array.isArray(onSubmit) ? onSubmit.filter((value) => isRefusal(value)) : []
}

function isRefusal(value: unknown): value is Refusal {
  return typeof value === 'object' && value !== null && 'path' in value && 'message' in value
}

function ownFirst(a: Refusal, b: Refusal) {
  return Number(a.path !== '') - Number(b.path !== '')
}

// The name of the field the form renders at the path, or at the nearest path above it.
function renderedAt(form: AnyFormApi, name: string) {
  for (let at: string | undefined = name; at !== undefined; at = parent(at)) {
    if (isRendered(form, at)) {
      return at
    }
  }
  return undefined
}

// The path one step up (`a[0].b` → `a[0]` → `a`), none above a top-level name.
function parent(name: string) {
  const up = name.replace(/(\.[^.[\]]+|\[\d+\])$/, '')
  return up === name || up === '' ? undefined : up
}

// Whether a field of the name is mounted: the form keeps the info of a field that has left.
function isRendered(form: AnyFormApi, name: string) {
  return Object.hasOwn(form.fieldInfo, name) && Boolean(form.fieldInfo[name]?.instance)
}
