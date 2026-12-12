import { Turnstile } from '@marsidev/react-turnstile'
import type { TurnstileInstance } from '@marsidev/react-turnstile'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { InlineHint } from '../components/InlineHint.tsx'
import { signinProvidersOptions } from './signinProvidersOptions.ts'

// What a guarded request is bound to: the widget is rendered with it, and the server accepts the
// token only for the same request (ADR 0237).
export type BotCheckAction = 'sign_up' | 'verification_resend' | 'password_recovery'

// The bot check of a guarded request (ADR 0237): the Turnstile widget, rendered only when the
// Instance has a site key (the public answer the auth pages fetch), and the token it hands in.
// Without a key there is no widget, no script of Cloudflare's, and the request never waits.
//
// `widget` goes in the form, with the reason the submit waits while the check runs (docs/standards/ui.md).
// `body` is the fragment of the request that carries the token, empty while there is none: spread it
// into the body. A token is good for one request, so the form calls `reset()` after any refusal: it
// drops the token and renders the check again. `ready` is false until a token is in hand, which the
// submit waits for.
export function useBotCheck(action: BotCheckAction) {
  const { t } = useTranslation()
  const siteKey = useSuspenseQuery(signinProvidersOptions()).data.turnstileSiteKey
  const [token, setToken] = useState<string>()
  const instance = useRef<TurnstileInstance>(null)

  const widget = siteKey ? (
    <>
      <Turnstile
        ref={instance}
        siteKey={siteKey}
        // Hidden unless Cloudflare needs the person to do something: most people see nothing.
        options={{ action, appearance: 'interaction-only' }}
        onSuccess={setToken}
        onExpire={() => {
          setToken(undefined)
        }}
        onError={() => {
          setToken(undefined)
        }}
      />
      {token === undefined && <InlineHint>{t(($) => $.botCheck.checking)}</InlineHint>}
    </>
  ) : null

  return {
    widget,
    // A generated optional field is `exactOptional`: it is left out, not set to undefined.
    body: token === undefined ? {} : { turnstileToken: token },
    ready: !siteKey || token !== undefined,
    reset: () => {
      setToken(undefined)
      instance.current?.reset()
    },
  }
}
