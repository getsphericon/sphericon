import { useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { useSiteAuthSessionDelete } from '../generated/site-orval/site-auth/site-auth.ts'
import { Route as loginRoute } from '../routes/sign-in.tsx'
import { useMutationFeedback } from './useMutationFeedback.ts'
import { useSignUpNotice } from './useSignUpNotice.ts'

// useLogout signs the User out on this browser: the logout operation clears the session cookie,
// then the cached queries are dropped and the app routes to the login. A failure is toasted.
export function useLogout() {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const navigate = useNavigate()
  const [, setNotice] = useSignUpNotice()
  const queryClient = useQueryClient()

  return useSiteAuthSessionDelete({
    mutation: {
      meta: { invalidates: false },
      onSuccess: async () => {
        setNotice(undefined)
        queryClient.clear()
        await navigate({ to: loginRoute.to })
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.userMenu.logoutErrorTitle),
        ),
    },
  })
}
