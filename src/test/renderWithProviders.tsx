import { createTheme, MantineProvider, mergeThemeOverrides, Portal, Modal } from '@mantine/core'
import { ModalsProvider } from '@mantine/modals'
import { QueryClientProvider } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { render } from 'vitest-browser-react'

import { NotificationsProvider } from '../components/NotificationsProvider.tsx'
import { RegionalNumberInputs } from '../components/RegionalNumberInputs.tsx'
import { i18n } from '../i18n.ts'
import { createQueryClient } from '../queryClient.ts'
import { cssVariablesResolver, useAppTheme } from '../theme.tsx'
import { trackQueryClient } from './queryClients.ts'

// Mirrors the provider stack from src/main.tsx so components render the same way
// they do in the app. A fresh QueryClient per render keeps tests isolated;
// retries are off so failed requests surface immediately instead of after delays.
// Transitions are off: the browser prefers reduced motion (vite.config.ts) and the theme respects
// it, so no Playwright action waits for a menu, a modal or a toast to stop moving. Portals stay on,
// as in the app: a menu in a table's cell, which the data grid clips, opens over the page. They
// render into the test's own container, which the screen's locators search.
//
// Components that depend on the router (useNavigate/useParams) need the router
// wrapper from renderWithRouter.tsx instead; the whole app (renderApp there) passes the client its
// router loads with, so the router and the pages share one cache, as in src/main.tsx.
export function makeQueryClient() {
  return createQueryClient({ queries: { retry: false }, mutations: { retry: false } })
}

const PORTALS = 'data-test-portals'

const testPortals = createTheme({
  components: { Portal: Portal.extend({ defaultProps: { target: `[${PORTALS}]` } }) },
})

export async function renderWithProviders(ui: ReactNode, queryClient = makeQueryClient()) {
  trackQueryClient(queryClient)

  function Wrapper({ children }: { children: ReactNode }) {
    const theme = mergeThemeOverrides(useAppTheme({ i18n }), testPortals)
    return (
      <QueryClientProvider client={queryClient}>
        <MantineProvider theme={theme} cssVariablesResolver={cssVariablesResolver}>
          <div {...{ [PORTALS]: true }} />
          <RegionalNumberInputs>
            <Modal.Stack withStackTransform={false}>
              <ModalsProvider>
                <NotificationsProvider>{children}</NotificationsProvider>
              </ModalsProvider>
            </Modal.Stack>
          </RegionalNumberInputs>
        </MantineProvider>
      </QueryClientProvider>
    )
  }

  return render(ui, { wrapper: Wrapper })
}

// The screen a render gives a test to query the page through.
export type Screen = Awaited<ReturnType<typeof renderWithProviders>>
