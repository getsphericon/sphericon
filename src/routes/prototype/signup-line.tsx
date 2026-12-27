import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

// PROTOTYPE, throwaway: sphericon#4065.
export const Route = createFileRoute('/prototype/signup-line')({
  validateSearch: z.object({ variant: z.enum(['A', 'B', 'C']).catch('A') }),
})
