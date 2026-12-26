import { mkdtempSync, readFileSync, realpathSync, rmSync } from 'node:fs'
import { createRequire } from 'node:module'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

import { tanstackRouter } from '@tanstack/router-plugin/vite'
import type { VirtualRootRoute } from '@tanstack/virtual-file-routes'
import react from '@vitejs/plugin-react'
import { playwright } from '@vitest/browser-playwright'
import type { Plugin } from 'vite'
import { configDefaults, defineConfig } from 'vitest/config'
import type { TestProjectConfiguration } from 'vitest/config'
import type { BrowserConfigOptions } from 'vitest/node'

import { DAYJS_LOCALE_LOADERS } from './src/utils/dayjsLocaleLoaders.ts'

const require = createRequire(import.meta.url)

// The TanStack Devtools panel loads its fonts with `new URL('../assets/…', import.meta.url)`, a
// file no module of index.html imports, so `fs.allow: []` below answers it with a 403. The fonts
// live in @tanstack/devtools, a dependency of @tanstack/react-devtools whose `exports` name neither
// the package nor a file in it: pnpm links it next to its dependent, which is where this looks.
const devtoolsAssets = realpathSync(
  `${realpathSync(require.resolve('@tanstack/react-devtools/package.json').replace(/\/package\.json$/, ''))}/../devtools/dist/assets`,
)

const SUPPORTED_LOCALES = new Set(['en', 'ru', 'es'])

// Dev-only: substitute the {{APP_LOCALE}} sentinels in index.html the same way
// the Go backend does at serve time in prod (internal/server/spa/spa.go). Applied
// only in `serve` so the `build` output keeps the raw sentinels for Go to
// replace at runtime. Drives off SPHERICON_APP_LOCALE — the same env var the backend uses.
function devLocalePlugin(): Plugin {
  return {
    name: 'sphericon:dev-locale',
    apply: 'serve',
    transformIndexHtml(html) {
      const env = process.env.SPHERICON_APP_LOCALE ?? 'en'
      const locale = SUPPORTED_LOCALES.has(env) ? env : 'en'
      // The gate is on in the saas Mode only, as in the backend's config (ADR 0060).
      const verification = process.env.SPHERICON_MODE?.toLowerCase() === 'saas' ? 'true' : 'false'
      return html
        .replaceAll('{{APP_LOCALE}}', locale)
        .replaceAll('{{REQUIRE_EMAIL_VERIFICATION}}', verification)
        .replaceAll('{{SENTRY_DSN}}', '')
    },
  }
}

// Test-only: serve MSW's service worker script at the origin root so the worker used by
// src/test/setup.tsx gets scope `/` (it must not be a committed or public/ file: it would
// ship in the production bundle). Applied only under Vitest.
function mswWorkerPlugin(): Plugin {
  return {
    name: 'sphericon:msw-worker',
    apply: () => Boolean(process.env.VITEST),
    configureServer(server) {
      server.middlewares.use('/mockServiceWorker.js', (_req, res) => {
        res.setHeader('content-type', 'text/javascript')
        res.end(readFileSync(require.resolve('msw/mockServiceWorker.js')))
      })
    },
  }
}

// A macOS sandbox (Seatbelt, which coding agents run commands in) refuses the Mach service Chromium
// registers to start its processes, and Chromium exits. SPHERICON_TEST_SINGLE_PROCESS=1 runs it as one
// process, which registers none. That Chromium has its default context only, so the run is a
// persistent context on a profile of its own, one test file at a time. CI and a plain terminal run
// the browser as Playwright starts it.
const singleProcess =
  process.platform === 'darwin' && process.env.SPHERICON_TEST_SINGLE_PROCESS === '1'

function singleProcessBrowser() {
  const profile = mkdtempSync(join(tmpdir(), 'sphericon-vitest-'))
  process.on('exit', () => rmSync(profile, { recursive: true, force: true }))
  return { launchOptions: { args: ['--single-process'] }, persistentContext: profile }
}

