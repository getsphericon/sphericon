// The person dismissed the browser's prompt, or a newer ceremony replaced this one: not a failure
// worth a notification. @simplewebauthn/browser rethrows the browser's DOMException as a
// `WebAuthnError` with the same name and the original as `cause`.
export function isDeclined(error: unknown) {
  const names = new Set(['NotAllowedError', 'AbortError'])
  return (
    error instanceof Error &&
    (names.has(error.name) || (error.cause instanceof Error && names.has(error.cause.name)))
  )
}
