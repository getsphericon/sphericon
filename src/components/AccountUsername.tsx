import { VisuallyHidden } from '@mantine/core'

// AccountUsername tells the browser's password manager whose password a form asks for or sets, on a
// form that shows no such field: without it Safari offers a saved password but does not fill it,
// takes a text field above the password (a Passkey's name, a new email) for the username, and a new
// password is saved under no name. It goes right before the form's first password. It is hidden by
// style and not by `type="hidden"` or `hidden`, which password managers may pass over, and is out
// of the tab order and of the screen reader's page, since a person has nothing to do in it.
export function AccountUsername({ email }: { email: string }) {
  return (
    <VisuallyHidden>
      <input
        type="email"
        autoComplete="username"
        value={email}
        readOnly
        tabIndex={-1}
        aria-hidden
      />
    </VisuallyHidden>
  )
}
