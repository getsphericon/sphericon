export interface OAuthOrigin {
  workspaceId: string
  // Where the authorization was started from: the service, and its Connection when one was authorized
  // again. Empty when the state does not say.
  providerId?: string | undefined
  connectionId?: string | undefined
}

const WORKSPACE = /^([1-9][0-9]*)\./
// `<workspace>.<connection or 0>.<nonce>.<provider>`, as StartOAuth writes it
// (internal/domain/sending/connections/oauth.go). The Provider is last, since only its id may hold a dot.
const ORIGIN = /^[1-9][0-9]*\.(0|[1-9][0-9]*)\.[A-Z2-7]+\.([A-Za-z0-9][A-Za-z0-9._-]*)$/

// Where an authorization was started from, as the state of the Provider's callback says. The state is
// whatever the address holds: it only picks one of the frontend's own pages, and the Site API verifies
// all of it before anything is saved. Undefined for a state that names no Workspace.
export function oauthOrigin(state: string | null): OAuthOrigin | undefined {
  const workspaceId = WORKSPACE.exec(state ?? '')?.[1]
  if (!state || !workspaceId) {
    return undefined
  }
  const [, connectionId, providerId] = ORIGIN.exec(state) ?? []
  return {
    workspaceId,
    providerId,
    connectionId: connectionId === '0' ? undefined : connectionId,
  }
}
