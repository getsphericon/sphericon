import { Button } from '@mantine/core'
import type { ButtonProps } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { siteAuthResendVerificationMutation } from '../generated/site/@tanstack/react-query.gen.ts'
import { siteAuthResendVerification } from '../generated/site/sdk.gen.ts'
import { useResourceMutation } from '../hooks/useResourceMutation.ts'
import {
  useVerificationMailWait,
  verificationMailWait,
  VerificationMailWaitRefusal,
} from '../hooks/useVerificationMailWait.ts'

interface ResendVerificationButtonProps {
  // The address the verification link goes to.
  email: string
  variant: NonNullable<ButtonProps['variant']>
}

// Requests a verification link again and shows the address wait returned by the server (ADR 0223).
export function ResendVerificationButton({ email, variant }: ResendVerificationButtonProps) {
  const { t } = useTranslation()
  const wait = useVerificationMailWait(email)
  const mutation = useResourceMutation({
    mutation: {
      ...siteAuthResendVerificationMutation(),
      mutationFn: async (options) =>
        verificationMailWait(await siteAuthResendVerification(options)),
    },
    successMessage: t(($) => $.login.resendSuccess),
    errorTitle: t(($) => $.login.resendErrorTitle),
    onDone: (nextWait, variables) => {
      if (nextWait) {
        wait.remember(variables.body.email, nextWait)
      }
    },
    handleError: (error, variables) => {
      if (!(error instanceof VerificationMailWaitRefusal)) {
        return false
      }
      wait.remember(variables.body.email, error.wait)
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
    <Button
      variant={variant}
      loading={mutation.isPending}
      disabled={mutation.isPending || wait.seconds > 0}
      onClick={() => mutation.mutate({ body: { email } })}
    >
      {label}
    </Button>
  )
}
