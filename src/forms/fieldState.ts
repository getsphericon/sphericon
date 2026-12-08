// What a bound field (fields.tsx) shows and hands to the form, apart from the components so that it
// is tested as logic.

// shownError is the message a field shows under it: the first of its errors once the field is
// touched, and nothing before. The form's schema runs on every change (the library's timing, ADR
// 0205), so it has a verdict on fields the person has not reached yet; those stay quiet until then.
// A submit touches every field on screen (handleSubmit), and so does a refusal (showFieldErrors).
// An error is an issue of the schema (a Standard Schema issue: zod's, worded by the error map of
// src/i18n.ts) or a Refusal showFieldErrors put there from the server (a `message` too).
export function shownError(meta: {
  isTouched: boolean
  errors: readonly unknown[]
}): string | undefined {
  if (!meta.isTouched) {
    return undefined
  }
  const [error] = meta.errors
  if (typeof error === 'string') {
    return error
  }
  if (typeof error === 'object' && error !== null && 'message' in error) {
    return typeof error.message === 'string' ? error.message : undefined
  }
  return undefined
}

// blurOf is what a field hands its input as the blur: the field's handleBlur once its value has
// changed, and nothing before. This is ours: handleBlur touches the field, and a touched field
// shows its error (shownError). The error a blur shows comes up while the mouse button that took
// the focus away is still down, so when that press is on the submit button, the error can push the
// button from under it: the press ends beside it and no click fires (#2284). A field only left
// shows its error on the submit, which touches every field, or when a page checks it
// (validateField). A field that changed is touched already and shows its error while it is typed.
export function blurOf(field: { state: { meta: { isDirty: boolean } }; handleBlur: () => void }) {
  return () => {
    if (field.state.meta.isDirty) {
      field.handleBlur()
    }
  }
}

// numberOrNull is what a NumberInput's change hands the form. Mantine gives the number typed, or a
// string while the input holds none ('' when blank, '-' half typed); the form holds null then, the
// contract's "no number" (ADR 0206).
export function numberOrNull(value: number | string): number | null {
  return typeof value === 'number' ? value : null
}
