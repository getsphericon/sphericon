import { Button } from '@mantine/core'
import type { ButtonProps } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { siteAuthResendVerificationMutation } from '../generated/site/@tanstack/react-query.gen.ts'
import { siteAuthResendVerification } from '../generated/site/sdk.gen.ts'
import { useResourceMutation } from '../hooks/useResourceMutation.ts'
import {
  useVerificationMailWait,
  verificationNextRequestAt,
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
      mutationFn: async (options) => {
        const { response } = await siteAuthResendVerification({ ...options, throwOnError: true })
        return verificationNextRequestAt(response)
      },
    },
    successMessage: t(($) => $.login.resendSuccess),
    errorTitle: t(($) => $.login.resendErrorTitle),
    onDone: (nextRequestAt) => {
      if (nextRequestAt) {
        wait.remember(nextRequestAt)
      }
    },
    handleError: (error) => {
      if (!error.nextRequestAt) {
        return false
      }
      wait.remember(error.nextRequestAt)
      return true
    },
  })

  return (
    <Button
      variant={variant}
      loading={mutation.isPending}
      disabled={mutation.isPending || wait.seconds > 0}
      onClick={() => mutation.mutate({ body: { email } })}
    >
      {wait.seconds > 0
        ? t(($) => $.login.resendIn, { seconds: wait.seconds })
        : t(($) => $.login.resendVerification)}
    </Button>
  )
}
