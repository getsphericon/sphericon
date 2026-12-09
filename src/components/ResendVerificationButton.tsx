import { Button } from '@mantine/core'
import type { ButtonProps } from '@mantine/core'
import { useCountdown, useUncontrolled } from '@mantine/hooks'
import { useTranslation } from 'react-i18next'

import { siteAuthResendVerificationMutation } from '../generated/site/@tanstack/react-query.gen.ts'
import { useResourceMutation } from '../hooks/useResourceMutation.ts'

// Time the button waits after a link is sent; the server's per-IP limit stays the real gate.
const COOLDOWN_MS = 60_000

interface ResendVerificationButtonProps {
  // The address the verification link goes to.
  email: string
  variant: NonNullable<ButtonProps['variant']>
  // The Sign-up notice shares the last send across tabs. Login keeps its own.
  lastSend?: { value: number; onChange: (sentAt: number) => void }
}

// The button that sends the verification link (ADR 0030) to the address again, then waits a minute
// with the seconds left on it before it offers to send it once more.
export function ResendVerificationButton({
  email,
  variant,
  lastSend,
}: ResendVerificationButtonProps) {
  const { t } = useTranslation()
  const [sentAt, setSentAt] = useUncontrolled<number>(lastSend ?? {})
  const { count } = useCountdown(sentAt ? { targetDate: sentAt + COOLDOWN_MS } : {})
  const cooldown = Math.ceil(count / 1000)
  const mutation = useResourceMutation({
    mutation: siteAuthResendVerificationMutation(),
    successMessage: t(($) => $.login.resendSuccess),
    errorTitle: t(($) => $.login.resendErrorTitle),
    onDone: () => setSentAt(Date.now()),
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
