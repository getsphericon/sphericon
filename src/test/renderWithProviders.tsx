import { MantineProvider } from '@mantine/core'
import { ModalsProvider } from '@mantine/modals'
import { QueryClientProvider } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { render } from 'vitest-browser-react'

import { NotificationsProvider } from '../components/NotificationsProvider.tsx'
import { RegionalNumberInputs } from '../components/RegionalNumberInputs.tsx'
import { createQueryClient } from '../queryClient.ts'
import { cssVariablesResolver, theme } from '../theme.tsx'
import { trackQueryClient } from './queryClients.ts'

// Mirrors the provider stack from src/main.tsx so components render the same way
// they do in the app. A fresh QueryClient per render keeps tests isolated;
// retries are off so failed requests surface immediately instead of after delays.
// Mantine's `env="test"` turns its transitions and portals off: without it every menu, modal
// and toast animates, each Playwright action waits for the element to stop moving, and the
// suite takes about 40% longer and times out under load.
//
// Components that depend on the router (useNavigate/useParams) need the router
// wrapper from renderWithRouter.tsx instead; the whole app (renderApp there) passes the client its
// router loads with, so the router and the pages share one cache, as in src/main.tsx.
export function makeQueryClient() {
  return createQueryClient({ queries: { retry: false }, mutations: { retry: false } })
}

export async function renderWithProviders(ui: ReactNode, queryClient = makeQueryClient()) {
  trackQueryClient(queryClient)

  function Wrapper({ children }: { children: ReactNode }) {
    return (
      <QueryClientProvider client={queryClient}>
        <MantineProvider theme={theme} cssVariablesResolver={cssVariablesResolver} env="test">
          <RegionalNumberInputs>
            <ModalsProvider>
              <NotificationsProvider>{children}</NotificationsProvider>
            </ModalsProvider>
          </RegionalNumberInputs>
        </MantineProvider>
      </QueryClientProvider>
    )
  }

  return render(ui, { wrapper: Wrapper })
}

// The screen a render gives a test to query the page through.
export type Screen = Awaited<ReturnType<typeof renderWithProviders>>
