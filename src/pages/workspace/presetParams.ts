import type { ErrorSchema, RJSFSchema, UiSchema } from '@rjsf/utils'
import * as z from 'zod'

import type { PresetResource } from '../../generated/site/types.gen.ts'
import { getProblemFieldErrors } from '../../utils/apiErrors.ts'

// The Preset params as the form holds them: each param by name.
export type PresetParams = Record<string, unknown>

const propertiesSchema = z.record(z.string(), z.record(z.string(), z.unknown()))

// The names of a Preset's params, each with whether it is a secret (`writeOnly`, ADR 0037): a
// secret is stored encrypted and never shown again.
function paramsOf(preset: PresetResource): { name: string; secret: boolean }[] {
  const parsed = propertiesSchema.safeParse(preset.paramsSchema.properties)
  if (!parsed.success) {
    return []
  }
  return Object.entries(parsed.data).map(([name, schema]) => ({
    name,
    secret: schema.writeOnly === true,
  }))
}

// The schema the form validates by: the Preset's own, except that a secret with a stored value is
// not required, since a blank one keeps it.
export function formSchema(preset: PresetResource, saved: Set<string>): RJSFSchema {
  const required = z.array(z.string()).safeParse(preset.paramsSchema.required)
  return {
    ...preset.paramsSchema,
    ...(required.success ? { required: required.data.filter((name) => !saved.has(name)) } : {}),
  }
}

// The form's look: a secret is a password field, never filled in (a read leaves every secret out);
// with a stored value it says a blank keeps it and a new one starts a rotation.
export function formUi(
  preset: PresetResource,
  saved: Set<string>,
  texts: { keep: string; rotates: string },
): UiSchema {
  const ui: UiSchema = { 'ui:submitButtonOptions': { norender: true } }
  for (const { name, secret } of paramsOf(preset)) {
    if (secret) {
      ui[name] = {
        'ui:widget': 'password',
        ...(saved.has(name) ? { 'ui:placeholder': texts.keep, 'ui:help': texts.rotates } : {}),
      }
    }
  }
  return ui
}

// The prefix of a refused param's field in a problem's `errors`.
const PARAM_FIELD = 'params.'

// The server's refusal of a param as the generated form takes it, on its field (params.<name>);
// none is an empty schema. The Mantine theme shows no error of the params as a whole: InboundModal
// shows that one. The problem's paths are the console form's (ADR 0206), and the generated form is
// one field of it (`params`), whose own `extraErrors` is a tree rooted at that field's value: the
// prefix comes off. The server names a param at the top level only (preset.ParamErrors), so the
// rest is its name.
export function serverErrors(error: unknown): ErrorSchema<PresetParams> {
  const out: ErrorSchema<PresetParams> = {}
  for (const [field, messages] of Object.entries(getProblemFieldErrors(error) ?? {})) {
    if (field.startsWith(PARAM_FIELD)) {
      out[field.slice(PARAM_FIELD.length)] = { __errors: messages }
    }
  }
  return out
}
