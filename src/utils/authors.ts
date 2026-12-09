import type { TFunction } from 'i18next'

import type { Author } from '../generated/site/types.gen.ts'

// authorSentence names an author in one line (ADR 0132): the User, the token, or the User an Agent
// connection acts for. A list shows it on hover over the author's name (authorName).
export function authorSentence(t: TFunction, author: Author): string {
  const user = author.user?.name ?? ''
  const token = author.token?.name ?? ''
  if (author.kind === 'agent_connection') {
    return t(($) => $.review.agentConnection, { user })
  }
  if (author.kind === 'api_token') {
    // A Personal token names its User; the Workspace's API token has none.
    return author.user === undefined
      ? t(($) => $.review.apiToken, { token })
      : t(($) => $.review.personalToken, { token, user })
  }
  return t(($) => $.review.user, { name: user })
}

// authorName is an author's short name for a list: its User's, or the token's for the Workspace's
// API token, which has no User.
export function authorName(author: Author): string {
  return author.user?.name ?? author.token?.name ?? ''
}
