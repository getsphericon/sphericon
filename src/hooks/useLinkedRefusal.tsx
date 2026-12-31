import { RouterContextProvider, useRouter } from '@tanstack/react-router'
import type { LinkOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { AnchorLink } from '../components/RouterLink.tsx'
import { getApiErrorMessage } from '../utils/apiErrors.ts'
import { useNotify } from './useNotify.ts'

// useLinkedRefusal shows a refusal as the API's message with a link to the setting that fixes it. The
// toast is rendered outside the router (App.tsx), so the page's router is provided to the link there.
export function useLinkedRefusal() {
  const { t } = useTranslation()
  const notify = useNotify()
  const router = useRouter()

  return (error: unknown, { title, link, to }: { title: string; link: string; to: LinkOptions }) =>
    notify({
      outcome: 'error',
      title,
      message: (
        <>
          {getApiErrorMessage(
            error,
            t(($) => $.notifications.errorMessage),
          )}{' '}
          <RouterContextProvider router={router}>
            <AnchorLink {...to} fz="inherit">
              {link}
            </AnchorLink>
          </RouterContextProvider>
        </>
      ),
    })
}
