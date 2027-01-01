import type { createFormDisplay, FormDisplayContext, FormPage, PublicForm } from './formDisplay.ts'
import { recordVisitPage } from './formHistory.ts'
import type { showFormPreview } from './formPreview.ts'
import { forcedLiveFormID } from './formPreviewLink.ts'
import type { FormPreview } from './formPreviewLink.ts'
import type { TrackerConsent } from './index.ts'

interface FormRuntime {
  createFormDisplay: typeof createFormDisplay
  showFormPreview: typeof showFormPreview
}

async function loadRuntime(origin: string): Promise<FormRuntime> {
  const url = new URL('/forms/display.js', origin)
  return import(/* @vite-ignore */ /* webpackIgnore: true */ url.href)
}

export async function loadFormPreview(
  origin: string,
  key: string,
  preview: FormPreview,
): Promise<void> {
  try {
    const runtime = await loadRuntime(origin)
    await runtime.showFormPreview(origin, key, preview)
  } catch {
    // A preview failure leaves the customer page intact.
  }
}

export function loadFormDisplay(origin: string, key: string, context: FormDisplayContext) {
  let page: FormPage = { startedAt: Date.now(), events: new Set() }
  let visit: ReturnType<typeof recordVisitPage> | undefined
  let forms: PublicForm[] = []
  let expiresAt = 0
  let loading = false
  let update: ReturnType<typeof createFormDisplay> | undefined

  async function load(): Promise<void> {
    loading = true
    try {
      const runtime = await loadRuntime(origin)
      update = runtime.createFormDisplay(origin, key, context)
      reconsider()
    } catch {
      // Retry when the Workspace next reports live forms.
    } finally {
      loading = false
    }
  }

  function reconsider(refreshAudience?: boolean): void {
    if (!forcedLiveFormID() && context.granted() && !page.visit) {
      visit = recordVisitPage(key, context.maskAddress, visit)
      page.visit = visit
    }
    update?.({ forms, expiresAt }, page, refreshAudience)
  }

  return {
    refresh(published: PublicForm[], validUntil: number) {
      forms = published
      expiresAt = validUntil
      reconsider()
      if (!update && !loading && forms.length > 0) {
        void load()
      }
    },
    navigate() {
      page = { startedAt: Date.now(), events: new Set() }
      reconsider()
    },
    track: (action: string) => {
      page.events.add(action)
      if (forms.some((form) => form.rules.event === action)) {
        reconsider()
      }
    },
    consentChanged: (state: TrackerConsent) => {
      if (!context.granted()) {
        page.events.clear()
      }
      if (state === 'denied') {
        delete page.visit
        visit = undefined
      }
      reconsider(true)
    },
    refreshAudience: () => reconsider(true),
  }
}
