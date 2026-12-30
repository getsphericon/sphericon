import { useQuery } from '@tanstack/react-query'
import type { ComponentProps } from 'react'

import { PasswordField } from '../forms/fields.tsx'
import { getSiteUserGetMeQueryOptions } from '../generated/site-orval/site-user/site-user.ts'
import { AccountUsername } from './AccountUsername.tsx'

// CurrentPasswordField is the signed-in User's own password, typed again to prove who they are. It
// names the User to the password manager, which then fills the password. It is rendered in the
// form's `currentPassword` field (`form.AppField`).
export function CurrentPasswordField(
  props: Omit<ComponentProps<typeof PasswordField>, 'autoComplete'>,
) {
  const me = useQuery(getSiteUserGetMeQueryOptions()).data
  return (
    <>
      {me ? <AccountUsername email={me.email} /> : null}
      <PasswordField required {...props} autoComplete="current-password" />
    </>
  )
}
