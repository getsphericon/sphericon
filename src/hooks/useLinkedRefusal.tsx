import { Anchor } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { getApiErrorMessage } from '../utils/apiErrors.ts'
import { useNotify } from './useNotify.ts'

// useLinkedRefusal shows a refusal as the API's message with a link to the setting that fixes it. The
// toast is rendered outside the router, so the link runs the page's navigate (`open`) rather than being
// a router link.
export function useLinkedRefusal() {
  const { t } = useTranslation()
  const notify = useNotify()

  return (
    error: unknown,
    { title, link, open }: { title: string; link: string; open: () => void },
  ) =>
    notify({
      outcome: 'error',
      title,
      message: (
        <>
          {getApiErrorMessage(
            error,
            t(($) => $.notifications.errorMessage),
          )}{' '}
          <Anchor component="button" fz="inherit" onClick={open}>
            {link}
          </Anchor>
        </>
      ),
    })
}
