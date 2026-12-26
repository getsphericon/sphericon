import * as z from 'zod'

// The settings page a return leads to, where it is not the Provider's page among Data sources.
const accountPage = z.enum(['adPlatforms'])

export type AccountPage = z.infer<typeof accountPage>

const storeAttempt = z.object({
  state: z.string(),
  providerId: z.string(),
  page: accountPage.optional(),
  draft: z.object({ name: z.string(), account: z.string() }).optional(),
})

function storageKey(workspaceId: string) {
  return `store-oauth:${workspaceId}`
}

// Remember the page and form in this tab across the Provider redirect. The Site API still owns
// OAuth validation. No credentials or authorization codes are saved here.
export function rememberStoreOAuth(
  workspaceId: string,
  authorizationUrl: string,
  origin: Omit<z.infer<typeof storeAttempt>, 'state'>,
) {
  const state = new URL(authorizationUrl).searchParams.get('state')
  if (state) {
    try {
      sessionStorage.setItem(storageKey(workspaceId), JSON.stringify({ ...origin, state }))
    } catch {
      // A browser that disallows storage can still complete the Provider redirect.
    }
  }
}

export function readStoreOAuth(workspaceId: string) {
  try {
    const stored = sessionStorage.getItem(storageKey(workspaceId))
    return stored ? storeAttempt.safeParse(JSON.parse(stored)).data : undefined
  } catch {
    return undefined
  }
}

export function clearStoreOAuth(workspaceId: string) {
  try {
    sessionStorage.removeItem(storageKey(workspaceId))
  } catch {
    // Storage may have been disabled during authorization.
  }
}
