import { Button, Group, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { emptyGroup } from '../../components/conditions/condition.ts'
import { DraftActions } from '../../components/DraftControls.tsx'
import { LeaveDialog } from '../../components/LeaveDialog.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { ViewLink } from '../../components/ResourceLinks.tsx'
import { ButtonLink } from '../../components/RouterLink.tsx'
import { PageSkeleton } from '../../components/Skeletons.tsx'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { showFieldErrors } from '../../forms/showFieldErrors.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteRulesCreateMutation,
  siteRulesGetOptions,
  siteRulesPublishMutation,
  siteRulesRevertMutation,
  siteRulesUpdateMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { Route as rulesEditRoute } from '../../routes/workspaces/$workspaceId/rules/$ruleId/edit.tsx'
import { Route as rulesDetailRoute } from '../../routes/workspaces/$workspaceId/rules/$ruleId/index.tsx'
import { Route as rulesRoute } from '../../routes/workspaces/$workspaceId/rules/index.tsx'
import { RuleDryRun } from './RuleDryRun.tsx'
import { RuleFields } from './RuleForm.tsx'
import { blankRule, ruleUpdate } from './ruleValues.ts'
import type { RuleValues } from './ruleValues.ts'
import { usePublishReview } from './usePublishReview.tsx'

// A new Rule is created inactive, with its definition as its draft; its edit page opens then.
export function RuleCreatePage() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const { workspaceId } = workspaceRoute.useParams()
  const form = useAppForm({
    defaultValues: blankRule,
    validators: { onChange: ruleUpdate },
    onSubmit: ({ value }) => save(value),
  })
  const mutation = useResourceMutation({
    mutation: siteRulesCreateMutation(),
    successMessage: t(($) => $.notifications.ruleCreated),
    errorTitle: t(($) => $.alerts.ruleSaveErrorTitle),
    form: { showFieldErrors: (error) => showFieldErrors(form, error) },
    onDone: async (created) =>
      navigate({ to: rulesEditRoute.to, params: { workspaceId, ruleId: created.id } }),
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  function save(value: RuleValues) {
    mutation.mutate({ path: { workspaceId }, body: asSent(value) })
  }
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)

  return (
    <Stack>
      <PageHeader title={t(($) => $.rules.createTitle)} />
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <RuleFields form={form} startCondition={emptyGroup} />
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
    validators: { onChange: ruleUpdate },
    onSubmit: ({ value }) => save(value),
  })
  const update = useResourceMutation({
    mutation: siteRulesUpdateMutation(),
    successMessage: t(($) => $.notifications.ruleUpdated),
    errorTitle: t(($) => $.alerts.ruleSaveErrorTitle),
    form: { showFieldErrors: (error) => showFieldErrors(form, error) },
    onDone: (updated) => form.reset(updated),
  })
  function save(value: RuleValues) {
    update.mutate({ path, body: asSent(value) })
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
  // Publish asks first, with the review of the draft (ADR 0132), as on the Rule's page.
  const publishReview = usePublishReview()
  // isDirty stays once a field changed, even when it is typed back; this follows the values.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  const writing = update.isPending || publish.isPending || revert.isPending
  const hasLive = data.live !== null

  return (
    <Stack>
      {publishReview.modal}
      <PageHeader title={t(($) => $.rules.editTitle)}>
        <ViewLink target={{ to: rulesDetailRoute.to, params: { workspaceId, ruleId } }} />
      </PageHeader>
      <SaveForm form={form} pending={writing}>
        <Stack>
          {/* The builder reads its Condition once: a Revert, which replaces it, mounts it again. */}
          <RuleFields key={revert.data?.revision} form={form} startCondition={data.condition} />
          <SaveButtons pending={update.isPending} />
        </Stack>
      </SaveForm>
      {/* A draft is pending above a live version; Publish makes it live, or resumes an inactive
          live version (ADR 0065). */}
      <DraftActions
        pending={hasLive && data.draft !== null}
        publishable={data.draft !== null || (hasLive && data.status !== 'active')}
        publishing={publish.isPending}
        reverting={revert.isPending}
        disabled={changed || writing}
        onPublish={() => {
          publishReview.review({
            ruleId,
            publish: () => publish.mutate({ path, body: { revision: data.revision } }),
          })
        }}
        onRevert={() => revert.mutate({ path, body: {} })}
      />
      <RuleDryRun workspaceId={workspaceId} ruleId={ruleId} />
      {/* A pending Save carries the changes: leaving then loses nothing. */}
      <LeaveDialog dirty={changed && !update.isPending} message={t(($) => $.leave.message)} />
    </Stack>
  )
}

// The Save and Cancel of a Rule's form; Cancel goes back to the Rules.
function SaveButtons({ pending }: { pending: boolean }) {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  return (
    <Group justify="flex-end">
      <ButtonLink variant="default" to={rulesRoute.to} params={{ workspaceId }}>
        {t(($) => $.actions.cancel)}
      </ButtonLink>
      <Button type="submit" loading={pending}>
        {t(($) => $.actions.save)}
      </Button>
    </Group>
  )
}

// The form's values as the contract types them. They passed the schema before a submit reaches
// here, so this changes nothing: the form holds the query builder's draft of the Condition (a count
// or a key blank while it is typed), and the schema's output is the Condition the draft became, as
// TanStack Form's docs read a schema's output in a submit.
function asSent(value: RuleValues) {
  return ruleUpdate.parse(value)
}
