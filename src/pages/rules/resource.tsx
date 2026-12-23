import { Button, Divider, Group, Modal, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useQueryClient, useSuspenseQuery, useMutation } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { DraftActions } from '../../components/DraftControls.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { ViewLink } from '../../components/ResourceLinks.tsx'
import { AnchorLink, ButtonLink } from '../../components/RouterLink.tsx'
import { PageSkeleton } from '../../components/Skeletons.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { useSubmitActions } from '../../forms/useSubmitActions.ts'
import { SiteUpdateRuleInput as zSiteUpdateRuleInput } from '../../generated/site-orval/forms.ts'
import type { SiteRuleDraftReview } from '../../generated/site-orval/models.ts'
import {
  getSiteRulesGetSuspenseQueryOptions,
  getSiteRulesReviewSuspenseQueryOptions,
  useSiteRulesCreate,
  useSiteRulesUpdate,
  useSiteRulesPublish,
  useSiteRulesRevert,
} from '../../generated/site-orval/site-rules/site-rules.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { Route as rulesEditRoute } from '../../routes/workspaces/$workspaceId/rules/$ruleId/edit.tsx'
import { Route as rulesDetailRoute } from '../../routes/workspaces/$workspaceId/rules/$ruleId/index.tsx'
import { Route as rulesRoute } from '../../routes/workspaces/$workspaceId/rules/index.tsx'
import { PublishReview } from './PublishReview.tsx'
import { RuleDryRun } from './RuleDryRun.tsx'
import { RuleFields } from './RuleForm.tsx'
import { RuleStatusLine } from './RuleStatusLine.tsx'
import { blankRule } from './ruleValues.ts'
import type { RuleValues } from './ruleValues.ts'

// The submits of a Rule's form besides its Save: the review of its Publish, then the Publish once
// the review is confirmed, on the revision it was read on.
type RuleAction = { action: 'review' } | { action: 'publish'; revision: number }

