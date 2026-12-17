import { hasErrorStatus } from '../../utils/apiErrors.ts'

const refusedStatuses = [400, 401, 403, 404, 409, 410, 422, 429]

// A response lost after the server commits is indistinguishable from a request that never arrived.
// The existing create APIs have no replay key, so check the list before offering another write.
export function unconfirmedSaveHandler(onUnconfirmed: (() => void) | undefined) {
  return (error: unknown) => {
    if (!onUnconfirmed || hasErrorStatus(error, refusedStatuses)) {
      return false
    }
    onUnconfirmed()
    return true
  }
}