// The app is reached via Caddy at https://sphericon.localhost (a linked worktree has its own
// origin, see .mise.toml), which terminates TLS
// and is the single place that routes API paths (/ui, /ui-staff, /api, /collect, /mcp, /oauth,
// /.well-known, the links, hooks, sources and media) to the Go backend. Vite serves only the SPA + HMR here.
// The logic tests that need a page: MSW's worker, the DOM or window, or src/i18n.ts, which reads
// the page's locale when it loads.
const BROWSER_LOGIC = [
  // The tracker runs in a page, but for the test of what it does on a server.
  'packages/analytics/src/!(ssr).test.ts',
  'src/pages/automations/{momentRules,stepKinds,waitForEventRules,stepSchemas}.test.ts',
  'src/pages/workspace/providerLimit.test.ts',
  'src/pages/workspace/settings/sendingRules.test.ts',
  'src/components/segments/conditionText.test.ts',
  'src/components/conditions/fieldOperators.test.ts',
  'src/components/telegram/telegramHtml.test.ts',
  'src/console/format.test.ts',
  'src/pages/auth/signupSurveySchema.test.ts',
  'src/instance.test.ts',
  'src/router.test.ts',
  'src/utils/attention.test.ts',
  'src/utils/rowClick.test.ts',
]

// The Chromium the UI tests render in, made for each project: Vitest writes the project's name into the
// instances it is given.
const browser = () =>
  ({
    enabled: true,
    // An action that cannot happen (no element, or one covered) fails at 7s with
    // Playwright's reason, not at the test's timeout with none; Playwright has no bound of
    // its own.
    // The page prefers reduced motion, which the theme respects: no transition runs, and no
    // action waits for an element to stop moving (src/test/renderWithProviders.tsx).
    provider: playwright({
      actionTimeout: 7_000,
      contextOptions: { reducedMotion: 'reduce' },
      ...(singleProcess && singleProcessBrowser()),
    }),
    instances: [{ browser: 'chromium' }],
    // A locator that finds nothing prints the page's ARIA tree (roles and names), not its
    // HTML too: Mantine's markup buries the tree in a CI log.
    locators: { errorFormat: 'aria' },
    // No Playwright trace (Vitest's default, off): recording one for every test, as
    // retain-on-failure does, doubled the shards' time on CI. A failing test is rerun with
    // --browser.trace=on to see its trace.
    headless: true, // the dev/CI container has no display
  }) satisfies BrowserConfigOptions

// What an Edition's build replaces: the directory that stands in for src/edition/ (`#edition/`), and
// the routes, its own over the core's (ee/console/vite.config.ts).
interface EditionBuild {
  directory: string
  routes: VirtualRootRoute
}

// `#core` is package.json's in this tree; an Edition outside it has no such import of its own.
const editionAlias = (directory: string) => ({
  '#edition': directory,
  '#core': `${import.meta.dirname}/src`,
})

// The tests of an Edition's screens, over the core with its directory in place of src/edition/.
const editionTests = (directory: string): TestProjectConfiguration => ({
  extends: true,
  resolve: { alias: editionAlias(directory) },
  test: {
    name: 'edition',
    dir: directory,
    include: ['**/*.test.{ts,tsx}'],
    setupFiles: ['./src/test/setup.tsx'],
    fileParallelism: !singleProcess,
    browser: browser(),
  },
})

