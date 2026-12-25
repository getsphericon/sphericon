// One part of a variable's dotted name, as the server takes it
// (libs/email-editor/emailblocksrender, checkVariableName).
const NAME_PART = /^[A-Za-z_][A-Za-z0-9_-]*$/

// What is typed after "{{" when it names a property under one of the paths a message has
// (`event.properties.`), which the variable menu then offers; null otherwise.
export function typedProperty(paths: readonly string[], typed: string): string | null {
  const path = paths.find((under) => typed.startsWith(under))
  if (path === undefined) {
    return null
  }
  const parts = typed.slice(path.length).split('.')
  return parts.every((part) => NAME_PART.test(part)) ? typed : null
}
