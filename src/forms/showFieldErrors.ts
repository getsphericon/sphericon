import type { AnyFormApi } from '@tanstack/react-form'
import { omit } from 'es-toolkit'

import { getProblemFieldErrors } from '../utils/apiErrors.ts'

// showFieldErrors shows a refused write's messages under the fields they name
// (docs/standards/ui.md, "Forms and validation"): a problem's `errors` keys are the form's field
// names as they are (ADR 0206), so each message of a field the form renders becomes that field's
// submit error, shown at once (touched) and dropped by the field's next change.
//
// TanStack Form's own route, a form validator's `onSubmitAsync` returning `{ fields }`, takes a
// refusal of the form's submit only: Send and a review are writes of the Broadcast's form that its
// submit does not make. It is called from the mutation's onError instead (useResourceMutation's
// `form`), and submitForm clears what it put (see there).
//
// It hands back what it could not place, for the caller's toast: the messages of paths no field on
// screen renders (a message put on such a name would leave the form invalid without a word), or an
// empty object when the problem names no field. Undefined means every message shows under its
// field, and useResourceMutation's `form` then shows no toast.
export function showFieldErrors(form: AnyFormApi, error: unknown) {
  const fieldErrors = getProblemFieldErrors(error) ?? {}
  const placed = Object.keys(fieldErrors).filter(
    (name) => fieldErrors[name]?.[0] !== undefined && isRendered(form, name),
  )
  for (const name of placed) {
    form.setFieldMeta(name, (meta) => ({
      ...meta,
      isTouched: true,
      errorMap: { ...meta.errorMap, onSubmit: fieldErrors[name]?.[0] },
    }))
  }
  const unplaced = omit(fieldErrors, placed)
  return placed.length > 0 && Object.keys(unplaced).length === 0 ? undefined : unplaced
}

// Whether a field of the name is mounted: the form keeps the info of a field that has left.
function isRendered(form: AnyFormApi, name: string) {
  return Object.hasOwn(form.fieldInfo, name) && Boolean(form.fieldInfo[name]?.instance)
}
