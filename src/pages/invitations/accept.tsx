import { Alert, Button, Divider, List, Loader, Stack, Text } from '@mantine/core'
import { usePrefetchQuery, useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { useLocation, useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { AccountUsername } from '../../components/AccountUsername.tsx'
import { CenteredLayout } from '../../components/CenteredLayout.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { ButtonLink } from '../../components/RouterLink.tsx'
import { SigninProviders } from '../../components/SigninProviders.tsx'
import { SignupItemFields } from '../../components/SignupItemFields.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { SiteAcceptInvitationInput as zSiteAcceptInvitationInput } from '../../generated/site-orval/forms.ts'
import {
  getSitePublicInvitationsLookupSuspenseQueryOptions,
  useSitePublicInvitationsAccept,
} from '../../generated/site-orval/site-invitations/site-invitations.ts'
import { getSiteSignUpItemsListSuspenseQueryOptions } from '../../generated/site-orval/site-sign-up-items/site-sign-up-items.ts'
import { getSiteWorkspacesListSuspenseQueryOptions } from '../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { useNotify } from '../../hooks/useNotify.ts'
import { useRoleLabels } from '../../hooks/useRoleLabels.ts'
import { useStillHere } from '../../hooks/useStillHere.ts'
import { Route as indexRoute } from '../../routes/index.tsx'
import { Route as acceptInvitationRoute } from '../../routes/invitations/$token.tsx'
import { Route as loginRoute } from '../../routes/sign-in.tsx'
import { blankAnswers } from '../../utils/signupItems.ts'

// The accept input of an invitee who sets up an account, as the form holds it: a name, a password
// and the answers to the Sign-up items, all of them always there.
const setUpAccount = zSiteAcceptInvitationInput.required()
type SetUpValues = z.input<typeof setUpAccount>

// InvitationLoading shows while the invitation is looked up and the session probed.
function InvitationLoading() {
  const { t } = useTranslation()
  return (
    <CenteredLayout maw={420} align="center">
      <Loader />
      <Text c="dimmed">{t(($) => $.acceptInvitation.loading)}</Text>
    </CenteredLayout>
  )
}

// The reads of the page that do not depend on each other. The invitation is looked up with
// `retry: false`, as is the session probe (a refused probe means signed out).
const lookupOptions = (token: string) => ({
  ...getSitePublicInvitationsLookupSuspenseQueryOptions(token),
  retry: false,
})
const sessionOptions = () => ({ ...getSiteWorkspacesListSuspenseQueryOptions(), retry: false })

export function AcceptInvitationPage() {
  const { t } = useTranslation()
  const { token } = acceptInvitationRoute.useParams()
  // All three start with the page, before the boundary below waits for the first of them.
  usePrefetchQuery(lookupOptions(token))
  usePrefetchQuery(sessionOptions())
  usePrefetchQuery(getSiteSignUpItemsListSuspenseQueryOptions())

  return (
    <QueryBoundary
      fallback={<InvitationLoading />}
      errorTitle={t(($) => $.acceptInvitation.errorTitle)}
      // An invitation that cannot be looked up is unknown, revoked or expired, all alike.
      renderError={() => (
        <CenteredLayout maw={420}>
          <Alert color="red" title={t(($) => $.acceptInvitation.errorTitle)}>
            {t(($) => $.acceptInvitation.invalid)}
          </Alert>
        </CenteredLayout>
      )}
    >
      <AcceptInvitation />
    </QueryBoundary>
  )
}

function AcceptInvitation() {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const roleLabels = useRoleLabels()
  const notify = useNotify()
  const navigate = useNavigate()
  const stillHere = useStillHere()
  const { token } = acceptInvitationRoute.useParams()
  const location = useLocation()
  // Set when the server's provider callback sent the person back here without joining.
  const { error: signinError } = acceptInvitationRoute.useSearch()

  const invite = useSuspenseQuery(lookupOptions(token)).data

  // The lookup says nothing about whether the address has an account (ADR 0031), so the
  // page offers both ways in: set up an account, or join with the session of the account
  // that already holds the address. Probe the session to know which of the two to show. A
  // refused probe means signed out, not a failure, so it stays out of the boundary.
  const session = useQuery(sessionOptions())

  // The Sign-up items in effect (ADR 0062), asked only of an invitee who sets up an account:
  // consent follows an existing User, so joining with a session answers none.
  const { items } = useSuspenseQuery(getSiteSignUpItemsListSuspenseQueryOptions()).data
  const blank: SetUpValues = { name: '', password: '', signupItems: blankAnswers(items) }
  const form = useAppForm({
    defaultValues: blank,
    validators: {
      onDynamic: setUpAccount,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, accept(value)),
    },
  })

  // What accepting said, by what was joined and whether a sign-in is still to come.
  const billing = invite.billingOrganizationName !== null
  const messages = billing
    ? {
        joined: t(($) => $.acceptInvitation.billingJoinedMessage),
        signIn: t(($) => $.acceptInvitation.billingSuccessMessage),
      }
    : {
        joined: t(($) => $.acceptInvitation.joinedMessage),
        signIn: t(($) => $.acceptInvitation.successMessage),
      }

  const mutation = useSitePublicInvitationsAccept({
    mutation: {
      onSuccess: (_data, variables) => {
        const joined = Object.keys(variables.data).length === 0
        notify({
          outcome: 'success',
          title: t(($) => $.acceptInvitation.successTitle),
          message: joined ? messages.joined : messages.signIn,
        })
        if (stillHere()) {
          void navigate({ to: joined ? indexRoute.to : loginRoute.to })
        }
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.acceptInvitation.errorTitle),
          form,
        ),
    },
  })

  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function accept(body: SetUpValues) {
    await mutation.mutateAsync({ token, data: body })
  }

  if (session.isLoading) {
    return <InvitationLoading />
  }

  const signedIn = session.isSuccess

  const intro = () => {
    if (invite.billingOrganizationName !== null) {
      return t(($) => $.acceptInvitation.billingIntro, {
        organization: invite.billingOrganizationName,
      })
    }
    return invite.workspaces.length === 1
      ? t(($) => $.acceptInvitation.intro, { workspace: invite.workspaces[0]?.name ?? '' })
      : t(($) => $.acceptInvitation.introMany)
  }

  return (
    <CenteredLayout maw={420}>
      <PageHeader title={t(($) => $.acceptInvitation.title)} />
      <Text>{intro()}</Text>
      <List>
        {invite.workspaces.map(({ name, role }, index) => (
          // A name is not unique and the list is never reordered, so the position is what tells.
          // oxlint-disable-next-line react/no-array-index-key
          <List.Item key={`${index} ${name}`}>
            {t(($) => $.acceptInvitation.workspaceRole, {
              workspace: name,
              role: roleLabels[role],
            })}
          </List.Item>
        ))}
      </List>
      <Text c="dimmed" size="sm">
        {invite.email}
      </Text>

      {signinError ? (
        <Alert color="red" title={t(($) => $.signin.errorTitle)}>
          {t(($) => $.signin.errors[signinError])}
        </Alert>
      ) : null}

      <SigninProviders invitation={token} />

      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <form.AppField name="name">
            {(field) => (
              <field.TextField
                label={t(($) => $.acceptInvitation.nameLabel)}
                autoComplete="name"
                required
              />
            )}
          </form.AppField>
          <AccountUsername email={invite.email} />
          <form.AppField name="password">
            {(field) => (
              <field.PasswordField
                label={t(($) => $.acceptInvitation.passwordLabel)}
                autoComplete="new-password"
                required
              />
            )}
          </form.AppField>
          <SignupItemFields form={form} fields={{ signupItems: 'signupItems' }} items={items} />
          <Button type="submit" loading={mutation.isPending}>
            {t(($) => $.acceptInvitation.acceptButton)}
          </Button>
        </Stack>
      </SaveForm>

      <Divider label={t(($) => $.acceptInvitation.haveAccount)} labelPosition="center" />
      {signedIn ? (
        <Button
          variant="default"
          loading={mutation.isPending}
          onClick={() => mutation.mutate({ token, data: {} })}
        >
          {invite.billingOrganizationName === null
            ? t(($) => $.acceptInvitation.acceptExistingButton)
            : t(($) => $.acceptInvitation.acceptButton)}
        </Button>
      ) : (
        <ButtonLink variant="default" to={loginRoute.to} search={{ redirect: location.href }}>
          {t(($) => $.acceptInvitation.signInButton)}
        </ButtonLink>
      )}
    </CenteredLayout>
  )
}
