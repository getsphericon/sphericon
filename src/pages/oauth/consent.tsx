import { Alert, Badge, Button, Group, Loader, Paper, Stack, Text, ThemeIcon } from '@mantine/core'
import { IconAlertTriangle } from '@tabler/icons-react'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQueries } from '@tanstack/react-query'
import { useLocation } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { ApiErrorAlert } from '../../components/ApiErrorAlert.tsx'
import { CenteredLayout } from '../../components/CenteredLayout.tsx'
import { Icon } from '../../components/Icon.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { IdentityProof, ProofPasswordField } from '../../components/ProofGate.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { chosen } from '../../forms/chosen.ts'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { useSubmitActions } from '../../forms/useSubmitActions.ts'
import { SiteOAuthConsentBody as zSiteOAuthConsentBody } from '../../generated/site-orval/forms.ts'
import { GrantableScope, OrganizationRole } from '../../generated/site-orval/models.ts'
import type {
  SiteOAuthAuthorizationRequest,
  SiteOAuthConsentInput,
  SiteUserResource,
  SiteWorkspaceResource,
} from '../../generated/site-orval/models.ts'
import {
  getSiteOAuthDescribeSuspenseQueryOptions,
  useSiteOAuthConsent,
  useSiteOAuthDenialsCreate,
} from '../../generated/site-orval/site-oauth/site-oauth.ts'
import { getSitePasskeysListSuspenseQueryOptions } from '../../generated/site-orval/site-passkeys/site-passkeys.ts'
import { getSiteUserGetMeSuspenseQueryOptions } from '../../generated/site-orval/site-user/site-user.ts'
import { getSiteWorkspacesListSuspenseQueryOptions } from '../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as oauthConsentRoute } from '../../routes/oauth/consent.tsx'
import { isPermissionRequiredError, isSecondFactorRequiredError } from '../../utils/apiErrors.ts'
import { can } from '../../utils/permissions.ts'
import { proofDue } from '../../utils/proofDue.ts'

// The authorization request exactly as the OAuth client sent it (the backend's
// /oauth/authorize hands the browser here with the same query string).
export type ConsentRequest = Required<
  Pick<SiteOAuthConsentInput, 'clientId' | 'redirectUri' | 'codeChallenge' | 'state' | 'scope'>
>

export function OAuthConsentPage() {
  const search = oauthConsentRoute.useSearch()
  return (
    <OAuthConsent
      request={{
        // A part the client left out is empty, which the server refuses to describe.
        clientId: search.client_id ?? '',
        redirectUri: search.redirect_uri ?? '',
        codeChallenge: search.code_challenge ?? '',
        state: search.state ?? '',
        scope: search.scope ?? '',
      }}
    />
  )
}

// An Organization in the picker, told apart from a Workspace: their ids overlap.
const ORGANIZATION = 'organization:'

// OAuthConsent asks the signed-in user whether an MCP client (claude.ai
// connector, ...) may act on one of their workspaces, or, for an Organization Owner, on an
// organization of theirs (ADR 0412). Consenting makes the backend
// mint a one-time code; the browser is then sent back to the client. Any member may
// consent, but only the scopes their Role may grant in the chosen workspace (ADR 0061):
// the screen offers no other and sends only those, and the server refuses the rest.
export function OAuthConsent({ request }: { request: ConsentRequest }) {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={
        <CenteredLayout maw={480} align="center">
          <Loader />
        </CenteredLayout>
      }
      errorTitle={t(($) => $.oauthConsent.errorTitle)}
      // A request the server will not describe cannot be granted: it is shown as invalid.
      renderError={() => (
        <CenteredLayout maw={480}>
          <Alert color="red" title={t(($) => $.oauthConsent.errorTitle)}>
            {t(($) => $.oauthConsent.invalid)}
          </Alert>
        </CenteredLayout>
      )}
    >
      <ConsentForm request={request} />
    </QueryBoundary>
  )
}

