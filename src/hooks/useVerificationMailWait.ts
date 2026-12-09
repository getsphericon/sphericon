import { useCountdown, useSessionStorage } from '@mantine/hooks'

import { minutesUntil } from '../utils/datetime.ts'

const EMPTY: Record<string, string> = {}

export function verificationNextRequestAt(response: Response) {
  return response.headers.get('Verification-Next-Request-At')
}

// Remember the server's deadlines by normalized address for this tab, including after a reload.
export function useVerificationMailWait(email: string) {
  const [deadlines, setDeadlines] = useSessionStorage({
    key: 'verification-mail-deadlines',
    defaultValue: EMPTY,
    getInitialValueInEffect: false,
  })
  const key = `email:${email.trim().toLowerCase()}`
  const deadline = deadlines[key]
  const { count } = useCountdown(deadline ? { targetDate: deadline } : {})
  return {
    seconds: Math.ceil(count / 1000),
    remember(nextRequestAt: string) {
      setDeadlines((current) => ({
        ...Object.fromEntries(
          Object.entries(current).filter(([, value]) => minutesUntil(value) > 0),
        ),
        [key]: nextRequestAt,
      }))
    },
  }
}
