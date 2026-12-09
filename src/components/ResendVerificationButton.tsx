import { Button } from '@mantine/core'
import type { ButtonProps } from '@mantine/core'
import { useCountdown } from '@mantine/hooks'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { siteAuthResendVerificationMutation } from '../generated/site/@tanstack/react-query.gen.ts'
import { useResourceMutation } from '../hooks/useResourceMutation.ts'
import { secondsFromNow } from '../utils/datetime.ts'

// Seconds the button waits after a link is sent; the server's per-IP limit stays the real gate.
const COOLDOWN_SECONDS = 60

interface ResendVerificationButtonProps {
  // The address the verification link goes to.
  email: string
  variant: NonNullable<ButtonProps['variant']>
  // Set where the link has just been sent (the Sign-up), so the first wait starts at once.
  justSent?: boolean
}

// The button that sends the verification link (ADR 0030) to the address again, then waits a minute
// with the seconds left on it before it offers to send it once more.
export function ResendVerificationButton({
  email,
  variant,
  justSent,
}: ResendVerificationButtonProps) {
  const { t } = useTranslation()
  // The moment the button is offered again; none while it is offered.
  const [resendAt, setResendAt] = useState(() =>
    justSent ? secondsFromNow(COOLDOWN_SECONDS) : undefined,
  )
  const { count } = useCountdown(resendAt ? { targetDate: resendAt } : {})
  const cooldown = Math.ceil(count / 1000)
  const mutation = useResourceMutation({
    mutation: siteAuthResendVerificationMutation(),
    successMessage: t(($) => $.login.resendSuccess),
    errorTitle: t(($) => $.login.resendErrorTitle),
    onDone: () => setResendAt(secondsFromNow(COOLDOWN_SECONDS)),
  })

  return (
    <Button
      variant={variant}
      loading={mutation.isPending}
      disabled={cooldown > 0}
      onClick={() => mutation.mutate({ body: { email } })}
    >
      {cooldown > 0
        ? t(($) => $.login.resendIn, { seconds: cooldown })
        : t(($) => $.login.resendVerification)}
    </Button>
  )
}