// What the picker offers: the User's workspaces, and the organizations they own, since only an
// Organization Owner may connect an agent to one.
function targetOptions(workspaces: SiteWorkspaceResource[], me: SiteUserResource) {
  return {
    workspaceOptions: workspaces.map((w) => ({ value: w.id, label: w.name })),
    organizationOptions: me.organizations
      .filter(({ role }) => role === OrganizationRole.owner)
      .map((o) => ({ value: ORGANIZATION + o.id, label: o.name })),
  }
}

// The scopes the choice grants. A scope whose Permission the User's Role lacks in the chosen
// workspace is not offered. A connection to an organization takes the organization's scopes,
// whatever the app asked for, and has no opt-in.
function grantedIn(
  info: SiteOAuthAuthorizationRequest,
  workspace: SiteWorkspaceResource | undefined,
  ofOrganization: boolean,
) {
  if (ofOrganization) {
    return { scopes: info.organizationScopes, sendScopes: [], setupScopes: [] }
  }
  const grantable = <S extends string>(scopes: S[]) =>
    scopes.filter((scope) => {
      const needed = info.requiredPermissions[scope]
      return needed === undefined || can(workspace, needed)
    })
  return {
    scopes: grantable(info.scopes),
    sendScopes: grantable(info.sendScopes),
    setupScopes: grantable(info.setupScopes),
  }
}

// What the person decides (ADR 0203): the workspace or organization, none while they have none, the
// opt-ins and the password that proves who approves (ADR 0382). The rest of the decision is the request as the client sent it, the scopes the chosen
// workspace lets them grant, and the action, Allow or Deny.
const decisionSchema = zSiteOAuthConsentBody
  .pick({ allowSend: true, allowPersistentApproval: true, allowSetup: true })
  // A User with no password holds it blank, which the server reads as none.
  .extend({
    // A workspace's id, or an organization's behind ORGANIZATION. Named as the wire names a
    // workspace, so that a refusal of it shows under the picker (ADR 0206).
    workspaceId: chosen(z.string()),
    currentPassword: z.string(),
  })
type DecisionValues = z.input<typeof decisionSchema>

// The member of a decision that names what was chosen.
function chosenTarget(target: string) {
  return target.startsWith(ORGANIZATION)
    ? { organizationId: target.slice(ORGANIZATION.length) }
    : { workspaceId: target }
}

// The second write of the form: Deny. Allow is its plain submit.
interface DecisionAction {
  action: 'deny'
}

