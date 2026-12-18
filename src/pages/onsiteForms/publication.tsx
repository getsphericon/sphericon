import { Alert, Button, List, Text } from '@mantine/core'
import { FormStep } from '@sphericon/analytics/form-document'
import { useIsMutating, useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { ReviewBlock } from '../../components/ReviewBlock.tsx'
import { ReviewConfirmation } from '../../components/ReviewConfirmation.tsx'
import {
  siteOnsiteFormsPublishMutation,
  siteOnsiteFormsRevertMutation,
  siteOnsiteFormsReviewOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteOnsiteFormStatus } from '../../generated/site/types.gen.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { useReviewModal } from '../../hooks/useReviewModal.tsx'
import { getProblemFieldErrors } from '../../utils/apiErrors.ts'
import { can } from '../../utils/permissions.ts'
import { workspaceOptions } from '../../utils/workspace.ts'
import { stepLabel } from './document.ts'
import { formDraftSaveKey } from './mutations.ts'

export function FormPublication({
  form,
  workspaceId,
}: {
  form: SiteOnsiteFormStatus
  workspaceId: string
}) {
  const { t } = useTranslation()
  const { data: workspace } = useQuery(workspaceOptions(workspaceId))
  const canPublish = can(workspace, 'onsite_forms:publish')
  const saving = useIsMutating({ mutationKey: formDraftSaveKey(workspaceId, form.id) }) > 0
  const confirm = useConfirmation()
  const path = { workspaceId, id: form.id }
  const errorTitle = t(($) => $.onsiteForms.actionError)
  const [blockErrors, setBlockErrors] = useState<
    { field: string; location: string; messages: string[] }[]
  >([])
  function showBlockErrors(error: unknown) {
    const issues = Object.entries(getProblemFieldErrors(error) ?? {}).flatMap(
      ([field, messages]) => {
        const location = /^definition\.content\.root\.props\.(capture|success)(?:\[(\d+)\])?/.exec(
          field,
        )
        if (!location) {
          return []
        }
        const step = stepLabel(
          t,
          location[1] === FormStep.SUCCESS ? FormStep.SUCCESS : FormStep.CAPTURE,
        )
        const index = location[2]
        return [
          {
            field,
            location:
              index === undefined
                ? step
                : t(($) => $.onsiteForms.blockErrorLocation, { step, number: Number(index) + 1 }),
            messages,
          },
        ]
      },
    )
    setBlockErrors(issues)
    return issues.length > 0
  }
  const publish = useResourceMutation({
    mutation: siteOnsiteFormsPublishMutation(),
    successMessage: t(($) => $.onsiteForms.published),
    errorTitle,
    handleError: showBlockErrors,
  })
  const revert = useResourceMutation({
    mutation: siteOnsiteFormsRevertMutation(),
    successMessage: t(($) => $.onsiteForms.reverted),
    errorTitle,
  })
  const pending = publish.isPending || revert.isPending || saving
  const reviewTitle = t(($) => $.onsiteForms.reviewPublication)
  const review = useReviewModal({
    title: reviewTitle,
    review: (_request: undefined) => siteOnsiteFormsReviewOptions({ path }),
    errorTitle: t(($) => $.review.readError),
    handleError: showBlockErrors,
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
          publish.mutate({ path, body: { revision: snapshot.revision } })
        }}
      >
        {!canPublish && <Text size="sm">{t(($) => $.onsiteForms.publishPermission)}</Text>}
      </ReviewConfirmation>
    ),
  })

  if (form.archivedAt) {
    return null
  }

  const hasDraft = form.draftVersion !== null
  const hasLive = form.liveVersion !== null
  const canReview = hasDraft || (hasLive && form.activityState === 'inactive')
  return (
    <>
      {hasDraft && hasLive && (
        <Button
          variant="default"
          disabled={pending || review.reading}
          onClick={() => {
            const { revision } = form
            confirm({
              title: t(($) => $.draft.revertTitle),
              description: t(($) => $.draft.revertDescription),
              confirmLabel: t(($) => $.draft.revert),
              onConfirm: () => revert.mutate({ path, body: { revision } }),
            })
          }}
        >
          {t(($) => $.draft.revert)}
        </Button>
      )}
      {canReview && (
        <Button
          variant="default"
          disabled={pending}
          loading={review.reading}
          onClick={() => {
            setBlockErrors([])
            review.open(undefined)
          }}
        >
          {reviewTitle}
        </Button>
      )}
      {blockErrors.length > 0 && (
        <Alert color="red" title={errorTitle}>
          <List>
            {blockErrors.map(({ field, location, messages }) => (
              <List.Item key={field}>
                <Text fw={600}>{location}</Text>
                {messages.join(' ')}
              </List.Item>
            ))}
          </List>
        </Alert>
      )}
      {review.modal}
    </>
  )
}
