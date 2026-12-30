import * as z from 'zod'

const oauthDraft = z.object({
  state: z.string(),
  providerId: z.string(),
  draft: z.object({ name: z.string(), account: z.string() }),
})

export type OAuthDraft = z.infer<typeof oauthDraft>['draft']

function storageKey(workspaceId: string) {
  return `oauth-draft:${workspaceId}`
}

// Keeps in this tab what was typed for a new Connection, across the Provider redirect, so that a
// return without an authorization does not ask for it again. Where the return leads is in the
// state. No credentials or authorization codes are saved here.
export function rememberOAuthDraft(
  workspaceId: string,
  authorizationUrl: string,
  typed: Omit<z.infer<typeof oauthDraft>, 'state'>,
) {
  const state = new URL(authorizationUrl).searchParams.get('state')
  if (state) {
    try {
      sessionStorage.setItem(storageKey(workspaceId), JSON.stringify({ ...typed, state }))
    } catch {
      // A browser that disallows storage can still complete the Provider redirect.
    }
  }
}

export function readOAuthDraft(workspaceId: string) {
  try {
    const stored = sessionStorage.getItem(storageKey(workspaceId))
    return stored ? oauthDraft.safeParse(JSON.parse(stored)).data : undefined
  } catch {
    return undefined
  }
}

export function clearOAuthDraft(workspaceId: string) {
  try {
    sessionStorage.removeItem(storageKey(workspaceId))
  } catch {
    // Storage may have been disabled during authorization.
  }
}
