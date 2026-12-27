import { createLazyFileRoute } from '@tanstack/react-router'

import { SignupLinePrototype } from '../../pages/prototype-signup-line/index.tsx'

export const Route = createLazyFileRoute('/prototype/signup-line')({
  component: SignupLinePrototype,
})
