import { DataList, Radio, Stack, Text, Title } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useQueryClient, useSuspenseQuery } from '@tanstack/react-query'
import { useEffect, useRef } from 'react'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { Setting } from '../../../components/Setting.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { FormActions } from '../../../forms/FormActions.tsx'
import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { useAppForm } from '../../../forms/useAppForm.ts'
import { useSubmitActions } from '../../../forms/useSubmitActions.ts'
import { SiteSetVisitorRetentionInput as zSiteSetVisitorRetentionInput } from '../../../generated/site-orval/forms.ts'
import { VisitorRetention } from '../../../generated/site-orval/models.ts'
import type { SiteWorkspaceResource } from '../../../generated/site-orval/models.ts'
import {
  getSiteWorkspacesGetVisitorRetentionQueryOptions,
  getSiteWorkspacesGetVisitorRetentionSuspenseQueryOptions,
  getSiteWorkspacesPreviewVisitorRetentionQueryOptions,
  useSiteWorkspacesSetVisitorRetention,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { can } from '../../../utils/permissions.ts'

// The periods the contract offers, the shortest first, in calendar months.
const MONTHS: Record<VisitorRetention, number> = { '1m': 1, '3m': 3, '6m': 6, '13m': 13, '25m': 25 }
const PERIODS = Object.values(VisitorRetention)

type RetentionValues = z.input<typeof zSiteSetVisitorRetentionInput>

// The submit that saves a shorter period, once the person agreed to what it deletes: the values they were
// told about, whatever the form holds by then.
interface ShortenAction {
  action: 'shorten'
  value: RetentionValues
}

// VisitorRetentionSection holds how long the Workspace keeps a Visitor nobody identified (ADR 0215).
// Every member sees it; an Owner or Admin changes it.
export function VisitorRetentionSection({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  return (
    <Stack gap="xs">
      <Title order={2}>{t(($) => $.settings.visitorRetention.title)}</Title>
      <Text variant="description" size="sm" c="dimmed">
        {t(($) => $.settings.visitorRetention.description)}
      </Text>
      <QueryBoundary
        fallback={<BlockSkeleton />}
        errorTitle={t(($) => $.settings.visitorRetention.loadError)}
      >
        <VisitorRetentionSetting workspace={workspace} />
      </QueryBoundary>
    </Stack>
  )
}

function VisitorRetentionSetting({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  const { data } = useSuspenseQuery(
    getSiteWorkspacesGetVisitorRetentionSuspenseQueryOptions(workspace.id),
  )
  return (
    <DataList labelWidth="max-content">
      <Setting
        label={t(($) => $.settings.visitorRetention.label)}
        value={t(($) => $.settings.visitorRetention.months, {
          count: MONTHS[data.visitorRetention],
        })}
        editLabel={
          can(workspace, 'workspace:update')
            ? t(($) => $.settings.visitorRetention.edit)
            : undefined
        }
        errorTitle={t(($) => $.settings.visitorRetention.loadError)}
        renderForm={(close) => <VisitorRetentionForm workspaceId={workspace.id} onClose={close} />}
      />
    </DataList>
  )
}

// A longer period saves at once. A shorter one deletes what is past it with the next daily run, so the
// app first says how many Visitors that is, and saves once the person agrees.
function VisitorRetentionForm({
  workspaceId,
  onClose,
}: {
  workspaceId: string
  onClose: () => void
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const confirm = useConfirmation()
  const queryClient = useQueryClient()
  const { data } = useSuspenseQuery(
    getSiteWorkspacesGetVisitorRetentionSuspenseQueryOptions(workspaceId),
  )
  const values: RetentionValues = {
    visitorRetention: data.visitorRetention,
    revision: data.revision,
  }
  // The reads before the write go on after the person discarded the form: nothing may follow them then.
  const open = useRef(false)
  useEffect(() => {
    open.current = true
    return () => {
      open.current = false
    }
  }, [])
  const submits = useSubmitActions<ShortenAction>()
  const form = useAppForm({
    defaultValues: values,
    validators: {
      onDynamic: zSiteSetVisitorRetentionInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(
          formApi,
          submits.run(async () => save(value)),
        ),
    },
  })
  const showError = (error: unknown) =>
    actionFeedback.error(
      error,
      t(($) => $.settings.visitorRetention.errorTitle),
      form,
    )
  const mutation = useSiteWorkspacesSetVisitorRetention({
    mutation: {
      onSuccess: () => {
        actionFeedback.success(t(($) => $.settings.saved))
        return onClose()
      },
      onError: showError,
    },
  })
  // How many Visitors the period deletes that the one in force keeps, null for one not shorter. Both are read
  // anew: somebody may have made the period longer since this page read it.
  const countPast = async (visitorRetention: VisitorRetention) => {
    const inForce = await queryClient.query({
      ...getSiteWorkspacesGetVisitorRetentionQueryOptions(workspaceId),
      staleTime: 0,
    })
    if (MONTHS[visitorRetention] >= MONTHS[inForce.visitorRetention]) {
      return null
    }
    const preview = await queryClient.query({
      ...getSiteWorkspacesPreviewVisitorRetentionQueryOptions(workspaceId, { visitorRetention }),
      staleTime: 0,
    })
    return preview.visitors
  }
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function write(value: RetentionValues) {
    await mutation.mutateAsync({ workspaceId, data: value })
  }
  submits.handle(async ({ value }) => write(value))
  async function save(value: RetentionValues) {
    let past: number | null
    try {
      past = await countPast(value.visitorRetention)
    } catch (error) {
      if (open.current) {
        showError(error)
      }
      throw error
    }
    if (!open.current) {
      return
    }
    if (past === null) {
      await write(value)
      return
    }
    confirm({
      title: t(($) => $.settings.visitorRetention.shortenTitle),
      description:
        past === 0
          ? t(($) => $.settings.visitorRetention.shortenNone)
          : t(($) => $.settings.visitorRetention.shorten, { count: past }),
      confirmLabel: t(($) => $.settings.visitorRetention.confirm),
      onConfirm: () => {
        if (open.current) {
          void submits.submit(form, { action: 'shorten', value })
        }
      },
    })
  }
  // The period stays as it was sent while its Visitors are counted, so the person confirms the one they see.
  const submitting = useSelector(form.store, (state) => state.isSubmitting)

  return (
    <>
      <SaveForm form={form} pending={submitting} saving={mutation.isPending}>
        <Stack>
          <form.AppField name="visitorRetention">
            {(field) => (
              <field.RadioGroupField aria-label={t(($) => $.settings.visitorRetention.label)}>
                <Stack gap="xs">
                  {PERIODS.map((period) => (
                    <Radio
                      key={period}
                      value={period}
                      label={t(($) => $.settings.visitorRetention.months, {
                        count: MONTHS[period],
                      })}
                    />
                  ))}
                </Stack>
              </field.RadioGroupField>
            )}
          </form.AppField>
          <FormActions onCancel={onClose} loading={submitting} />
        </Stack>
      </SaveForm>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={mutation.isPending} />
      </form.AppForm>
    </>
  )
}
