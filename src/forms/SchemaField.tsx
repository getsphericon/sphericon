import { Alert } from '@mantine/core'
import type { FormRef } from '@rjsf/core'
import { Form } from '@rjsf/mantine'
import { useSelector } from '@tanstack/react-form'
import { omit, pick } from 'es-toolkit'
import { useEffect, useMemo, useRef, useState } from 'react'
import { ErrorBoundary } from 'react-error-boundary'
import { useTranslation } from 'react-i18next'

import { ExamplesWidget } from './ExamplesWidget.tsx'
import { OptionsWidget } from './OptionsWidget.tsx'
import type { OptionsSource } from './OptionsWidget.tsx'
import {
  extraErrorsOf,
  OPTIONS_WIDGET,
  parseSchema,
  partSchema,
  readableErrors,
  stringsOf,
  uiSchemaOf,
  validator,
  withoutStaleChoices,
} from './schemaForm.ts'
import type { Data, Editing, SchemaParts, Values } from './schemaForm.ts'
import { useBoundField } from './useBoundField.ts'
import { useRefusals } from './useRefusals.ts'

interface SchemaFieldProps {
  schema: string
  parts: SchemaParts
  names?: readonly string[] | undefined
  // Whether a refusal of the object as a whole is shown under this part.
  whole?: boolean
  editing?: Editing | undefined
  // Whose access a field with `x-options` lists its values with (the options widget): a saved
  // Connection, or the access of an account not saved yet (Add account's second step).
  connection?: OptionsSource | undefined
}

// Our widgets, by the key `uiSchemaOf` gives a field. Hoisted: RJSF compares its props shallowly.
const widgets = { examples: ExamplesWidget, [OPTIONS_WIDGET]: OptionsWidget }

// SchemaField draws a Provider's fields from the manifest's JSON Schema with react-jsonschema-form
// (ADR 0307), as the value of the field of the enclosing `form.AppField`: that value is the object
// the schema describes, as it is sent (ADR 0206). `names` draws some of the properties (a part: the
// fields up front, the ones under Advanced settings). The field's own submit validator
// (`useSchemaParts`) makes RJSF validate and show its errors; after the step's first submit each
// change validates (ADR 0228); the server's refusals come in as `extraErrors`, which the field's
// next change takes off.
export function SchemaField({
  schema,
  parts,
  names,
  whole = true,
  editing,
  connection,
}: SchemaFieldProps) {
  const { t } = useTranslation()
  return (
    <ErrorBoundary
      resetKeys={[schema]}
      onError={() => parts.fail()}
      fallback={<Alert color="red">{t(($) => $.settings.providerCatalog.setupFailed)}</Alert>}
    >
      {/* RJSF reads a schema once per object, so the part's is made once per manifest text. */}
      <SchemaPart key={schema} {...{ schema, parts, names, whole, editing, connection }} />
    </ErrorBoundary>
  )
}

function SchemaPart({
  schema: manifest,
  parts,
  names,
  whole = true,
  editing,
  connection,
}: SchemaFieldProps) {
  const { t } = useTranslation()
  const { field } = useBoundField<Values>()
  const refusals = useRefusals()
  const attempts = useSelector(field.form.store, (state) => state.submissionAttempts)
  const handle = useRef<FormRef<Data> | null>(null)
  const [drawn] = useState(() => {
    const schema = parseSchema(manifest)
    const part = partSchema({ schema, names, whole, editing })
    const readOnly = Object.entries(schema.properties ?? {}).flatMap(([name, property]) =>
      typeof property !== 'boolean' && property.readOnly ? [name] : [],
    )
    return { manifest: schema, schema: part, uiSchema: uiSchemaOf(part), readOnly }
  })
  const transformErrors = useMemo(
    () =>
      readableErrors(drawn.schema, {
        required: ({ field: name }) =>
          t(($) => $.settings.providerCatalog.errors.required, { field: name }),
        pattern: ({ field: name }) =>
          t(($) => $.settings.providerCatalog.errors.pattern, { field: name }),
        format: ({ field: name, format }) =>
          t(($) => $.settings.providerCatalog.errors.format, { field: name, format }),
        minLength: ({ field: name, limit }) =>
          t(($) => $.settings.providerCatalog.errors.minLength, { field: name, count: limit }),
        maxLength: ({ field: name, limit }) =>
          t(($) => $.settings.providerCatalog.errors.maxLength, { field: name, count: limit }),
        offered: ({ field: name }) =>
          t(($) => $.settings.providerCatalog.errors.offered, { field: name }),
        invalid: ({ field: name }) =>
          t(($) => $.settings.providerCatalog.errors.invalid, { field: name }),
      }),
    [drawn.schema, t],
  )
  // Work-around for TanStack Form, not RJSF: a submit stops at the fields the step's own schema
  // refuses before it runs this field's validator, so the first submit would show the errors of
  // the other fields and none of these. The submit is counted before it stops, so each one has
  // the form show its errors, as the submit does of every field (ADR 0228). Drop it when TanStack
  // Form runs a field's submit validators even when the form's own validator refused (re-check
  // at each @tanstack/react-form bump).
  useEffect(() => {
    if (attempts > 0) {
      handle.current?.validateForm()
    }
  }, [attempts])
  const value = field.state.value
  // A read-only property is the server's: not drawn, so neither shown to the form nor written back.
  const { readOnly } = drawn
  const shown: Data = omit(names ? pick(value, [...names]) : value, readOnly)
  // What the options widget reads: the Connection and the other fields' values (RJSF's `formContext`).
  const workspaceId = connection?.workspaceId ?? ''
  const connectionId = connection && 'connectionId' in connection ? connection.connectionId : ''
  const access = connection && 'access' in connection ? connection.access : undefined
  const channel = connection?.channel
  const formContext = useMemo(
    () => ({ workspaceId, channel, connectionId, access, values: value }),
    [workspaceId, channel, connectionId, access, value],
  )
  return (
    <Form
      ref={(form) => {
        handle.current = form
        if (form) {
          const remove = parts.add(form)
          return () => {
            remove()
          }
        }
        return undefined
      }}
      // Inside the step's form: a `<form>` may not hold another.
      tagName="div"
      schema={drawn.schema}
      uiSchema={drawn.uiSchema}
      widgets={widgets}
      formContext={formContext}
      validator={validator}
      formData={shown}
      // RJSF leaves an emptied field out of its data, so a blank value is never sent.
      onChange={({ formData }) =>
        field.handleChange(
          withoutStaleChoices(drawn.manifest, value, {
            ...(names ? omit(value, [...names]) : {}),
            ...omit(stringsOf(formData), readOnly),
          }),
        )
      }
      liveValidate={attempts > 0 ? 'onChange' : undefined}
      transformErrors={transformErrors}
      showErrorList={false}
      // Work-around for @rjsf/core 7.0.0-beta.5, where `extraErrors` block every submit until the
      // parent clears them (the beta's `extra-errors-block-submit-by-default` change; 6.x did not)
      // and the field's own validator runs before this form has dropped the last refusal, so a
      // second submit of unchanged values would never reach the server. The refusal is the
      // server's to say again: as a warning it shows the same and holds nothing back. Drop it when
      // a release lets a submit of unchanged values past the refusals it shows.
      extraErrors={extraErrorsOf(refusals, whole)}
      extraErrorsAreWarnings
    />
  )
}
