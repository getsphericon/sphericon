import { MantineProvider } from '@mantine/core'
import { useReducedMotion } from '@mantine/hooks'
import { ModalsProvider } from '@mantine/modals'
import { QueryClientProvider } from '@tanstack/react-query'
import type { QueryClient } from '@tanstack/react-query'
import { RouterProvider } from '@tanstack/react-router'
import { lazy, Suspense } from 'react'
import { I18nextProvider } from 'react-i18next'

import { NotificationsProvider } from './components/NotificationsProvider.tsx'
import { RegionalDates } from './components/RegionalDates.tsx'
import { RegionalNumberInputs } from './components/RegionalNumberInputs.tsx'
import { editorCssVariablesResolver } from './editorCssVariables.ts'
import { i18n } from './i18n.ts'
import type { AppRouter } from './router.ts'
import { theme } from './theme.tsx'

const Devtools = import.meta.env.DEV
  ? lazy(async () => import('./Devtools.tsx').then((module) => ({ default: module.Devtools })))
  : null

// The app's providers around the router. It lives apart from main.tsx so an edit here hot-reloads:
// main.tsx is the entry and owns the long-lived queryClient and router, which a refresh must keep.
export function App({ queryClient, router }: { queryClient: QueryClient; router: AppRouter }) {
  const reducedMotion = useReducedMotion()
  return (
    <QueryClientProvider client={queryClient}>
      <I18nextProvider i18n={i18n}>
        <MantineProvider
          theme={theme}
          defaultColorScheme="auto"
          cssVariablesResolver={editorCssVariablesResolver}
        >
          <RegionalDates>
            <RegionalNumberInputs>
              <ModalsProvider>
                <NotificationsProvider>
                  <RouterProvider
                    router={router}
                    defaultViewTransition={!reducedMotion && import.meta.env.MODE !== 'test'}
                  />
                </NotificationsProvider>
              </ModalsProvider>
            </RegionalNumberInputs>
          </RegionalDates>
        </MantineProvider>
      </I18nextProvider>
      {Devtools ? (
        <Suspense>
          <Devtools router={router} />
        </Suspense>
      ) : null}
    </QueryClientProvider>
  )
}
