import { createBrowserHistory } from '@tanstack/react-router'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import type { RootOptions } from 'react-dom/client'

import { App } from './App.tsx'
import { client } from './generated/site/client.gen.ts'
import { client as staffClient } from './generated/staff/client.gen.ts'
import { client as staffeeClient } from './generated/staffee/client.gen.ts'
import { sentryDsn } from './instance.ts'
import { createQueryClient } from './queryClient.ts'
import { createAppRouter } from './router.ts'

client.setConfig({ baseUrl: '/site' })
staffClient.setConfig({ baseUrl: '/staff' })
staffeeClient.setConfig({ baseUrl: '/staff' })

import '@mantine/core/styles.css'
import '@mantine/code-highlight/styles.css'
import '@mantine/charts/styles.css'
import '@mantine/dates/styles.css'
import '@mantine/notifications/styles.css'
import '@mantine/tiptap/styles.css'
import '@mantine/data-grid/styles.css'
// The Condition builder's own stylesheet: its layout, a group's frame and the branch lines that tie
// a group's rules together. The Mantine compat package draws the controls; the `--rqb-*` variables
// the stylesheet reads point at Mantine's (src/queryBuilderCssVariables.ts).
import 'react-querybuilder/dist/query-builder.css'
// The Automation editor's canvas: its viewport, nodes and edges are placed by these rules.
import '@xyflow/react/dist/style.css'

const queryClient = createQueryClient()
const router = createAppRouter(queryClient, createBrowserHistory())

const container = document.querySelector('#root')
if (!container) {
  throw new Error('Root element not found')
}

// Reporting is opt-in: an Instance's DSN or, in development, the dev stack's Sentry local server
// (SENTRY_SPOTLIGHT), which logs every browser error with the requests, navigations and console
// lines before it. Without either the reporter is never fetched. A reporter that fails to load (a
// content blocker may refuse it) must not keep the app from starting.
async function loadRootOptions(): Promise<RootOptions> {
  const dsn = sentryDsn()
  // Vite exposes it through `envPrefix` (vite.config.ts), untyped.
  const spotlightUrl: unknown = import.meta.env.DEV ? import.meta.env.SENTRY_SPOTLIGHT : undefined
  const spotlight = typeof spotlightUrl === 'string' ? spotlightUrl : ''
  if (dsn === '' && spotlight === '') {
    return {}
  }
  try {
    const { startReporting } = await import('./sentry.ts')
    return startReporting({ dsn, spotlight })
  } catch {
    return {}
  }
}

createRoot(container, await loadRootOptions()).render(
  <StrictMode>
    <App queryClient={queryClient} router={router} />
  </StrictMode>,
)
