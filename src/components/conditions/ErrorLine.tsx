import { Input } from '@mantine/core'

// ErrorLine is an error of the form that no one input of a Condition shows: a group's, a rule's with
// no value to edit, or a filter's behind its button.
export function ErrorLine({ id, message }: { id?: string; message: string | undefined }) {
  return message === undefined ? null : <Input.Error id={id}>{message}</Input.Error>
}
