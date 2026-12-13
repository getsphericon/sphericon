import { Alert, Badge, Button, Group, Loader, Paper, Stack, Text, ThemeIcon } from '@mantine/core'
import { IconAlertTriangle } from '@tabler/icons-react'
import { useSelector } from '@tanstack/react-form'
import { useMutation, useSuspenseQueries } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { CenteredLayout } from '../../components/CenteredLayout.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { chosen } from '../../forms/chosen.ts'
import { placeRefusals, refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { useSubmitActions } from '../../forms/useSubmitActions.ts'
import {
  siteOAuthDecideMutation,
  siteOAuthDescribeOptions,
  siteWorkspacesListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import { GrantableScope } from '../../generated/site/types.gen.ts'
import type { SiteOAuthDecisionInput } from '../../generated/site/types.gen.ts'
import { zSiteOAuthDecideBody } from '../../generated/site/zod.gen.ts'
import { useNotify } from '../../hooks/useNotify.ts'
import { Route as oauthConsentRoute } from '../../routes/oauth/consent.tsx'
import { getApiErrorMessage, isForbiddenError } from '../../utils/apiErrors.ts'
import { can } from '../../utils/permissions.ts'

// The authorization request exactly as the OAuth client sent it (the backend's
// /oauth/authorize hands the browser here with the same query string).
export type ConsentRequest = Required<
  Pick<SiteOAuthDecisionInput, 'clientId' | 'redirectUri' | 'codeChallenge' | 'state' | 'scope'>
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

// OAuthConsent asks the signed-in user whether an MCP client (claude.ai
// connector, ...) may act on one of their workspaces. Approving makes the backend
// mint a one-time code; the browser is then sent back to the client. Any member may
// approve, but only the scopes their Role may grant in the chosen workspace (ADR 0061):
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

// What the person decides (ADR 0203): the workspace, none while they have none, and the two
// opt-ins. The rest of the decision is the request as the client sent it, the scopes the chosen
// workspace lets them grant, and the action, Allow or Deny.
const decisionSchema = zSiteOAuthDecideBody
  .pick({ workspaceId: true, allowSend: true, allowSetup: true })
  .extend({ workspaceId: chosen(zSiteOAuthDecideBody.shape.workspaceId) })
type DecisionValues = z.input<typeof decisionSchema>

// The second write of the form: Deny. Allow is its plain submit.
interface DecisionAction {
  action: 'deny'
}

function ConsentForm({ request }: { request: ConsentRequest }) {
  const { t } = useTranslation()
  const notify = useNotify()

  const [{ data: info }, { data: workspaces }] = useSuspenseQueries({
    queries: [
      {
        ...siteOAuthDescribeOptions({
          query: {
            clientId: request.clientId,
            redirectUri: request.redirectUri,
            scope: request.scope,
          },
        }),
        retry: false,
      },
      siteWorkspacesListOptions(),
    ],
  })

  const start: DecisionValues = {
    workspaceId: workspaces[0]?.id ?? null,
    allowSend: false,
    allowSetup: false,
  }
  const submits = useSubmitActions<DecisionAction>()
  const form = useAppForm({
    defaultValues: start,
    validators: {
      onDynamic: decisionSchema,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(
          formApi,
          submits.run(async () => decideWith(value, true)),
        ),
    },
  })
  submits.handle(async () => decideWith(form.state.values, false))

  const decide = useMutation({
    ...siteOAuthDecideMutation(),
    // Hand the browser back to the client (an external URL the server built).
    onSuccess: (data) => window.location.assign(data.redirectUrl),
    onError: (error) => {
      // A 403 is explained inline (below) so it stays visible, and a refusal of a field shows
      // under it; other failures toast.
      if (isForbiddenError(error) || placeRefusals(form, error).unplaced === undefined) {
        return
      }
      notify({
        outcome: 'error',
        title: t(($) => $.oauthConsent.errorTitle),
        message: getApiErrorMessage(
          error,
          t(($) => $.oauthConsent.errorMessage),
        ),
      })
    },
  })

  const options = workspaces.map((w) => ({ value: w.id, label: w.name }))
  const selected = useSelector(form.store, (state) => state.values.workspaceId)
  const workspace = workspaces.find((w) => w.id === selected)
  // A scope whose Permission the User's Role lacks in the chosen workspace is not offered.
  const grantable = <S extends string>(scopes: S[]) =>
    scopes.filter((scope) => {
      const needed = info.requiredPermissions[scope]
      return needed === undefined || can(workspace, needed)
    })
  const scopes = grantable(info.scopes)
  const sendScopes = grantable(info.sendScopes)
  const setupScopes = grantable(info.setupScopes)
  const offered = [...scopes, ...sendScopes, ...setupScopes]

  async function decideWith(value: DecisionValues, approve: boolean) {
    if (value.workspaceId === null) {
      return
    }
    await decide.mutateAsync({
      body: {
        clientId: request.clientId,
        redirectUri: request.redirectUri,
        codeChallenge: request.codeChallenge,
        state: request.state,
        scope: offered.join(' '),
        workspaceId: value.workspaceId,
        approve,
        allowSend: approve && value.allowSend === true,
        allowSetup: approve && value.allowSetup === true,
      },
    })
  }

  return (
    <CenteredLayout maw={480}>
      <SaveForm form={form} pending={decide.isPending}>
        <Stack>
          <PageHeader title={t(($) => $.oauthConsent.title, { client: info.clientName })} />
          <Text>{t(($) => $.oauthConsent.intro, { client: info.clientName })}</Text>
          {info.clientHost ? (
            <Text size="sm" c="dimmed">
              {t(($) => $.oauthConsent.clientHost, { host: info.clientHost })}
            </Text>
          ) : null}

          {info.localRedirect ? (
            <Alert color="yellow" title={t(($) => $.oauthConsent.localhostTitle)}>
              {t(($) => $.oauthConsent.localhostDescription)}
            </Alert>
          ) : null}

          <form.AppField name="workspaceId">
            {(f) => (
              <f.SelectField
                label={t(($) => $.oauthConsent.workspaceLabel)}
                data={options}
                allowDeselect={false}
              />
            )}
          </form.AppField>

          <Paper withBorder p="md">
            <Stack gap="xs">
              <Text fw={500}>{t(($) => $.oauthConsent.scopesTitle)}</Text>
              <Group gap="xs">
                {scopes.map((scope) => (
                  <Badge key={scope} variant="light">
                    {scope}
                  </Badge>
                ))}
              </Group>
              {/* Reading Contacts hands their personal data to the agent and its provider (ADR 0132). */}
              {scopes.includes(GrantableScope.CONTACTS_READ) ? (
                <Group gap="xs" wrap="nowrap" align="flex-start">
                  <ThemeIcon variant="light" color="yellow" size="sm">
                    <IconAlertTriangle size={14} />
                  </ThemeIcon>
                  <Text size="sm">{t(($) => $.oauthConsent.contactsReadWarning)}</Text>
                </Group>
              ) : null}
            </Stack>
          </Paper>

          {sendScopes.length > 0 ? (
            <Alert color="yellow" title={t(($) => $.oauthConsent.sendTitle)}>
              <Stack gap="xs">
                <Text size="sm">{t(($) => $.oauthConsent.sendDescription)}</Text>
                <form.AppField name="allowSend">
                  {(f) => (
                    <f.CheckboxField
                      label={t(($) => $.oauthConsent.sendCheckbox, {
                        scopes: sendScopes.join(', '),
                      })}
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
                        scopes: setupScopes.join(', '),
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

          {decide.isError && isForbiddenError(decide.error) ? (
            <Alert color="red" title={t(($) => $.oauthConsent.errorTitle)}>
              {t(($) => $.oauthConsent.forbidden)}
            </Alert>
          ) : null}

          {/* Allow waits for a scope the role may grant, which the alert above explains. */}
          <Group justify="flex-end">
            <Button variant="default" onClick={() => void submits.submit(form, { action: 'deny' })}>
              {t(($) => $.oauthConsent.deny)}
            </Button>
            <Button type="submit" loading={decide.isPending} disabled={offered.length === 0}>
              {t(($) => $.oauthConsent.allow)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
    </CenteredLayout>
  )
}
