import { createSafeContext } from '@mantine/core'
import type { NotificationData } from '@mantine/notifications'

export type ActionNotification = Omit<NotificationData, 'color'> & {
  outcome?: 'error' | 'success' | 'info' | 'warning'
}

type Notify = (data: ActionNotification) => string

// The `show` of the toast store a NotificationsProvider owns, and useNotify, which returns it from
// the nearest one. Toasts go to that store, never to Mantine's module-global default one, so every
// mounted app (and every test render) has toasts of its own.
export const [NotifyContext, useNotify] = createSafeContext<Notify>(
  'useNotify needs a NotificationsProvider above it',
)
