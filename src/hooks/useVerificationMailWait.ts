import { useCountdown, useLocalStorage } from '@mantine/hooks'

import { minutesUntil, parseDeadlineMillis } from '../utils/datetime.ts'
import { useFormat } from './useFormat.ts'

// The minute wait between two requests is shown as a countdown; the hour wait, as the local time.
// Which one a wait is, is decided when the server's `nextRequestAt` arrives, so the hour wait stays
// a local time while its last minute runs out. The server rounds `nextRequestAt` up to a whole
// second and a browser clock is not exact, so the threshold sits far from both waits: a minute wait
// stays a countdown through a clock 4 minutes behind, and an hour wait stays a local time through
// one 55 minutes ahead.
const COUNTDOWN_MAX_MINUTES = 5

interface RememberedWait {
  nextRequestAt: string
  local: boolean
}

const EMPTY: Record<string, RememberedWait> = {}

function addressKey(email: string) {
  return `email:${email.trim().toLowerCase()}`
}

// Remember the server's `nextRequestAt` by normalized address when a notice is opened again or in another tab.
export function useVerificationMailWait(email: string) {
  const { formatDateTime } = useFormat()
  const [waits, setWaits] = useLocalStorage({
    key: 'verification-mail-next-request-at',
    defaultValue: EMPTY,
    getInitialValueInEffect: false,
  })
  const wait = waits[addressKey(email)]
  const { count } = useCountdown(
    wait ? { targetDate: parseDeadlineMillis(wait.nextRequestAt), interval: 1_000 } : {},
  )
  const seconds = wait ? Math.ceil(count / 1000) : 0
  return {
    seconds,
    localDeadline: wait?.local && seconds > 0 ? formatDateTime(wait.nextRequestAt) : null,
    remember(address: string, nextRequestAt: string) {
      setWaits((stored) => ({
        ...Object.fromEntries(
          Object.entries(stored).filter(
            ([, value]) => parseDeadlineMillis(value.nextRequestAt) > Date.now(),
          ),
        ),
        [addressKey(address)]: {
          nextRequestAt,
          local: minutesUntil(nextRequestAt) > COUNTDOWN_MAX_MINUTES,
        },
      }))
    },
  }
}
