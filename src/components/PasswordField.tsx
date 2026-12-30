import { PasswordInput } from '@mantine/core'
import type { PasswordInputProps } from '@mantine/core'
import { useTranslation } from 'react-i18next'

// What a password input holds, which every one must say, so that the browser's password manager does
// the right thing with it: `current-password` is filled with the saved one, and `new-password`
// never is. A secret that is no one's password (an HTTP header, a signing secret) is a
// `new-password` too: browsers ignore `off` on a password input and would put the person's own
// password in it.
export interface PasswordFieldProps extends Omit<PasswordInputProps, 'autoComplete'> {
  autoComplete: 'current-password' | 'new-password'
}

// PasswordField is the password input of every form. Mantine's PasswordInput leaves aria-invalid
// off its input (withAria: false), so a screen reader would not hear that the password was refused;
// this field marks the input invalid whenever it shows an error.
export function PasswordField(props: PasswordFieldProps) {
  const { t } = useTranslation()
  return (
    <PasswordInput
      aria-invalid={props.error ? true : undefined}
      visibilityToggleButtonProps={{ 'aria-label': t(($) => $.actions.toggleVisibility) }}
      {...props}
    />
  )
}
