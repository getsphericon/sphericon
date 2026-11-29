import type { NotificationData } from '@mantine/notifications'
import { createContext, use } from 'react'

export type ActionNotification = Omit<NotificationData, 'color'> & {
  outcome?: 'error' | 'success' | 'info' | 'warning'
}

type Notify = (data: ActionNotification) => string

// The `show` of the toast store a NotificationsProvider owns. Toasts go to that store, never to
// Mantine's module-global default one, so every mounted app (and every test render) has toasts
// of its own.
export const NotifyContext = createContext<Notify | null>(null)

// useNotify returns the function that shows a toast in the nearest NotificationsProvider.
export function useNotify(): Notify {
  const notify = use(NotifyContext)
  if (!notify) {
    throw new Error('useNotify needs a NotificationsProvider above it')
  }
  return notify
}
