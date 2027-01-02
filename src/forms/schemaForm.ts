import type { FormRef } from '@rjsf/core'
import { createSchemaUtils, ERRORS_KEY } from '@rjsf/utils'
import type { ErrorSchema, RJSFSchema, RJSFValidationError, UiSchema } from '@rjsf/utils'
import validator from '@rjsf/validator-ajv8/2020'
import { compact, omit, partition } from 'es-toolkit'
import { useState } from 'react'
import * as z from 'zod'

import type { ConnectionAuthorizationInput } from '../generated/site-orval/models.ts'
import type { Refusal } from './refusals.ts'

// What a Provider's schema form (SchemaForm) holds and shows (ADR 0307).

// The settings a schema describes, as RJSF draws them: a Provider's settings are all strings.
export type Values = Record<string, string>

// The settings as the contract carries them: the secrets, which the schema marks `writeOnly`, apart
// from the rest. RJSF draws and checks them as one object, so a rule may span both. A sender's, an
// adapter's and a reception's settings have the shape of an account's.
export type Settings = ConnectionAuthorizationInput

export function joined({ values, secrets }: Settings): Values {
  return { ...values, ...secrets }
}

export function split(schema: RJSFSchema, settings: Values) {
  const [secrets, values] = partition(Object.entries(settings), ([name]) => {
    const property = schema.properties?.[name]
    return typeof property === 'object' && property.writeOnly === true
  })
  return { values: Object.fromEntries(values), secrets: Object.fromEntries(secrets) }
}

// What RJSF holds: it types the data it draws as it finds it, and the uiSchema by the data's keys.
export type Data = Record<string, unknown>

// The 2020-12 entry of the validator: a manifest declares that draft, and the package's root entry
// fails every validation on it. One for every form, since RJSF compares its props shallowly.
export { validator }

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

// The title a Provider's schema gives one of its properties, and the property's name where it gives none.
export function propertyTitle(schema: string, property: string): string {
  try {
    const field = parseSchema(schema).properties?.[property]
    return (typeof field === 'object' ? field.title : undefined) || property
  } catch {
    return property
  }
}

// The defaults of a schema, which RJSF fills into the form without telling its `onChange`: the
// field starts from them, so that what is shown is what is sent.
export function schemaDefaults(text: string): Values {
  const schema = partSchema({
    schema: parseSchema(text),
    names: undefined,
    whole: true,
    editing: undefined,
  })
  return stringsOf(createSchemaUtils({ validator }, schema).getDefaultFormState(schema))
}

// What a form of settings with secrets starts from, as the contract carries them: no secret takes a
// default (partSchema).
export function settingsDefaults(text: string) {
  return { values: schemaDefaults(text), secrets: {} }
}

// What a form that changes an account holds back: its secrets and fields start blank and none is
// required, since a blank one is not sent and the stored value stays.
export interface Editing {
  // Said after a secret's description.
  secretNote: string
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
// that edits, none required and no default; a read-only property is left out. Write-only fields never take manifest defaults.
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
      // A read-only property is the server's to fill (Telegram's bot username): never drawn.
      .filter(([, property]) => typeof property === 'boolean' || !property.readOnly)
      .map(([name, property]) => {
        if (typeof property === 'boolean') {
          return [name, property]
        }
        const stored = editing && property.writeOnly
        const description = stored
          ? compact([property.description, editing.secretNote]).join(' ')
          : property.description
        return [
          name,
          {
            ...(editing || property.writeOnly ? omit(property, ['default']) : property),
            description,
          },
        ]
      }),
  )
  return {
    // The schema's own title and description are said once, over its first part.
    ...omit(schema, whole ? ['default'] : ['default', 'title', 'description']),
    // A default of the whole object follows the same rules as one of a property.
    ...(schema.default !== undefined &&
      !editing && { default: split(schema, stringsOf(schema.default)).values }),
    properties,
    required: editing ? [] : schema.required?.filter((name) => name in properties),
  }
}

