import { createFileRoute } from '@tanstack/react-router'

declare module '@tanstack/react-router' {
  interface HistoryState {
    signUpEmail?: string
  }
}

export const Route = createFileRoute('/sign-up/')({})