function ConsentForm({ request }: { request: ConsentRequest }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()

  // Where a provider sign-in lands back to: this screen with the request intact.
  const href = useLocation({ select: (location) => location.href })
  const [{ data: info }, { data: workspaces }, { data: standing }, { data: me }] =
    useSuspenseQueries({
      queries: [
        {
          ...getSiteOAuthDescribeSuspenseQueryOptions({
            clientId: request.clientId,
            redirectUri: request.redirectUri,
            scope: request.scope,
          }),
          retry: false,
        },
        getSiteWorkspacesListSuspenseQueryOptions(),
        getSitePasskeysListSuspenseQueryOptions(),
        getSiteUserGetMeSuspenseQueryOptions(),
      ],
    })
  const { workspaceOptions, organizationOptions } = targetOptions(workspaces, me)

  const start: DecisionValues = {
    workspaceId: workspaceOptions[0]?.value ?? organizationOptions[0]?.value ?? null,
    allowSend: false,
    allowPersistentApproval: false,
    allowSetup: false,
    currentPassword: '',
  }
  const submits = useSubmitActions<DecisionAction>()
  const form = useAppForm({
    defaultValues: start,
    validators: {
      onDynamic: decisionSchema,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(
          formApi,
          submits.run(async () => consentWith(value)),
        ),
    },
  })
  submits.handle(async () => denyWith(form.state.values))

  const mutation = {
    onSuccess: (data: { redirectUrl: string }) => window.location.assign(data.redirectUrl),
    onError: (error: unknown) => {
      // The Role's refusal is the alert above the buttons.
      if (!isPermissionRequiredError(error)) {
        actionFeedback.error(
          error,
          t(($) => $.oauthConsent.errorTitle),
          form,
        )
      }
    },
  }
  const consent = useSiteOAuthConsent({ mutation })
  const deny = useSiteOAuthDenialsCreate({ mutation })
  const pending = consent.isPending || deny.isPending
  const refusals = [consent.error, deny.error]
  const forbidden = refusals.some((error) => isPermissionRequiredError(error))
  // The feedback leaves this refusal to the enrollment screen of a Workspace's pages, which this
  // page is not one of.
  const withheld = refusals.find((error) => isSecondFactorRequiredError(error))
  const unproven = proofDue(standing)

  const options =
    organizationOptions.length === 0
      ? workspaceOptions
      : [
          { group: t(($) => $.oauthConsent.workspacesGroup), items: workspaceOptions },
          { group: t(($) => $.oauthConsent.organizationsGroup), items: organizationOptions },
        ]
  const selected = useSelector(form.store, (state) => state.values.workspaceId)
  const ofOrganization = selected?.startsWith(ORGANIZATION) === true
  const sending = useSelector(form.store, (state) => state.values.allowSend === true)
  const workspace = workspaces.find((w) => w.id === selected)
  const { scopes, sendScopes, setupScopes } = grantedIn(info, workspace, ofOrganization)
  const offered = [...scopes, ...sendScopes, ...setupScopes]

  async function consentWith(value: DecisionValues) {
    if (value.workspaceId === null) {
      return
    }
    await consent.mutateAsync({
      data: {
        ...request,
        scope: value.workspaceId.startsWith(ORGANIZATION) ? request.scope : offered.join(' '),
        ...chosenTarget(value.workspaceId),
        allowSend: value.allowSend === true,
        allowPersistentApproval: value.allowPersistentApproval === true,
        allowSetup: value.allowSetup === true,
        currentPassword: value.currentPassword,
      },
    })
  }

  async function denyWith(value: DecisionValues) {
    if (value.workspaceId === null) {
      return
    }
    await deny.mutateAsync({
      data: {
        clientId: request.clientId,
        redirectUri: request.redirectUri,
        state: request.state,
        ...chosenTarget(value.workspaceId),
      },
    })
  }

  return (
    <CenteredLayout maw={480}>
      <SaveForm form={form} pending={pending}>
        <Stack>
          <PageHeader title={t(($) => $.oauthConsent.title, { client: info.clientName })} />
          <Text>
            {ofOrganization
              ? t(($) => $.oauthConsent.organizationIntro, { client: info.clientName })
              : t(($) => $.oauthConsent.intro, { client: info.clientName })}
          </Text>
          {info.clientHost ? (
            <Text size="sm" c="dimmed">
              {t(($) => $.oauthConsent.clientHost, { host: info.clientHost })}
            </Text>
          ) : null}
          {/* A client names itself, so where the User is sent back is what tells who is asking. */}
          <Text size="sm">
            {t(($) => $.oauthConsent.redirectHost, { host: new URL(info.redirectUri).host })}
          </Text>

          {info.localRedirect ? (
            <Alert color="yellow" title={t(($) => $.oauthConsent.localhostTitle)}>
              {t(($) => $.oauthConsent.localhostDescription)}
            </Alert>
          ) : null}

          <form.AppField name="workspaceId">
            {(f) => (
              <f.SelectField
                label={
                  organizationOptions.length === 0
                    ? t(($) => $.oauthConsent.workspaceLabel)
                    : t(($) => $.oauthConsent.targetLabel)
                }
                data={options}
                allowDeselect={false}
              />
            )}
          </form.AppField>

          <Paper withBorder p="md">
            <Stack gap="xs">
              <Text variant="strong">{t(($) => $.oauthConsent.scopesTitle)}</Text>
              <Group gap="xs">
                {scopes.map((scope) => (
                  <Badge key={scope} variant="light">
                    {scope}
                  </Badge>
                ))}
              </Group>
              {/* A Contact, a message sent to one and an Event of one hand personal data to the agent and its provider (ADR 0132). */}
              {scopes.some(
                (scope) =>
                  scope === GrantableScope['contacts:read'] ||
                  scope === GrantableScope['messages:read'] ||
                  scope === GrantableScope['events:read'],
              ) ? (
                <Group gap="xs" wrap="nowrap" align="flex-start">
                  <ThemeIcon variant="light" color="yellow" size="sm">
                    <Icon icon={IconAlertTriangle} />
                  </ThemeIcon>
                  <Text size="sm">{t(($) => $.oauthConsent.contactsReadWarning)}</Text>
                </Group>
              ) : null}
            </Stack>
          </Paper>

          {sendScopes.length > 0 ? (
            <Alert color="yellow" title={t(($) => $.oauthConsent.sendTitle)}>
              <Stack gap="xs">
                <form.AppField
                  name="allowSend"
                  listeners={{
                    onChange: ({ value }) => {
                      if (value !== true) {
                        form.setFieldValue('allowPersistentApproval', false)
                      }
                    },
                  }}
                >
                  {(f) => (
                    <f.CheckboxField
                      label={t(($) => $.oauthConsent.sendCheckbox, {
                        scopes: sendScopes,
                      })}
                      description={t(($) => $.oauthConsent.sendDescription)}
                    />
                  )}
                </form.AppField>
                {/* A Persistent approval (ADR 0365), which means nothing without sending. */}
                <form.AppField name="allowPersistentApproval">
                  {(f) => (
                    <f.CheckboxField
                      pl="xl"
                      disabled={!sending}
                      label={t(($) => $.oauthConsent.persistentApprovalCheckbox)}
                      description={t(($) => $.oauthConsent.persistentApprovalDescription)}
                    />
                  )}
                </form.AppField>
              </Stack>
            </Alert>
          ) : null}

          {setupScopes.length > 0 ? (
            <Alert color="yellow" title={t(($) => $.oauthConsent.setupTitle)}>
              <Stack gap="xs">
                <Text size="sm">{t(($) => $.oauthConsent.setupDescription)}</Text>
                <form.AppField name="allowSetup">
                  {(f) => (
                    <f.CheckboxField
                      label={t(($) => $.oauthConsent.setupCheckbox, {
                        scopes: setupScopes,
                      })}
                    />
                  )}
                </form.AppField>
              </Stack>
            </Alert>
          ) : null}

          {workspace && offered.length === 0 ? (
            <Alert color="yellow">{t(($) => $.oauthConsent.nothingToGrant)}</Alert>
          ) : null}

          {forbidden ? (
            <Alert color="red" title={t(($) => $.oauthConsent.errorTitle)}>
              {t(($) => $.oauthConsent.forbidden)}
            </Alert>
          ) : null}

          {withheld ? (
            <ApiErrorAlert error={withheld} title={t(($) => $.oauthConsent.errorTitle)} />
          ) : null}

          {unproven ? (
            <IdentityProof hint={t(($) => $.oauthConsent.providerLoginHint)} returnTo={href} />
          ) : (
            <form.AppField name="currentPassword">
              {() => <ProofPasswordField passwordless={!standing.passwordSet} />}
            </form.AppField>
          )}

          {/* Allow waits for a scope the role may grant, which the alert above explains. */}
          <Group justify="flex-end">
            <Button variant="default" onClick={() => void submits.submit(form, { action: 'deny' })}>
              {t(($) => $.oauthConsent.deny)}
            </Button>
            <Button type="submit" loading={pending} disabled={offered.length === 0 || unproven}>
              {t(($) => $.oauthConsent.allow)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
    </CenteredLayout>
  )
}
