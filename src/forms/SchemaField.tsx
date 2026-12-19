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
import {
  extraErrorsOf,
  OPTIONS_WIDGET,
  parseSchema,
  partSchema,
  stringsOf,
  uiSchemaOf,
  validator,
  withoutBlank,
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
  // The saved Connection a field with `x-options` lists its values of (the options widget).
  connection?: { workspaceId: string; connectionId: string } | undefined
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
  const { field } = useBoundField<Values>()
  const refusals = useRefusals()
  const attempts = useSelector(field.form.store, (state) => state.submissionAttempts)
  const handle = useRef<FormRef<Data> | null>(null)
  const [drawn] = useState(() => {
    const part = partSchema({ schema: parseSchema(manifest), names, whole, editing })
    return { schema: part, uiSchema: uiSchemaOf(part) }
  })
  // A submit stops at the fields the form's own schema refuses, before it asks this field's
  // validator, so the first submit would show the errors of the others and none of these. The
  // submit is counted before it stops: each one has the form show its errors, as the submit does
  // of every field (ADR 0228).
  useEffect(() => {
    if (attempts > 0) {
      handle.current?.validateForm()
    }
  }, [attempts])
  const value = field.state.value
  const shown: Data = names ? pick(value, [...names]) : value
  // What the options widget reads: the Connection and the other fields' values (RJSF's `formContext`).
  const { workspaceId = '', connectionId = '' } = connection ?? {}
  const formContext = useMemo(
    () => ({ workspaceId, connectionId, values: value }),
    [workspaceId, connectionId, value],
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
      // A blank value is no value: the key is dropped, as a field never filled is absent.
      onChange={({ formData }) =>
        field.handleChange({
          ...(names ? omit(value, [...names]) : {}),
          ...withoutStaleChoices(drawn.schema, value, withoutBlank(stringsOf(formData))),
        })
      }
      liveValidate={attempts > 0 ? 'onChange' : undefined}
      showErrorList={false}
      // The refusal is the server's to say again: a warning does not hold the next submit back.
      extraErrors={extraErrorsOf(refusals, whole)}
      extraErrorsAreWarnings
    />
  )
}
