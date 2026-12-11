// What a bound field (fields.tsx) shows and hands to the form, apart from the components so that it
// is tested as logic.

// What a field shows: its first error. The form's validation mode (useAppForm) leaves a field
// without errors until the first submit, so there is nothing to hold back here. A refusal from the
// server is a submit error of its own.
export function shownError(meta: { errors: readonly unknown[] }): string | undefined {
  const [error] = meta.errors
  if (typeof error === 'string') {
    return error
  }
  if (typeof error === 'object' && error !== null && 'message' in error) {
    return typeof error.message === 'string' ? error.message : undefined
  }
  return undefined
}

// numberOrNull is what a NumberInput's change hands the form. Mantine gives the number typed, or a
// string while the input holds none ('' when blank, '-' half typed); the form holds null then, the
// contract's "no number" (ADR 0206).
export function numberOrNull(value: number | string): number | null {
  return typeof value === 'number' ? value : null
}
