import { useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { siteAuthSessionDeleteMutation } from '../generated/site/@tanstack/react-query.gen.ts'
import { Route as loginRoute } from '../routes/sign-in.tsx'
import { useResourceMutation } from './useResourceMutation.ts'
import { useSignUpNotice } from './useSignUpNotice.ts'

// useLogout signs the User out on this browser: the logout operation clears the session cookie,
// then the cached queries are dropped and the app routes to the login. A failure is toasted.
export function useLogout() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const [, setNotice] = useSignUpNotice()
  const queryClient = useQueryClient()

  return useResourceMutation({
    mutation: siteAuthSessionDeleteMutation(),
    invalidate: false,
    errorTitle: t(($) => $.userMenu.logoutErrorTitle),
    onDone: async () => {
      setNotice(undefined)
      queryClient.clear()
      await navigate({ to: loginRoute.to })
    },
  })
}
