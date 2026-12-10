import { createLazyFileRoute } from '@tanstack/react-router'

import { ConsoleActivationPage } from '../../console/activate.tsx'

export const Route = createLazyFileRoute('/console/activate')({
  component: ConsoleActivationPage,
})
