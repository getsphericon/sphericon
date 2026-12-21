import { Button } from '@mantine/core'
import type { ButtonProps } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { useSiteAuthVerificationEmailsCreate } from '../generated/site-orval/site-auth/site-auth.ts'
import { useBotCheck } from '../hooks/useBotCheck.tsx'
import { useMutationFeedback } from '../hooks/useMutationFeedback.ts'
import { useVerificationMailWait } from '../hooks/useVerificationMailWait.ts'
import { getSiteError } from '../utils/apiErrors.ts'

interface ResendVerificationButtonProps {
  // The address the verification link goes to.
  email: string
  variant: NonNullable<ButtonProps['variant']>
}

// Requests a verification link again and shows the address wait returned by the server (ADR 0223).
export function ResendVerificationButton({ email, variant }: ResendVerificationButtonProps) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const wait = useVerificationMailWait(email)
  const botCheck = useBotCheck('verification_resend')
  const mutation = useSiteAuthVerificationEmailsCreate({
    mutation: {
      onSuccess: ({ nextRequestAt }, variables) => {
        actionFeedback.success(t(($) => $.login.resendSuccess))

        // A token is good for one request: the button may be pressed again, so it gets a new one.
        botCheck.reset()
        if (nextRequestAt) {
          wait.remember(variables.data.email, nextRequestAt)
        }
      },
      onError: (error, variables) => {
        const { nextRequestAt } = getSiteError(error) ?? {}

        botCheck.reset()
        if (!nextRequestAt) {
          return actionFeedback.error(
            error,
            t(($) => $.login.resendErrorTitle),
          )
        }
        wait.remember(variables.data.email, nextRequestAt)
        return
      },
    },
  })

  let label: string = t(($) => $.login.resendVerification)
  if (wait.localDeadline) {
    label = t(($) => $.login.resendAt, { time: wait.localDeadline })
  } else if (wait.seconds > 0) {
    label = t(($) => $.login.resendIn, { seconds: wait.seconds })
  }
  return (
    <>
      {botCheck.widget}
      <Button
        variant={variant}
        loading={mutation.isPending}
        disabled={mutation.isPending || wait.seconds > 0 || !botCheck.ready}
        onClick={() =>
          mutation.mutate({
            data: {
              email,
              ...botCheck.body,
            },
          })
        }
      >
        {label}
      </Button>
    </>
  )
}
