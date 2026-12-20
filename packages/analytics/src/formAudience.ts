import type { PublicForm } from './formDisplay.ts'
import { formAudienceGrantCreatePath } from './generated/forms/paths.gen.ts'
import type { FormAudienceGrantInput } from './generated/forms/types.gen.ts'

export function createFormAudience(
  { origin, key }: { origin: string; key: string },
  context: { granted: () => boolean; getVisitorId: () => string | undefined },
  reconsider: () => void,
) {
  let request: AbortController | undefined
  let fingerprint: string | undefined
  let eligible = new Set<string>()

  function invalidate(): void {
    request?.abort()
    fingerprint = undefined
    eligible.clear()
  }

  return {
    invalidate,
    allows(form: PublicForm): boolean {
      if (form.audience === 'everyone') {
        return true
      }
      return context.granted() ? eligible.has(form.id) : form.audience === 'anonymous'
    },
    update(forms: PublicForm[]): void {
      const visitorId = context.getVisitorId()
      const versions = forms
        .filter(({ audience }) => audience !== 'everyone')
        .map(({ version }) => version)
        .toSorted()
      if (!visitorId || versions.length === 0) {
        invalidate()
        return
      }
      const next = JSON.stringify([visitorId, versions])
      if (fingerprint === next) {
        return
      }
      invalidate()
      fingerprint = next
      const controller = new AbortController()
      request = controller
      void read(visitorId, versions, controller.signal)
    },
  }

  async function read(visitorId: string, versions: string[], signal: AbortSignal): Promise<void> {
    try {
      const body: FormAudienceGrantInput = { key, visitorId, versions }
      const response = await fetch(new URL(formAudienceGrantCreatePath, origin), {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(body),
        cache: 'no-store',
        credentials: 'omit',
        referrerPolicy: 'no-referrer',
        signal,
      })
      const ids: unknown = response.ok ? await response.json() : null
      if (
        !signal.aborted &&
        visitorId === context.getVisitorId() &&
        Array.isArray(ids) &&
        ids.every((id): id is string => typeof id === 'string')
      ) {
        eligible = new Set(ids)
        reconsider()
      }
    } catch {
      // A failed request leaves personal audiences ineligible until the next refresh.
    }
  }
}
