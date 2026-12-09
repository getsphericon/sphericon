import { useCountdown, useSessionStorage } from '@mantine/hooks'

import { useFormat } from './useFormat.ts'

interface VerificationMailWait {
  deadline: string
  budgetExhausted: boolean
}

const EMPTY: Record<string, VerificationMailWait> = {}

export class VerificationMailWaitRefusal extends Error {
  constructor(
    readonly wait: VerificationMailWait,
    cause: unknown,
  ) {
    super('Verification mail request refused', { cause })
  }
}

// The two operations share these response headers on acceptance and address refusal.
// A generic IP limit has neither header and still goes through the usual error handling.
export function verificationMailWait({
  response,
  error,
}: {
  response?: Response
  error?: unknown
}) {
  if (!response) {
    throw error
  }
  const deadline = response.headers.get('Verification-Next-Request-At')
  const wait = deadline
    ? { deadline, budgetExhausted: response.headers.get('Verification-Wait') === 'budget' }
    : null
  if (response.status === 429 && wait) {
    throw new VerificationMailWaitRefusal(wait, error)
  }
  if (!response.ok) {
    throw error
  }
  return wait
}

function addressKey(email: string) {
  return `email:${email.trim().toLowerCase()}`
}

// Browser timers have millisecond precision. Round a fractional deadline up so a request
// cannot be enabled before the server's microsecond deadline.
function countdownTarget(deadline: string) {
  const millisecond = Date.parse(deadline)
  return millisecond + Number(/\.\d{3}0*[1-9]\d*Z$/.test(deadline))
}

// Remember the server's deadlines by normalized address for this tab, including after a reload.
export function useVerificationMailWait(email: string) {
  const { formatDateTime } = useFormat()
  const [deadlines, setDeadlines] = useSessionStorage({
    key: 'verification-mail-deadlines',
    defaultValue: EMPTY,
    getInitialValueInEffect: false,
  })
  const wait = deadlines[addressKey(email)]
  const { count } = useCountdown({
    targetDate: wait && countdownTarget(wait.deadline),
    interval: wait?.budgetExhausted ? 60_000 : 1_000,
  })
  const seconds = wait ? Math.ceil(count / 1000) : 0
  return {
    seconds,
    localDeadline: wait?.budgetExhausted && seconds > 0 ? formatDateTime(wait.deadline) : null,
    remember(address: string, nextWait: VerificationMailWait) {
      setDeadlines((current) => ({
        ...Object.fromEntries(
          Object.entries(current).filter(
            ([, value]) => countdownTarget(value.deadline) > Date.now(),
          ),
        ),
        [addressKey(address)]: nextWait,
      }))
    },
  }
}
