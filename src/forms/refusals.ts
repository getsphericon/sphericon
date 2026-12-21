import type { AnyFormApi } from '@tanstack/react-form'
import { compact } from 'es-toolkit'
import { core } from 'zod'

import { getStaffFieldErrors, getSiteError } from '../utils/apiErrors.ts'
import { shownError } from './fieldState.ts'
import { isUnionIssue, leafIssues } from './validationIssues.ts'

// A refused write's message as it lands on a field: about the field itself (`path` ''), or about a
// part of its value that no field of its own renders, at the path below the field (`user` of
// `params.user`, `[0].days` of `sendingWindows[0].days`). The field shows the first, its own
// first (shownError reads `message`).
export interface Refusal {
  path: string
  message: string
}

// Site field names already match the form (ADR 0206). Only a child of a compound control needs
// adapting, and an error without a mounted field needs a visible fallback.
export function placeRefusals(form: AnyFormApi, error: unknown) {
  const site = getSiteError(error)
  const { fields, unplaced } = placeFieldErrors(
    form,
    site?.fields ?? getStaffFieldErrors(error) ?? {},
  )
  const unmatched = Object.values(unplaced ?? {}).flat()
  const summary = site?.form
  return {
    fields,
    form: summary,
    unplaced: summary === undefined ? unplaced : (unplaced ?? {}),
    unplacedMessage:
      unmatched.length === 0 ? undefined : compact([summary, ...unmatched]).join('\n'),
  }
}

// The Automation panels can also pass messages already keyed by their own field names.
export function placeFieldErrors(form: AnyFormApi, fieldErrors: Record<string, string | string[]>) {
  const unplaced: Record<string, string[]> = {}
  const refusals = new Map<string, Refusal[]>()
  for (const [name, error] of Object.entries(fieldErrors)) {
    const messages = typeof error === 'string' ? [error] : error
    const [message] = messages
    const field = renderedAt(form, name)
    if (field === undefined || message === undefined) {
      unplaced[name] = messages
      continue
    }
    const path = pathUnder(name, field) ?? ''
    refusals.set(field, [...(refusals.get(field) ?? []), { path, message }])
  }
  const fields = Object.fromEntries(
    [...refusals].map(([name, list]) => {
      const first = list[0]
      return [
        name,
        list.length === 1 && first?.path === ''
          ? first.message
          : list.toSorted((a, b) => ownFirst(a, b)),
      ]
    }),
  )
  return {
    fields,
    unplaced: refusals.size > 0 && Object.keys(unplaced).length === 0 ? undefined : unplaced,
  }
}

// What the submit's validator answers, as TypeScript reads it: anything. A refusal is field errors
// the form takes on at run time, by names the contract's types do not list, so no static type of
// the form's errors holds them; the page names this as its validator's return type, which also
// keeps TypeScript from reading the form's type out of the write the validator calls (the write's
// own types come from the form).
export type Refused = unknown

// What a part of a form taken through `withForm` names as its form's submit validator, for the
// type's sake: `withForm` reads the form's validators from its options and takes no other kind, and
// the form it is given must have been made with a validator of this return type. The parameter is
// `any`, the narrowest type that is no part of the check: a validator's argument carries the
// form's own values, which a module that serves every form cannot name.
// oxlint-disable-next-line typescript/no-explicit-any -- the type of the form's values is the form's own
export const submitRefusals = async (_props: any): Promise<Refused> =>
  await Promise.resolve(undefined)

// refusedBy is what a form's async submit validator (`onSubmitAsync`) returns for a write the
// submit makes: it awaits the write, and a refusal becomes the field errors TanStack Form holds on
// the fields placeRefusals names, shown at once and dropped by the next submit that is not
// refused. A write that fails otherwise (the network, a permission) also fails the submit, with no
// field to show it, so the form is not left as submitted; the mutation's toast tells it
// (through the mutation’s error callback). The validator cannot read the submit's meta: a form with several writes
// holds the action it runs in useSubmitActions.
export async function refusedBy(
  form: AnyFormApi,
  write: Promise<unknown> | undefined,
): Promise<Refused> {
  try {
    await write
    return undefined
  } catch (error) {
    return submitRefusal(placeRefusals(form, error))
  }
}

// Give TanStack Form the placed errors and keep an unplaced write failure from marking it submitted.
export function submitRefusal(refusal: ReturnType<typeof placeRefusals>): Refused {
  return {
    form: refusal.unplaced === undefined ? undefined : (refusal.form ?? 'refused'),
    fields: refusal.fields,
  }
}

// No error: one list, so a component that takes it as a default sees the same one on each render.
export const NO_REFUSALS: readonly Refusal[] = []

// refusalsAt reads the errors of a field and of the parts of its value as refusals, whichever of the
// form's two sources they come from. A refused write's are on the field itself, with their path
// below it (placeRefusals). The schema's are not: TanStack Form puts each under the name of the part
// it is about (`condition.entries[0].times`), though no field of that name is rendered. This is the
// one place that brings the second to the shape of the first.
export function refusalsAt(
  fieldMeta: Partial<Record<string, { errors: readonly unknown[] }>>,
  name: string,
): readonly Refusal[] {
  const found = Object.entries(fieldMeta).flatMap(([at, meta]) => {
    const below = pathUnder(at, name)
    return below === undefined
      ? []
      : (meta?.errors ?? []).flatMap((error) => {
          if (isUnionIssue(error)) {
            return leafIssues([error]).map(({ path, message }) => ({
              path: pathUnder(core.toDotPath(path), name) ?? below,
              message,
            }))
          }
          const message = shownError({ errors: [error] })
          return message === undefined
            ? []
            : [{ path: below === '' ? pathOf(error) : below, message }]
        })
  })
  return found.length === 0 ? NO_REFUSALS : found.toSorted((a, b) => ownFirst(a, b))
}

// refusalsUnder is the refusals at a part of the value or below it, each with its path from there.
export function refusalsUnder(refusals: readonly Refusal[], part: string): readonly Refusal[] {
  return refusals.flatMap(({ path, message }) => {
    const below = pathUnder(path, part)
    return below === undefined ? [] : [{ path: below, message }]
  })
}

export function isRefusal(value: unknown): value is Refusal {
  return (
    typeof value === 'object' &&
    value !== null &&
    'path' in value &&
    typeof value.path === 'string' &&
    'message' in value &&
    typeof value.message === 'string'
  )
}

// The path an error on the field itself carries: a refusal's own, and none for the schema's.
function pathOf(error: unknown): string {
  return isRefusal(error) ? error.path : ''
}

// The path from a part to a path at it ('') or below it, undefined for one elsewhere.
function pathUnder(path: string, part: string): string | undefined {
  if (!path.startsWith(part)) {
    return undefined
  }
  const below = path.slice(part.length)
  return below === '' || below.startsWith('.') || below.startsWith('[')
    ? below.replace(/^\./, '')
    : undefined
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