// The key `uiSchemaOf` gives a field with `x-options`, under which `SchemaForm` registers its widget.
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
      // `new-password`, as on every secret of ours (PasswordField): the person's own is never filled.
      ui[name] = { 'ui:widget': 'password', 'ui:options': { autoComplete: 'new-password' } }
    } else if (optionsOf(property)) {
      // Our own widget (OptionsWidget): the options come from the Connection, not from the schema.
      ui[name] = { 'ui:widget': OPTIONS_WIDGET, 'ui:options': { optionField: name } }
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

// The `x-labels` of a property: the name a person is shown for each of its `examples`.
export function labelsOf(property: unknown): Record<string, string> {
  return (
    z.object({ 'x-labels': z.record(z.string(), z.string()) }).safeParse(property).data?.[
      'x-labels'
    ] ?? {}
  )
}

// What a message about a failed field is worded with: the field's title and, where the failure has
// one, the limit it broke or the format it asked for.
interface ErrorArgs {
  field: string
  limit: number
  format: string
}

// The wording of each kind of failure, in the frontend's language (ADR 0307).
export type ErrorWords = Record<
  'required' | 'pattern' | 'format' | 'minLength' | 'maxLength' | 'offered' | 'invalid',
  (args: ErrorArgs) => string
>

// RJSF's `transformErrors`: Ajv's own text ("must have required property 'Server host'") is for
// developers, so each failure is worded by its kind (a person is told what is wrong with the
// field and, in the words, what to do). Several failures of one field that read the same (each
// branch of a `oneOf` list) are shown once.
export function readableErrors(schema: RJSFSchema, words: ErrorWords) {
  return (errors: RJSFValidationError[]): RJSFValidationError[] => {
    const seen = new Set<string>()
    return errors.flatMap((error) => {
      // Ajv already reports the errors from the conditional branch at their fields.
      if (error.name === 'if') {
        return []
      }
      const missing = z.string().safeParse(error.params?.['missingProperty']).data
      const key = missing ?? error.property?.replace(/^\./, '') ?? ''
      const property = schema.properties?.[key]
      const title =
        (typeof property === 'object' ? property.title : undefined) ?? error.title ?? key
      const limit = z.number().safeParse(error.params?.['limit']).data ?? 0
      const format = z.string().safeParse(error.params?.['format']).data ?? ''
      const message = words[kindOfFailure(error.name)]({ field: title, limit, format })
      const id = `${error.property ?? ''}\u0000${message}`
      if (seen.has(id)) {
        return []
      }
      seen.add(id)
      return [{ ...error, message, stack: message }]
    })
  }
}

// The kind of wording a validator keyword gets: a closed list's keywords all say it is not among the
// offered values, and any other keyword says the value is not one the Provider takes.
const FAILURE_KINDS: Record<string, keyof ErrorWords> = {
  required: 'required',
  pattern: 'pattern',
  format: 'format',
  minLength: 'minLength',
  maxLength: 'maxLength',
  enum: 'offered',
  const: 'offered',
  oneOf: 'offered',
  anyOf: 'offered',
}

function kindOfFailure(keyword: string | undefined): keyof ErrorWords {
  return (keyword && FAILURE_KINDS[keyword]) || 'invalid'
}

// The data after an edit, without a field whose options depend on a field that the edit changed: a
// choice made from another list no longer fits (the server refuses it as well).
export function withoutStaleChoices(schema: RJSFSchema, before: Values, after: Values): Values {
  const values = { ...after }
  const selectable = Object.entries(schema.properties ?? {}).flatMap(([name, property]) => {
    const options = optionsOf(property)
    return options ? [{ name, dependsOn: options.dependsOn }] : []
  })
  let cleared = true
  while (cleared) {
    cleared = false
    for (const { name, dependsOn } of selectable) {
      if (values[name] !== undefined && dependsOn.some((key) => before[key] !== values[key])) {
        delete values[name]
        cleared = true
      }
    }
  }
  return values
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
