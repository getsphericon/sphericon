import { Button } from '@mantine/core'
import type { ButtonProps } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { siteAuthResendVerificationMutation } from '../generated/site/@tanstack/react-query.gen.ts'
import { useBotCheck } from '../hooks/useBotCheck.tsx'
import { useResourceMutation } from '../hooks/useResourceMutation.ts'
import { useVerificationMailWait } from '../hooks/useVerificationMailWait.ts'

interface ResendVerificationButtonProps {
  // The address the verification link goes to.
  email: string
  variant: NonNullable<ButtonProps['variant']>
}

// Requests a verification link again and shows the address wait returned by the server (ADR 0223).
export function ResendVerificationButton({ email, variant }: ResendVerificationButtonProps) {
  const { t } = useTranslation()
  const wait = useVerificationMailWait(email)
  const botCheck = useBotCheck('verification_resend')
  const mutation = useResourceMutation({
    mutation: siteAuthResendVerificationMutation(),
    successMessage: t(($) => $.login.resendSuccess),
    errorTitle: t(($) => $.login.resendErrorTitle),
    onDone: ({ nextRequestAt }, variables) => {
      // A token is good for one request: the button may be pressed again, so it gets a new one.
      botCheck.reset()
      if (nextRequestAt) {
        wait.remember(variables.body.email, nextRequestAt)
      }
    },
    // A refused request names the wait that applies; another refusal (the IP limit) has none.
    handleError: ({ nextRequestAt }, variables) => {
      botCheck.reset()
      if (!nextRequestAt) {
        return false
      }
      wait.remember(variables.body.email, nextRequestAt)
      return true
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
            body: {
              email,
              ...(botCheck.token !== undefined && { turnstileToken: botCheck.token }),
            },
          })
        }
      >
        {label}
      </Button>
    </>
  )
}
