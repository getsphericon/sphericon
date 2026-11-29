import { createNotificationsStore, Notifications, showNotification } from '@mantine/notifications'
import { useState } from 'react'
import type { ReactNode } from 'react'

import type { ActionNotification } from '../hooks/useNotify.ts'
import { NotifyContext } from '../hooks/useNotify.ts'

const appearance = {
  error: { color: 'red', autoClose: false },
  success: { color: 'teal' },
  info: { color: 'blue' },
  warning: { color: 'yellow' },
} as const

// Owns one toast store and renders its toasts. The app mounts one; a test render mounts its own,
// so a toast left by one test can never cover the next test's buttons.
export function NotificationsProvider({ children }: { children: ReactNode }) {
  const [{ store, notify }] = useState(() => {
    const created = createNotificationsStore()
    return {
      store: created,
      notify: ({ outcome, ...data }: ActionNotification) =>
        showNotification(outcome ? { ...data, ...appearance[outcome] } : data, created),
    }
  })

  return (
    <NotifyContext value={notify}>
      {children}
      <Notifications store={store} position="top-right" layout="stacked" />
    </NotifyContext>
  )
}
