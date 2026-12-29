import { formClient } from './formClient.ts'
import type { PublicForm } from './formDisplay.ts'

export function createFormAudience(
  { origin, key }: { origin: string; key: string },
  context: { granted: () => boolean; getVisitorId: () => string | undefined },
  reconsider: () => void,
) {
  const client = formClient(origin)
  let request: AbortController | undefined
  let fingerprint: string | undefined
  let eligible = new Set<string>()

  function invalidate(): void {
    request?.abort()
    request = undefined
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
    // Whether the answer for a personal audience is on its way.
    pending(form: PublicForm): boolean {
      return form.audience !== 'everyone' && request !== undefined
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
    let ids: unknown
    try {
      const response = await client.formAudienceGrantCreate(
        { key, visitorId, versions },
        { cache: 'no-store', signal },
      )
      ids = response.status === 200 ? response.data : null
    } catch {
      // Handled below, with an answer refused.
    }
    if (signal.aborted) {
      return
    }
    request = undefined
    // Without an answer for this Visitor, personal audiences stay ineligible until the next refresh asks
    // again: a refresh under way has no Visitor.
    if (
      visitorId === context.getVisitorId() &&
      Array.isArray(ids) &&
      ids.every((id): id is string => typeof id === 'string')
    ) {
      eligible = new Set(ids)
    } else {
      fingerprint = undefined
    }
    reconsider()
  }
}
