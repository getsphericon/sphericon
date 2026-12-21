import { getSiteAuthSignInProvidersListQueryOptions } from '../generated/site-orval/site-auth/site-auth.ts'

// The public answer the auth pages fetch: the Sign-in provider buttons, whether sign-up is open and
// the bot check's site key. A Staff member's closing of sign-up must show at once (ADR 0237), so
// this read is never fresh: the 30 s the rest of the app reuses a read for (queryClient.ts) would
// keep offering a sign-up form the server already refuses.
export function signinProvidersOptions(): ReturnType<
  typeof getSiteAuthSignInProvidersListQueryOptions
> {
  return { ...getSiteAuthSignInProvidersListQueryOptions(), staleTime: 0 }
}
