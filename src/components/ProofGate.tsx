import { Alert, Button, Stack } from '@mantine/core'
import { startAuthentication } from '@simplewebauthn/browser'
import { useQuery, useMutation } from '@tanstack/react-query'
import type { ComponentProps, ReactElement } from 'react'
import { useTranslation } from 'react-i18next'

import { ErrorText } from '../forms/fields.tsx'
import {
  sitePasskeysCheckChallengeCreate,
  sitePasskeysChecksCreate,
  getSitePasskeysListQueryOptions,
} from '../generated/site-orval/site-passkeys/site-passkeys.ts'
import { useMutationFeedback } from '../hooks/useMutationFeedback.ts'
import { proofDue } from '../utils/proofDue.ts'
import type { ProofStanding } from '../utils/proofDue.ts'
import { isDeclined } from '../utils/webauthn.ts'
import { CurrentPasswordField } from './CurrentPasswordField.tsx'
import { SigninProviders } from './SigninProviders.tsx'

// The browser's side of a fresh Passkey check (ADR 0052): the server's request options, naming
// the User's own Passkeys, go to the authenticator and its answer goes back. The server then
// reissues the session with the check, which counts as the proof for a few minutes.
async function checkPasskey() {
  const begun = await sitePasskeysCheckChallengeCreate()
  const credential = await startAuthentication({ optionsJSON: begun.options })
  return sitePasskeysChecksCreate({ credential: { ...credential } })
}

// The proof a User with no password gives where others type the password: a fresh Passkey check
// when they hold a Passkey, or a fresh sign-in with a provider (ADR 0048, ADR 0052). `hint` says
// which step needs it. A Passkey check keeps the User on the page, and a provider sign-in lands
// back on `returnTo`, either with the proof fresh.
export function IdentityProof({ hint, returnTo }: { hint: string; returnTo: string }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const passkeys = useQuery(getSitePasskeysListQueryOptions())
  const check = useMutation({
    mutationFn: checkPasskey,
    onError: (error) => {
      if (isDeclined(error)) {
        return
      }
      actionFeedback.error(
        error,
        t(($) => $.security.passkeyCheck.errorTitle),
      )
    },
  })
  const canCheck = passkeys.data?.available === true && passkeys.data.items.length > 0

  return (
    <Stack>
      <Alert color="blue" title={t(($) => $.security.proofTitle)}>
        {hint}
      </Alert>
      {canCheck ? (
        <Button onClick={() => check.mutate()} loading={check.isPending}>
          {t(($) => $.security.passkeyCheck.button)}
        </Button>
      ) : null}
      <SigninProviders returnTo={returnTo} separator={false} />
    </Stack>
  )
}

// ProofGate is the one rule of what a step that adds or removes a way to sign in, or makes a
// credential that acts as the User, asks for (ADR 0052, ADR 0176, ADR 0382): a User with a
// password types it in the step's form, a User with none whose
// session holds a fresh proof gives nothing more, and one whose proof is stale gives a fresh one
// first. The step's form gets whether the User is passwordless; `hint` says why the proof is due.
export function ProofGate({
  standing,
  hint,
  returnTo,
  children,
}: {
  standing: ProofStanding
  hint: string
  returnTo: string
  children: (passwordless: boolean) => ReactElement
}) {
  if (proofDue(standing)) {
    return <IdentityProof hint={hint} returnTo={returnTo} />
  }
  return children(!standing.passwordSet)
}

// The current password of a step's form, shown only to a User who has one: it is rendered in the
// form's `currentPassword` field (`form.AppField`). A User with no password sends it blank, which
// the server reads as no password and takes the session's fresh proof instead.
export function ProofPasswordField({
  passwordless,
  ...props
}: { passwordless: boolean } & ComponentProps<typeof CurrentPasswordField>) {
  const { t } = useTranslation()
  // A User with no password types none, but the field stays: a refusal of it still shows.
  return passwordless ? (
    <ErrorText />
  ) : (
    <CurrentPasswordField label={t(($) => $.security.passwordLabel)} {...props} />
  )
}
