import { Button, Divider, Group, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { DraftActions } from '../../components/DraftControls.tsx'
import { LeaveDialog } from '../../components/LeaveDialog.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { useResourceKind } from '../../components/resourceKind.tsx'
import { ViewLink } from '../../components/ResourceLinks.tsx'
import { ButtonLink } from '../../components/RouterLink.tsx'
import { PageSkeleton } from '../../components/Skeletons.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteRulesCreateMutation,
  siteRulesGetOptions,
  siteRulesPublishMutation,
  siteRulesRevertMutation,
  siteRulesUpdateMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import { zSiteUpdateRuleInput } from '../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { Route as rulesEditRoute } from '../../routes/workspaces/$workspaceId/rules/$ruleId/edit.tsx'
import { Route as rulesDetailRoute } from '../../routes/workspaces/$workspaceId/rules/$ruleId/index.tsx'
import { Route as rulesRoute } from '../../routes/workspaces/$workspaceId/rules/index.tsx'
import { RuleDryRun } from './RuleDryRun.tsx'
import { RuleFields } from './RuleForm.tsx'
import { blankRule } from './ruleValues.ts'
import type { RuleValues } from './ruleValues.ts'
import { usePublishReview } from './usePublishReview.tsx'

// A new Rule is created inactive, with its definition as its draft; its edit page opens then.
export function RuleCreatePage() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const { workspaceId } = workspaceRoute.useParams()
  const form = useAppForm({
    defaultValues: blankRule,
    validators: {
      onDynamic: zSiteUpdateRuleInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useResourceMutation({
    mutation: siteRulesCreateMutation(),
    successMessage: t(($) => $.notifications.ruleCreated),
    errorTitle: t(($) => $.alerts.ruleSaveErrorTitle),
    form,
    onDone: async (created) =>
      navigate({ to: rulesEditRoute.to, params: { workspaceId, ruleId: created.id } }),
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(value: RuleValues) {
    await mutation.mutateAsync({ path: { workspaceId }, body: value })
  }
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)

  return (
    <Stack>
      <PageHeader title={t(($) => $.rules.createTitle)} />
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <RuleFields form={form} />
          <SaveButtons pending={mutation.isPending} />
        </Stack>
      </SaveForm>
      {/* A save in flight leaves for the created Rule on success: leaving then loses nothing. */}
      <LeaveDialog dirty={changed && !mutation.isPending} message={t(($) => $.leave.message)} />
    </Stack>
  )
}

export function RuleEditPage() {
  const { t } = useTranslation()
  const { ruleId } = rulesEditRoute.useParams()
  return (
    <QueryBoundary fallback={<PageSkeleton />} errorTitle={t(($) => $.alerts.ruleLoadErrorTitle)}>
      {/* Another Rule's edit is a form of its own, not this one with other values. */}
      <RuleEdit key={ruleId} />
    </QueryBoundary>
  )
}

// The edit of a read Rule (ADR 0205): its Trigger events, Condition and Actions are its draft's,
// else its live version's, and Save writes them to the draft. Save blocks the form and sends the
// form's values; the Rule the server answered is the form's new start, so the form is clean once it
// is saved. Publish and Revert act on the stored draft, so they wait while the form holds changes
// or a write is pending.
function RuleEdit() {
  const { t } = useTranslation()
  const { workspaceId, ruleId } = rulesEditRoute.useParams()
  const path = { workspaceId, id: ruleId }
  const { data } = useSuspenseQuery(siteRulesGetOptions({ path }))
  // The read Rule is the form's values as it is; it is typed as the values its fields edit.
  const rule: RuleValues = data
  const form = useAppForm({
    defaultValues: rule,
    validators: {
      onDynamic: zSiteUpdateRuleInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const update = useResourceMutation({
    mutation: siteRulesUpdateMutation(),
    successMessage: t(($) => $.notifications.ruleUpdated),
    errorTitle: t(($) => $.alerts.ruleSaveErrorTitle),
    form,
    onDone: (updated) => form.reset(updated),
  })
  async function save(value: RuleValues) {
    await update.mutateAsync({ path, body: value })
  }
  const publish = useResourceMutation({
    mutation: siteRulesPublishMutation(),
    successMessage: t(($) => $.notifications.rulePublished),
    errorTitle: t(($) => $.alerts.ruleStatusErrorTitle),
  })
  // Revert drops the draft: the live version is what the form edits then.
  const revert = useResourceMutation({
    mutation: siteRulesRevertMutation(),
    successMessage: t(($) => $.notifications.ruleReverted),
    errorTitle: t(($) => $.alerts.ruleStatusErrorTitle),
    onDone: (reverted) => form.reset(reverted),
  })
  // Publish asks first, with the review of the draft (ADR 0132), as on the Rule's page, and names
  // the revision that review was read on (ADR 0205).
  const publishReview = usePublishReview()
  // isDirty stays once a field changed, even when it is typed back; this follows the values.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  const writing = update.isPending || publish.isPending || revert.isPending
  const hasLive = data.live !== null
  const kind = useResourceKind('rule')

  return (
    <Stack>
      {publishReview.modal}
      {/* The header names the Rule and what it is, and holds the draft's Publish and Revert, as on
          its page (docs/standards/ui.md, "Page header"), with View in the place of Edit. Publish
          acts on the saved draft, so it waits while the form holds changes or a write is pending.
          A draft is pending above a live version; Publish makes it live, or resumes an inactive
          live version (ADR 0065). */}
      <PageHeader title={data.name} kind={kind}>
        <DraftActions
          pending={hasLive && data.draft !== null}
          publishable={data.draft !== null || (hasLive && data.activityState !== 'active')}
          publishing={publish.isPending || publishReview.reading}
          reverting={revert.isPending}
          disabled={changed || writing}
          onPublish={() => {
            publishReview.review({
              ruleId,
              publish: (revision) => publish.mutate({ path, body: { revision } }),
            })
          }}
          onRevert={() => revert.mutate({ path })}
        >
          <ViewLink target={{ to: rulesDetailRoute.to, params: { workspaceId, ruleId } }} />
        </DraftActions>
      </PageHeader>
      <SaveForm form={form} pending={writing}>
        <Stack>
          <RuleFields form={form} />
          <Divider mt="md" />
          {/* The form's own actions are one row at its end (docs/standards/ui.md, "An edit page"):
              the try on an event at the left, Cancel and Save at the right. Save is not filled:
              Publish, in the header, is the page's one filled button. The try runs the saved Rule,
              so it waits while the form holds changes. */}
          <Group justify="space-between">
            <RuleDryRun workspaceId={workspaceId} ruleId={ruleId} disabled={changed} />
            <Group gap="xs" wrap="nowrap">
              <CancelButton />
              <Button type="submit" variant="default" loading={update.isPending}>
                {t(($) => $.actions.save)}
              </Button>
            </Group>
          </Group>
        </Stack>
      </SaveForm>
      {/* A pending Save carries the changes: leaving then loses nothing. */}
      <LeaveDialog dirty={changed && !update.isPending} message={t(($) => $.leave.message)} />
    </Stack>
  )
}

// The Save and Cancel of a new Rule's form, Save filled: it has no Publish yet.
function SaveButtons({ pending }: { pending: boolean }) {
  const { t } = useTranslation()
  return (
    <Group justify="flex-end">
      <CancelButton />
      <Button type="submit" loading={pending}>
        {t(($) => $.actions.save)}
      </Button>
    </Group>
  )
}

// Cancel of a Rule's form goes back to the Rules.
function CancelButton() {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  return (
    <ButtonLink variant="default" to={rulesRoute.to} params={{ workspaceId }}>
      {t(($) => $.actions.cancel)}
    </ButtonLink>
  )
}