// The app's Vite config, of the core's build or of an Edition's.
export const appConfig = (edition?: EditionBuild) =>
  defineConfig({
    // SENTRY_SPOTLIGHT, the dev stack's Sentry local server (.mise.toml), reaches the app as
    // import.meta.env.SENTRY_SPOTLIGHT; src/main.tsx reads it in development only.
    envPrefix: ['VITE_', 'SENTRY_SPOTLIGHT'],
    // The router plugin generates src/edition/routeTree.gen.ts from src/routes and splits each route's
    // component into its own chunk; it must run before the React plugin. The React plugin memoizes
    // components and hooks with React Compiler's oxc port (oxc-transform-react).
    plugins: [
      tanstackRouter({
        target: 'react',
        autoCodeSplitting: true,
        ...(edition && {
          virtualRouteConfig: edition.routes,
          generatedRouteTree: `${edition.directory}/routeTree.gen.ts`,
        }),
      }),
      react({ compiler: true, exclude: /\/(?:node_modules|packages\/analytics)\// }),
      devLocalePlugin(),
      mswWorkerPlugin(),
    ],
    ...(edition && { resolve: { alias: editionAlias(edition.directory) } }),
    // vitest-browser-react imports react-dom/client from inside node_modules, where Vite's first scan
    // does not see it: found late, it re-bundles the dependencies and reloads a test mid-run, and
    // that test's page never comes back. Pre-bundle it up front.
    // Every dependency a test can reach is optimized before the run: one Vite discovers mid-run
    // (it found @mantine/notifications through a logic test's imports) reloads the browser and
    // fails whatever test file was collecting.
    optimizeDeps: {
      include: [
        '@mantine/code-highlight',
        'react-dom/client',
        '@puckeditor/core',
        'preact',
        '@sphericon/email-editor > @blocknote/core',
        '@sphericon/email-editor > @blocknote/core/locales',
        '@sphericon/email-editor > @blocknote/mantine',
        '@sphericon/email-editor > @blocknote/react',
        '@dagrejs/dagre',
        '@faker-js/faker',
        '@mantine/charts',
        '@mantine/core',
        '@mantine/data-grid',
        '@mantine/hooks',
        '@mantine/modals',
        '@mantine/notifications',
        '@mantine/tiptap',
        '@react-querybuilder/mantine',
        '@rjsf/mantine',
        '@rjsf/validator-ajv8/2020',
        '@sphericon/analytics > altcha-lib',
        '@sphericon/analytics > altcha-lib/algorithms/web/sha',
        '@sphericon/analytics > js-cookie',
        '@sphericon/analytics > ky',
        '@sphericon/analytics > preact',
        '@sphericon/analytics > preact/hooks',
        '@sphericon/analytics > preact/jsx-runtime',
        '@sphericon/analytics > preact/jsx-dev-runtime',
        '@sphericon/analytics > uuid',
        '@tanstack/react-form',
        '@tanstack/react-table',
        '@tiptap/core',
        '@tiptap/extensions',
        '@tiptap/react',
        '@tiptap/starter-kit',
        '@xyflow/react',
        'axe-core',
        'dayjs',
        'dayjs/plugin/customParseFormat.js',
        'dayjs/plugin/localizedFormat.js',
        'es-toolkit',
        'es-toolkit/compat',
        'libphonenumber-js/min',
        'react-querybuilder',
        // The dayjs locale data the date inputs load for a Regional format, each a dynamic import
        // (src/utils/dayjsLocale.ts): optimized up front, or the first use reloads the page.
        ...Object.keys(DAYJS_LOCALE_LOADERS).map((name) => `dayjs/locale/${name}.js`),
        'react-error-boundary',
        // The code highlighter, a dynamic import of src/codeHighlight.ts: the same.
        'shiki',
      ],
    },
    // Under Vitest browser mode the page loads @vite/client, which would try to open
    // the dev HMR websocket below (wss://sphericon.localhost:443 — unreachable in CI) and
    // race the teardown with an unhandled "WebSocket closed without opened" rejection.
    // Disable HMR entirely during tests; keep the Caddy dev config for `make dev`.
    server: process.env.VITEST
      ? { hmr: false }
      : {
          host: true,
          // The mise `frontend` daemon exports FRONTEND_PORT: 5173 in the primary checkout, the
          // worktree's own slot in a linked one.
          port: Number(process.env.FRONTEND_PORT ?? 5173),
          strictPort: true,
          // Transform the entry and its imports at startup, so the dependency optimizer has run when
          // the daemon's readiness check (.mise.toml) asks for /src/main.tsx.
          warmup: { clientFiles: ['./src/main.tsx'] },
          // The dev server listens on every interface (host: true), so it serves only what
          // index.html reaches: the modules it imports and the assets they reference, transitively.
          // Any other file of the checkout is a 403. `strict: 'extended'` (plugin-loaded modules
          // too) refuses @vitejs/plugin-react 6.3's /@react-refresh on the first load. The one
          // directory allowed is the Devtools' fonts (devtoolsAssets).
          fs: { allow: [devtoolsAssets] },
          // The browser's unhandled errors and rejections and its console.error/warn go to this
          // server's log, where the dev stack's errors pane reads them. Vite turns this on by
          // default only when an AI agent runs it, so a `mise run dev` of a person would show none.
          forwardConsole: true,
          // Worktrees are full repo copies and `test:cover` rewrites coverage/ (HTML files
          // Vite treats as pages): watching either triggers spurious full reloads. The patterns are
          // matched against absolute paths, so they start at this checkout's root: a bare
          // `**/.worktrees/**` also matches every file of a linked worktree, which lives under the
          // primary checkout's .worktrees/, and its dev server then sees none of its own edits.
          watch: {
            ignored: ['.worktrees', '.claude/worktrees', 'coverage'].map(
              (dir) => `${import.meta.dirname}/${dir}/**`,
            ),
          },
          // The primary checkout is sphericon.localhost, a linked worktree <dir>.sphericon.localhost.
          allowedHosts: ['.sphericon.localhost'],
          // HMR runs through Caddy's HTTPS origin, so the client connects over wss to the
          // stack's host and Caddy port (SPHERICON_APP_HOST / CADDY_PORT, set in .mise.toml).
          ws: {
            protocol: 'wss',
            host: process.env.SPHERICON_APP_HOST ?? 'sphericon.localhost',
            clientPort: Number(process.env.CADDY_PORT ?? 443),
          },
        },
    test: {
      // Vitest's own default in Browser Mode: a test bounds its clicks (actionTimeout below) and
      // its waits (expect.poll), and still has room for a few of each on a busy machine.
      testTimeout: 15_000,
      // A UI test waits on what the page shows or did (expect.element, expect.poll), never on a
      // delay. A real Chromium on a busy CI runner can take more than a second to render, debounce
      // and answer, so a wait gives up after 5s (within the test's 15s), not the default 1s.
      // A test checks what came out (review rule 12): one that asserts nothing fails.
      expect: { poll: { timeout: 5_000 }, requireAssertions: true },
      // .cache holds the Go module cache, whose dependencies ship their own *.test.* files.
      // typespec/lib's tests compile TypeSpec, which needs node: `mise run test:typespec` runs them.
      exclude: [
        ...configDefaults.exclude,
        '.cache/**',
        '.claude/**',
        '.worktrees/**',
        'typespec/**',
      ],
      // Every test starts from its mocks as declared: what one test made a mock answer, or a spy it
      // put on an object, does not carry into the next.
      mockReset: true,
      restoreMocks: true,
      coverage: {
        provider: 'v8',
        include: [
          'src/**/*.{ts,tsx}',
          'ee/console/**/*.{ts,tsx}',
          'packages/analytics/src/**/*.ts',
          'libs/**/*.{ts,tsx}',
        ],
        // The route files are declarations: the router plugin compiles each into lazy-loading
        // glue whose branches no test calls, and the guards in them delegate to src/guards.ts.
        exclude: [
          '**/generated/**',
          '**/*.test.*',
          'src/test/**',
          'src/main.tsx',
          'src/routes/**',
          'ee/console/routes/**',
          'ee/console/routeTree.gen.ts',
          'src/edition/routeTree.gen.ts',
          // A table of dynamic imports (dayjs locale data); its test loads every one.
          'src/utils/dayjsLocaleLoaders.ts',
        ],
        reporter: ['text-summary', 'html'],
        // The floor is 85% on every metric, so the nightly run catches regressions without flaking on
        // small changes, and without asking a test of every branch: the tests are black-box
        // (review rule 12), not one per detail. Branches are 80%: v8 measures the code React
        // Compiler emits, and its memoization checks (a cache slot compared on every render) count
        // as branches of the source, more than twice as many as its own; 90% of those were
        // covered before the compiler, 83% of all are after it.
        thresholds: { statements: 85, branches: 80, functions: 85, lines: 85 },
      },
      // Coverage, the shard and the reporters are the root's: one map over both projects.
      projects: [
        {
          extends: true,
          test: {
            // The pages, and the logic that needs one: a UI test renders in Chromium with the app's
            // setup (Mantine, i18n, the router, the MSW worker).
            name: 'ui',
            include: ['src/**/*.test.tsx', ...BROWSER_LOGIC],
            setupFiles: ['./src/test/setup.tsx'],
            fileParallelism: !singleProcess,
            browser: browser(),
          },
        },
        editionTests(edition?.directory ?? `${import.meta.dirname}/ee/console`),
        {
          extends: true,
          test: {
            // The logic tests: plain calls in Node, with no page to start.
            name: 'logic',
            include: [
              'src/**/*.test.ts',
              'packages/**/*.test.ts',
              'libs/**/*.test.ts',
              'mise/scripts/**/*.test.ts',
            ],
            exclude: BROWSER_LOGIC,
            environment: 'node',
          },
        },
      ],
    },
  })

export default appConfig()
