import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

import { requiredEnv } from './server/env.ts'
import { siteServer } from './server/plugin.ts'

// The Brightpath site is a customer site: it runs on its own origin (brightpath.localhost, or
// brightpath.<dir>.sphericon.localhost in a linked worktree), behind Caddy, which terminates TLS.
// The mise `demo` daemon exports DEMO_PORT, SPHERICON_DEMO_HOST and CADDY_PORT (.mise.toml); the tracker's
// collect key and base URL arrive as SPHERICON_DEMO_COLLECT_KEY and SPHERICON_DEMO_COLLECT_URL, the
// Form host as SPHERICON_DEMO_FORM_URL. No other variable reaches the browser (the API token stays out).
export default defineConfig({
  plugins: [react(), siteServer()],
  envPrefix: ['SPHERICON_DEMO_COLLECT_', 'SPHERICON_DEMO_FORM_'],
  server: {
    host: true,
    port: Number(requiredEnv('DEMO_PORT')),
    strictPort: true,
    // Listening on every interface, it serves only what index.html reaches, transitively; any
    // other file of the checkout is a 403 (not `strict: 'extended'`: see the app's vite.config.ts).
    fs: { allow: [] },
    // Worktrees are full repo copies; watching them triggers spurious reloads.
    watch: { ignored: ['**/.worktrees/**', '**/.claude/worktrees/**'] },
    allowedHosts: ['.localhost'],
    hmr: {
      protocol: 'wss',
      host: requiredEnv('SPHERICON_DEMO_HOST'),
      clientPort: Number(requiredEnv('CADDY_PORT')),
    },
  },
})
