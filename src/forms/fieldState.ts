// What a bound field (fields.tsx) shows and hands to the form, apart from the components so that it
// is tested as logic.

// The schema checks the whole form on blur. Only a field already left or submitted
// shows its result. A refusal from the server is a submit error of its own.
export function shownError(
  meta: {
    isBlurred: boolean
    errorMap: { onSubmit?: unknown }
    errors: readonly unknown[]
  },
  submissionAttempts: number,
): string | undefined {
  if (!meta.isBlurred && !submissionAttempts && !meta.errorMap.onSubmit) {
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

// A pointer press on Submit validates through the submit itself. Adding an error
// while the button is held can move it away before the browser dispatches click (#2284).
export function blurOf(field: { state: { meta: { isDirty: boolean } }; handleBlur: () => void }) {
  return (event: { currentTarget: Element; relatedTarget: EventTarget | null }) => {
    const next = event.relatedTarget
    if (!field.state.meta.isDirty || (next instanceof Node && event.currentTarget.contains(next))) {
      return
    }
    if (
      (next instanceof HTMLButtonElement || next instanceof HTMLInputElement) &&
      next.type === 'submit' &&
      next.form &&
      next.form === event.currentTarget.closest('form') &&
      next.matches(':active')
    ) {
      return
    }
    field.handleBlur()
  }
}

// numberOrNull is what a NumberInput's change hands the form. Mantine gives the number typed, or a
// string while the input holds none ('' when blank, '-' half typed); the form holds null then, the
// contract's "no number" (ADR 0206).
export function numberOrNull(value: number | string): number | null {
  return typeof value === 'number' ? value : null
}
