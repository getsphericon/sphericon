import type { FormRef } from '@rjsf/core'
import { createSchemaUtils, ERRORS_KEY } from '@rjsf/utils'
import type { ErrorSchema, RJSFSchema, UiSchema } from '@rjsf/utils'
import validator from '@rjsf/validator-ajv8/2020'
import { omit } from 'es-toolkit'
import { useState } from 'react'
import * as z from 'zod'

import type { Refusal } from './refusals.ts'

// What a Provider's schema form (SchemaField) holds and shows (ADR 0307).

// The settings the form's field holds: a Provider's settings are all strings.
export type Values = Record<string, string>

// What RJSF holds: it types the data it draws as it finds it, and the uiSchema by the data's keys.
export type Data = Record<string, unknown>

// The 2020-12 entry of the validator: a manifest declares that draft, and the package's root entry
// fails every validation on it. One for every form, since RJSF compares its props shallowly.
export { validator }

// The values with a blank one dropped: a blank value is no value, as a field never filled is absent.
export function withoutBlank(values: Values): Values {
  return Object.fromEntries(Object.entries(values).filter(([, text]) => text !== ''))
}

// The strings of what RJSF holds as data.
export function stringsOf(data: unknown): Values {
  return typeof data === 'object' && data !== null
    ? Object.fromEntries(Object.entries(data).filter(([, value]) => typeof value === 'string'))
    : {}
}

const schemaOf = z.custom<RJSFSchema>((value) => typeof value === 'object' && value !== null)

export function parseSchema(text: string): RJSFSchema {
  return text === '' ? { type: 'object', properties: {} } : schemaOf.parse(JSON.parse(text))
}

// The defaults of a schema, which RJSF fills into the form without telling its `onChange`: the
// field starts from them, so that what is shown is what is sent.
export function schemaDefaults(text: string): Values {
  const schema = parseSchema(text)
  return stringsOf(createSchemaUtils({ validator }, schema).getDefaultFormState(schema))
}

// What a form that changes an account holds back: its secrets and fields start blank and none is
// required, since a blank one is not sent and the stored value stays.
export interface Editing {
  // Said after a secret's description.
  secretNote: string
  // A secret's own description, in place of the manifest's.
  secretDescription?: string
}

// The parts of a schema drawn one after the other (the fields up front, the ones under Advanced
// settings): each holds the handle of its RJSF form here, which the field's submit validator asks,
// and whether its render failed.
export class SchemaParts {
  private readonly handles = new Set<FormRef<Data>>()
  private broken = false

  add(handle: FormRef<Data>) {
    this.handles.add(handle)
    return () => this.handles.delete(handle)
  }

  fail() {
    this.broken = true
  }

  // Each part validates and shows its errors, so all of them are asked.
  valid() {
    const answers = [...this.handles].map((handle) => handle.validateForm())
    return !this.broken && !answers.includes(false)
  }
}

export function useSchemaParts() {
  const [parts] = useState(() => new SchemaParts())
  return {
    parts,
    // RJSF draws the errors of its own form when it validates: this only holds the submit back. It
    // answers a value no field shows, so that its answer is never taken for a server's refusal.
    validators: { onSubmit: () => (parts.valid() ? undefined : { schema: 'invalid' }) },
  }
}

// The part of the schema a form draws: the properties named (all when none is), and for a form
// that edits, none required and no default.
export function partSchema({
  schema,
  names,
  whole,
  editing,
}: {
  schema: RJSFSchema
  names: readonly string[] | undefined
  whole: boolean
  editing: Editing | undefined
}): RJSFSchema {
  const properties = Object.fromEntries(
    Object.entries(schema.properties ?? {})
      .filter(([name]) => names?.includes(name) ?? true)
      .map(([name, property]) => {
        if (typeof property === 'boolean') {
          return [name, property]
        }
        const stored = editing && property.writeOnly
        const description = stored
          ? [editing.secretDescription ?? property.description, editing.secretNote]
              .filter(Boolean)
              .join(' ')
          : property.description
        return [name, { ...(editing ? omit(property, ['default']) : property), description }]
      }),
  )
  return {
    // The schema's own title and description are said once, over its first part.
    ...(whole ? schema : omit(schema, ['title', 'description'])),
    properties,
    required: editing ? [] : schema.required?.filter((name) => name in properties),
  }
}

// The key `uiSchemaOf` gives a field with `x-options`, under which `SchemaField` registers its widget.
export const OPTIONS_WIDGET = 'options'

// The look of the form is made from the schema, never written per Provider: RJSF does not read
// `writeOnly`, so a secret is asked for as a password, a field with `examples` is drawn by ours, and the form's own button is not drawn (the
// step's Save is).
export function uiSchemaOf(schema: RJSFSchema): UiSchema<Data> {
  const ui: UiSchema<Data> = { 'ui:submitButtonOptions': { norender: true } }
  for (const [name, property] of Object.entries(schema.properties ?? {})) {
    if (typeof property === 'boolean') {
      continue
    }
    if (property.writeOnly) {
      ui[name] = { 'ui:widget': 'password' }
    } else if (optionsOf(property)) {
      // Our own widget (OptionsWidget): the options come from the Connection, not from the schema.
      ui[name] = { 'ui:widget': OPTIONS_WIDGET }
    } else if (Array.isArray(property.examples) && property.examples.length > 0) {
      ui[name] = { 'ui:widget': 'examples' }
    }
  }
  return ui
}

// The `x-options` of a property: where a Provider lists its values (`source`) and the fields of the
// same object the list depends on (`dependsOn`).
export function optionsOf(property: unknown) {
  return z
    .object({
      'x-options': z.object({ source: z.string(), dependsOn: z.array(z.string()).default([]) }),
    })
    .safeParse(property).data?.['x-options']
}

// The data after an edit, without a field whose options depend on a field that the edit changed: a
// choice made from another list no longer fits (the server refuses it as well).
export function withoutStaleChoices(schema: RJSFSchema, before: Values, after: Values): Values {
  const stale = Object.entries(schema.properties ?? {})
    .filter(([, property]) =>
      optionsOf(property)?.dependsOn.some((name) => before[name] !== after[name]),
    )
    .map(([name]) => name)
  return omit(after, stale)
}

// The server's refusals as RJSF takes them: a field's under it, and one of the object as a whole
// (`whole`) on the object.
export function extraErrorsOf(refusals: readonly Refusal[], whole: boolean): ErrorSchema<Data> {
  const errors: ErrorSchema<Data> = {}
  for (const { path, message } of refusals) {
    if (path === '') {
      if (whole) {
        errors[ERRORS_KEY] = [...(errors[ERRORS_KEY] ?? []), message]
      }
    } else {
      errors[path] = { [ERRORS_KEY]: [message] }
    }
  }
  return errors
}
