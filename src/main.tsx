import { createBrowserHistory } from '@tanstack/react-router'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'

import { App } from './App.tsx'
import { createQueryClient } from './queryClient.ts'
import { createAppRouter } from './router.ts'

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

createRoot(container).render(
  <StrictMode>
    <App queryClient={queryClient} router={router} />
  </StrictMode>,
)