// A new Rule is created inactive, with its definition as its draft; its edit page opens then.
export function RuleCreatePage() {
  const actionFeedback = useMutationFeedback()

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
  const mutation = useSiteRulesCreate({
    mutation: {
      onSuccess: async (created) => {
        actionFeedback.success(t(($) => $.notifications.ruleCreated))
        return navigate({ to: rulesEditRoute.to, params: { workspaceId, ruleId: created.id } })
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.ruleSaveErrorTitle),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(value: RuleValues) {
    await mutation.mutateAsync({ workspaceId, data: zSiteUpdateRuleInput.parse(value) })
  }

  return (
    <Stack>
      <PageHeader
        description="rules"
        trail={
          <AnchorLink to={rulesRoute.to} params={{ workspaceId }}>
            {t(($) => $.nav.rules)}
          </AnchorLink>
        }
        title={t(($) => $.rules.createTitle)}
      />
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <RuleFields form={form} />
          <SaveButtons pending={mutation.isPending} />
        </Stack>
      </SaveForm>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={mutation.isPending} />
      </form.AppForm>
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
// or a write is pending. Publish asks first, with the review of the draft (ADR 0132), and both
// are submits of the form (ADR 0203): a draft the server would not publish is refused at the
// review, under the field it names, and the confirmation does not open.
function RuleEdit() {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { workspaceId, ruleId } = rulesEditRoute.useParams()

  const { data } = useSuspenseQuery(getSiteRulesGetSuspenseQueryOptions(workspaceId, ruleId))
  // The read Rule is the form's values as it is; it is typed as the values its fields edit.
  const rule: RuleValues = data
  const queryClient = useQueryClient()
  const submits = useSubmitActions<RuleAction>()
  // The revision the confirmed review was read on, while its confirmation is open.
  const [confirming, setConfirming] = useState<SiteRuleDraftReview | null>(null)
  const form = useAppForm({
    defaultValues: rule,
    validators: {
      onDynamic: zSiteUpdateRuleInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(
          formApi,
          submits.run(async () => save(value)),
        ),
    },
  })
  const update = useSiteRulesUpdate({
    mutation: {
      onSuccess: (updated) => {
        actionFeedback.success(t(($) => $.notifications.ruleUpdated))
        return form.reset(updated)
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.ruleSaveErrorTitle),
          form,
        ),
    },
  })
  async function save(value: RuleValues) {
    await update.mutateAsync({ workspaceId, ruleId, data: zSiteUpdateRuleInput.parse(value) })
  }
  // The review is read afresh: a read stays fresh for a while (src/queryClient.ts), and someone
  // may have written since. It stores nothing.
  const review = useMutation({
    mutationFn: async () => {
      const reviewed = await queryClient.query({
        ...getSiteRulesReviewSuspenseQueryOptions(workspaceId, ruleId),
        staleTime: 0,
      })
      return reviewed
    },
    meta: { invalidates: false },
    onError: (error) =>
      actionFeedback.error(
        error,
        t(($) => $.alerts.ruleStatusErrorTitle),
        form,
      ),
  })
  const publish = useSiteRulesPublish({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.rulePublished)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.ruleStatusErrorTitle),
          form,
        ),
    },
  })
  // What each action of the Rule's submit does, besides its Save.
  submits.handle(async (meta) => {
    if (meta.action === 'review') {
      setConfirming(await review.mutateAsync())
      return
    }
    await publish.mutateAsync({
      workspaceId,
      ruleId,
      data: { revision: meta.revision },
    })
  })
  // Revert drops the draft: the live version is what the form edits then.
  const revert = useSiteRulesRevert({
    mutation: {
      onSuccess: (reverted) => {
        actionFeedback.success(t(($) => $.notifications.ruleReverted))
        return form.reset(reverted)
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.ruleStatusErrorTitle),
        ),
    },
  })
  // isDirty stays once a field changed, even when it is typed back; this follows the values.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  const writing = update.isPending || review.isPending || publish.isPending || revert.isPending
  const hasLive = data.live !== null

  return (
    <Stack>
      {/* The confirmation of the Publish, with the review it was read on: Publish names that
          review's revision (ADR 0205). */}
      <Modal
        opened={confirming !== null}
        onClose={() => setConfirming(null)}
        title={
          confirming?.publicationDecision === 'resume'
            ? t(($) => $.rules.publishReview.resumeTitle)
            : t(($) => $.rules.publishReview.title)
        }
      >
        {confirming !== null && (
          <PublishReview
            snapshot={confirming}
            blocked={changed || writing}
            onCancel={() => setConfirming(null)}
            onConfirm={() => {
              setConfirming(null)
              void submits.submit(form, { action: 'publish', revision: confirming.revision })
            }}
          />
        )}
      </Modal>
      {/* The header names the Rule and holds the draft's Publish and Revert, as on
          its page (docs/standards/ui.md, "Page header"), with View in the place of Edit. Publish
          acts on the saved draft, so it waits while the form holds changes or a write is pending.
          A draft is pending above a live version; Publish makes it live, or resumes an inactive
          live version (ADR 0065). */}
      <PageHeader
        title={t(($) => $.actions.editNamed, { name: data.name })}
        description="rules"
        trail={
          <AnchorLink to={rulesRoute.to} params={{ workspaceId }}>
            {t(($) => $.nav.rules)}
          </AnchorLink>
        }
      >
        <DraftActions
          pending={hasLive && data.draft !== null}
          decision={data.publicationDecision}
          publishing={publish.isPending || review.isPending}
          reverting={revert.isPending}
          disabled={changed || writing}
          onPublish={() => {
            void submits.submit(form, { action: 'review' })
          }}
          onRevert={() => revert.mutate({ workspaceId, ruleId })}
        >
          <ViewLink target={{ to: rulesDetailRoute.to, params: { workspaceId, ruleId } }} />
        </DraftActions>
      </PageHeader>
      {/* The same status line as on its page: what is live while its draft is edited here. */}
      <RuleStatusLine rule={data} />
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
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={update.isPending} />
      </form.AppForm>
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
