import { createFileRoute } from '@tanstack/react-router'

declare module '@tanstack/react-router' {
  interface HistoryState {
    // Bound to this login attempt and kept across refresh of its history entry.
    loginVerification?: {
      email: string
      redirect?: string | undefined
    }
  }
}

export const Route = createFileRoute('/sign-up/check-email')({})
