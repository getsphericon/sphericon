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
      const response = await client.formAudienceGrantCreate(
        { key, visitorId, versions },
        { cache: 'no-store', signal },
      )
      const ids = response.status === 200 ? response.data : null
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
