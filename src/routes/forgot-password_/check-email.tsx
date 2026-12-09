import { createFileRoute } from '@tanstack/react-router'

export const Route = createFileRoute('/forgot-password_/check-email')({
  staticData: { providesMain: true },
})
