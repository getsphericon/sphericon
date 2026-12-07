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
import 'mantine-datatable/styles.css'
import '@react-email/editor/themes/default.css'
// PROTOTYPE: BlockNote's styles on top of Mantine's (the app already mounts Mantine).
import '@blocknote/mantine/blocknoteStyles.css'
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

// Reporting is opt-in: without a DSN the reporter is never fetched. A reporter that fails to
// load (a content blocker may refuse it) must not keep the app from starting.
async function loadRootOptions(): Promise<RootOptions> {
  const dsn = sentryDsn()
  if (dsn === '') {
    return {}
  }
  try {
    const { startReporting } = await import('./sentry.ts')
    return startReporting(dsn)
  } catch {
    return {}
  }
}

createRoot(container, await loadRootOptions()).render(
  <StrictMode>
    <App queryClient={queryClient} router={router} />
  </StrictMode>,
)
