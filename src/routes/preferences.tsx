import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

export const Route = createFileRoute('/preferences')({
  validateSearch: z.object({ token: z.string().optional() }),
})
