import type { FormDisplayContext } from './formDisplay.ts'
import { observeFormNavigation } from './formNavigation.ts'
import { formConfigReadPath } from './generated/forms/paths.gen.ts'
import type { FormConfig } from './generated/forms/types.gen.ts'
import type { TrackerConfig } from './index.ts'
import { loadFormDisplay } from './loadFormDisplay.ts'

const POLICY_LIFETIME_MS = 60_000
const POLICY_TIMEOUT_MS = 5000
const RETRY_BASE_MS = 1000

export function formOrigin(config: TrackerConfig, scriptOrigin: string | undefined): string {
  return config.formUrl || scriptOrigin || config.baseUrl || window.location.origin
}

// The Form host serves one cacheable configuration for the tracker and the lazy form display code.
export function observeWorkspaceConfig(
  config: TrackerConfig,
  scriptOrigin: string | undefined,
  context: FormDisplayContext & {
    apply: (policy: FormConfig | null, expiresAt: number) => void
    suspend: () => void
  },
) {
  const origin = formOrigin(config, scriptOrigin)
  const display = loadFormDisplay(origin, config.collectKey, context)
  let timer: number | undefined
  let loading = false
  let nextCheck = 0
  let retryDelay = RETRY_BASE_MS

  const check = () => {
    window.clearTimeout(timer)
    if (loading) {
      return
    }
    const remaining = nextCheck - Date.now()
    if (remaining > 0) {
      timer = window.setTimeout(check, remaining)
      return
    }
    context.suspend()
    display.refresh([], 0)
    if (document.visibilityState === 'visible') {
      void load('no-cache')
    }
  }

  async function load(cache: RequestCache): Promise<void> {
    loading = true
    const request = new AbortController()
    const fail = () => {
      loading = false
      nextCheck = Date.now() + retryDelay
      retryDelay = Math.min(retryDelay * 2, POLICY_LIFETIME_MS)
      context.apply(null, 0)
      check()
    }
    const timeout = window.setTimeout(() => {
      request.abort()
      fail()
    }, POLICY_TIMEOUT_MS)
    try {
      const url = new URL(formConfigReadPath, origin)
      url.searchParams.set('key', config.collectKey)
      // The browser revalidates the cached ETag and supplies the cached body on HTTP 304.
      const response = await fetch(url, {
        cache,
        credentials: 'omit',
        referrerPolicy: 'no-referrer',
        signal: request.signal,
      })
      const receivedAt = Date.now()
      // Date accounts for time in the browser's own cache. Age includes time in shared caches.
      const date = Date.parse(response.headers.get('Date') ?? '')
      const age = Number(response.headers.get('Age')) * 1000
      const cacheAge = Math.max(age || 0, receivedAt - date || 0)
      const expiresAt = receivedAt + POLICY_LIFETIME_MS - cacheAge
      const policy: FormConfig | null = response.ok ? await response.json() : null
      if (request.signal.aborted) {
        return
      }
      if (
        typeof policy?.requireTrackerConsent !== 'boolean' ||
        !Array.isArray(policy.forms) ||
        expiresAt <= Date.now()
      ) {
        fail()
        return
      }
      retryDelay = RETRY_BASE_MS
      nextCheck = expiresAt
      loading = false
      context.apply(policy, expiresAt)
      display.refresh(policy.forms, expiresAt)
      check()
    } catch {
      if (!request.signal.aborted) {
        fail()
      }
    } finally {
      window.clearTimeout(timeout)
    }
  }

  document.addEventListener('visibilitychange', check)
  window.addEventListener('pageshow', check)
  observeFormNavigation(() => {
    display.navigate()
    check()
  })
  void load('default')
  return {
    check,
    track: display.track,
    consentChanged: display.consentChanged,
    refreshAudience: display.refreshAudience,
  }
}
