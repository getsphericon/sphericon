import { Alert, List, Stack, Text } from '@mantine/core'
import { FormStep } from '@sphericon/analytics/form-document'
import { useIsMutating, useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import type { ReactElement } from 'react'
import { useTranslation } from 'react-i18next'

import { DraftActions } from '../../components/DraftControls.tsx'
import { ReviewBlock } from '../../components/ReviewBlock.tsx'
import { ReviewConfirmation } from '../../components/ReviewConfirmation.tsx'
import {
  siteOnsiteFormsPublishMutation,
  siteOnsiteFormsRevertMutation,
  siteOnsiteFormsReviewOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteOnsiteFormStatus } from '../../generated/site/types.gen.ts'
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
  const { t } = useTranslation()
  const { data: workspace } = useQuery(workspaceOptions(workspaceId))
  const canPublish = can(workspace, 'onsite_forms:publish')
  const saving = useIsMutating({ mutationKey: formDraftSaveKey(workspaceId, form.id) }) > 0
  const path = { workspaceId, onsiteFormId: form.id }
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
    onDone: async () => onReverted?.(),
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
    return children ?? null
  }

  const hasDraft = form.draftVersion !== null
  const hasLive = form.liveVersion !== null
  return (
    <Stack gap="xs">
      <DraftActions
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
        onRevert={() => revert.mutate({ path, body: { revision: form.revision } })}
      >
        {children}
      </DraftActions>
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
    </Stack>
  )
}
