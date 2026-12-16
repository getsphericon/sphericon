import { createLazyFileRoute } from '@tanstack/react-router'

import { PreferencesPage } from '../pages/preferences.tsx'

export const Route = createLazyFileRoute('/preferences')({
  component: PreferencesPage,
})
