import { Alert, List, Stack, Text } from '@mantine/core'
import { FormStep } from '@sphericon/analytics/form-document'
import { useIsMutating, useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import type { ReactElement } from 'react'
import { useTranslation } from 'react-i18next'

import { DraftActions } from '../../components/DraftControls.tsx'
import { ReviewBlock } from '../../components/ReviewBlock.tsx'
import { ReviewConfirmation } from '../../components/ReviewConfirmation.tsx'
import type { SiteOnsiteFormStatus } from '../../generated/site-orval/models.ts'
import {
  getSiteOnsiteFormsReviewQueryOptions,
  useSiteOnsiteFormsPublish,
  useSiteOnsiteFormsRevert,
} from '../../generated/site-orval/site-on-site-forms/site-on-site-forms.ts'
import { useConfirmationEmailRefusal } from '../../hooks/useConfirmationEmailRefusal.tsx'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { useReviewModal } from '../../hooks/useReviewModal.tsx'
import { getSiteFieldErrors } from '../../utils/apiErrors.ts'
import { can } from '../../utils/permissions.ts'
import { workspaceOptions } from '../../utils/workspace.ts'
import { AfterSubmit } from './AfterSubmit.tsx'
import { stepLabel } from './document.ts'
import { formDraftSaveKey } from './mutations.ts'

export function FormPublication({
  form,
  workspaceId,
  dirty = false,
  children,
  onReverted,
}: {
  form: SiteOnsiteFormStatus
  workspaceId: string
  dirty?: boolean
  children?: ReactElement
  onReverted?: () => Promise<void>
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { data: workspace } = useQuery(workspaceOptions(workspaceId))
  const canPublish = can(workspace, 'onsite_forms:publish')
  const saving = useIsMutating({ mutationKey: formDraftSaveKey(workspaceId, form.id) }) > 0
  const path = { workspaceId, onsiteFormId: form.id }
  const errorTitle = t(($) => $.onsiteForms.actionError)
  const [blockErrors, setBlockErrors] = useState<
    { field: string; location: string; message: string }[]
  >([])
  function showBlockErrors(error: unknown) {
    const fields = Object.entries(getSiteFieldErrors(error) ?? {})
    const issues = fields.flatMap(([field, message]): (typeof blockErrors)[number][] => {
      // A refused display rule, the placement of an embedded form.
      if (field === 'definition.placement') {
        return [{ field, location: t(($) => $.onsiteForms.display.title), message }]
      }
      const location = /^definition\.content\.root\.props\.(capture|success)(?:\[(\d+)\])?/.exec(
        field,
      )
      if (!location) {
        return []
      }
      const step = stepLabel(
        t,
        location[1] === FormStep.success ? FormStep.success : FormStep.capture,
      )
      const index = location[2]
      return [
        {
          field,
          location:
            index === undefined
              ? step
              : t(($) => $.onsiteForms.blockErrorLocation, { step, number: Number(index) + 1 }),
          message,
        },
      ]
    })
    setBlockErrors(issues)
    return issues.length > 0
  }
  const refuseWithoutConfirmationEmail = useConfirmationEmailRefusal(workspace, errorTitle)
  const handleRefusal = (error: unknown) =>
    refuseWithoutConfirmationEmail(error) || showBlockErrors(error)
  const publish = useSiteOnsiteFormsPublish({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.onsiteForms.published)),
      onError: (error) => {
        if (!handleRefusal(error)) {
          actionFeedback.error(error, errorTitle)
        }
      },
    },
  })
  const revert = useSiteOnsiteFormsRevert({
    mutation: {
      onSuccess: async () => {
        actionFeedback.success(t(($) => $.onsiteForms.reverted))
        return onReverted?.()
      },
      onError: (error) => actionFeedback.error(error, errorTitle),
    },
  })
  const pending = publish.isPending || revert.isPending || saving
  const reviewTitle = t(($) => $.onsiteForms.reviewPublication)
  const review = useReviewModal({
    title: reviewTitle,
    review: (_request: undefined) => getSiteOnsiteFormsReviewQueryOptions(workspaceId, form.id),
    errorTitle: t(($) => $.review.readError),
    handleError: handleRefusal,
    render: (_request, snapshot, close) => (
      <ReviewConfirmation
        consequence={t(($) => $.onsiteForms.publishConsequence)}
        summary={
          <Text size="sm">
            {t(($) => $.onsiteForms.reviewRevision, { revision: snapshot.revision })}
          </Text>
        }
        review={<ReviewBlock authors={snapshot.authors} hosts={snapshot.hosts} />}
        confirmLabel={t(($) => $.draft.publish)}
        confirmDisabled={!canPublish || pending}
        onCancel={close}
        onConfirm={() => {
          close()
          publish.mutate({ ...path, data: { revision: snapshot.revision } })
        }}
      >
        {snapshot.afterSubmit && (
          <AfterSubmit workspaceId={workspaceId} afterSubmit={snapshot.afterSubmit} />
        )}
        {!canPublish && <Text size="sm">{t(($) => $.onsiteForms.publishPermission)}</Text>}
      </ReviewConfirmation>
    ),
  })

  if (form.archivedAt) {
    return children ?? null
  }

  const hasDraft = form.draftVersion !== null
  const hasLive = form.liveVersion !== null
  return (
    <Stack gap="xs">
      <DraftActions
        revertTitle={t(($) => $.onsiteForms.revertTitle)}
        name={form.name}
        pending={hasDraft && hasLive}
        decision={
          hasDraft || (hasLive && form.activityState === 'inactive')
            ? 'publish'
            : 'nothingToPublish'
        }
        publishing={publish.isPending || review.reading}
        reverting={revert.isPending}
        disabled={dirty || saving}
        onPublish={() => {
          setBlockErrors([])
          review.open(undefined)
        }}
        onRevert={() => revert.mutate({ ...path, data: { revision: form.revision } })}
      >
        {children}
      </DraftActions>
      {blockErrors.length > 0 && (
        <Alert color="red" title={errorTitle}>
          <List>
            {blockErrors.map(({ field, location, message }) => (
              <List.Item key={field}>
                <Text variant="strong">{location}</Text>
                {message}
              </List.Item>
            ))}
          </List>
        </Alert>
      )}
      {review.modal}
    </Stack>
  )
}
