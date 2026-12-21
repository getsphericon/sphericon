import { Alert, Button, Stack } from '@mantine/core'
import { startAuthentication } from '@simplewebauthn/browser'
import { useQuery, useMutation } from '@tanstack/react-query'
import type { ComponentProps, ReactElement } from 'react'
import { useTranslation } from 'react-i18next'

import { SigninProviders } from '../../components/SigninProviders.tsx'
import { ErrorText, PasswordField } from '../../forms/fields.tsx'
import type { SiteSecondFactorStatus } from '../../generated/site-orval/models.ts'
import {
  sitePasskeysCheckChallengeCreate,
  sitePasskeysChecksCreate,
  getSitePasskeysListQueryOptions,
} from '../../generated/site-orval/site-passkeys/site-passkeys.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as securityRoute } from '../../routes/account/security.tsx'
import { isDeclined } from '../../utils/webauthn.ts'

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
// which step needs it. Either proof lands back on the security page with the proof fresh.
function IdentityProof({ hint }: { hint: string }) {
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
      <SigninProviders returnTo={securityRoute.to} separator={false} />
    </Stack>
  )
}

// Where the User stands for a proof, as every list of the security page reports it.
type ProofStanding = Pick<SiteSecondFactorStatus, 'passwordSet' | 'identityProofFresh'>

// ProofGate is the one rule of what a step that adds or removes a way to sign in asks for (ADR
// 0052, ADR 0176): a User with a password types it in the step's form, a User with none whose
// session holds a fresh proof gives nothing more, and one whose proof is stale gives a fresh one
// first. The step's form gets whether the User is passwordless; `hint` says why the proof is due.
export function ProofGate({
  standing,
  hint,
  children,
}: {
  standing: ProofStanding
  hint: string
  children: (passwordless: boolean) => ReactElement
}) {
  const passwordless = !standing.passwordSet
  if (passwordless && !standing.identityProofFresh) {
    return <IdentityProof hint={hint} />
  }
  return children(passwordless)
}

// The current password of a step's form, shown only to a User who has one: it is rendered in the
// form's `currentPassword` field (`form.AppField`). A User with no password sends it blank, which
// the server reads as no password and takes the session's fresh proof instead.
export function ProofPasswordField({
  passwordless,
  ...props
}: { passwordless: boolean } & ComponentProps<typeof PasswordField>) {
  const { t } = useTranslation()
  // A User with no password types none, but the field stays: a refusal of it still shows.
  return passwordless ? (
    <ErrorText />
  ) : (
    <PasswordField label={t(($) => $.security.passwordLabel)} required {...props} />
  )
}
