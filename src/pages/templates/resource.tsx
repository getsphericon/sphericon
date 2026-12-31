import { Badge, Button, Group, Radio, Stack } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { LintWarnings } from '../../components/LintWarnings.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink, ButtonLink } from '../../components/RouterLink.tsx'
import { PageSkeleton } from '../../components/Skeletons.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { TemplatePurpose as zTemplatePurpose } from '../../generated/site-orval/forms.ts'
import type { TemplatePurpose } from '../../generated/site-orval/models.ts'
import { getSiteBrandKitGetSuspenseQueryOptions } from '../../generated/site-orval/site-brand-kit/site-brand-kit.ts'
import {
  getSiteTemplatesGetSuspenseQueryOptions,
  useSiteTemplatesCreate,
  useSiteTemplatesUpdate,
} from '../../generated/site-orval/site-templates/site-templates.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { useStillHere } from '../../hooks/useStillHere.ts'
import { useUploadRunning } from '../../hooks/useUploadRunning.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { Route as templatesEditRoute } from '../../routes/workspaces/$workspaceId/templates/$templateId/edit.tsx'
import { Route as templatesRoute } from '../../routes/workspaces/$workspaceId/templates/index.tsx'
import {
  blankTemplate,
  TemplateFields,
  templateUpdate,
  withPurposeFooter,
} from './TemplateFields.tsx'
import type { TemplateValues } from './TemplateFields.tsx'

// The new Template's page: it starts in the Brand kit's style (ADR 0218), and a success opens its
// edit page, where it goes on being written.
export function TemplateCreatePage() {
  const { workspaceId } = workspaceRoute.useParams()
  const { t } = useTranslation()
  return (
    <Stack>
      <PageHeader
        description="templates"
        trail={
          <AnchorLink to={templatesRoute.to} params={{ workspaceId }}>
            {t(($) => $.nav.templates)}
          </AnchorLink>
        }
        title={t(($) => $.templates.createTitle)}
      />
      <QueryBoundary
        fallback={<PageSkeleton />}
        errorTitle={t(($) => $.alerts.templateLoadErrorTitle)}
      >
        <TemplateCreate />
      </QueryBoundary>
    </Stack>
  )
}

function TemplateCreate() {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const navigate = useNavigate()
  const stillHere = useStillHere()
  const { workspaceId } = workspaceRoute.useParams()
  const { data: kit } = useSuspenseQuery(getSiteBrandKitGetSuspenseQueryOptions(workspaceId))
  // Chosen here once, outside the form: a Template keeps its purpose (ADR 0255), so no edit form has it.
  const [purpose, setPurpose] = useState<TemplatePurpose>('marketing')
  const form = useAppForm({
    defaultValues: blankTemplate(kit),
    validators: {
      onDynamic: templateUpdate,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useSiteTemplatesCreate({
    mutation: {
      onSuccess: async (created) => {
        actionFeedback.success(t(($) => $.notifications.templateCreated))
        if (stillHere()) {
          await navigate({
            to: templatesEditRoute.to,
            params: { workspaceId, templateId: created.id },
          })
        }
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.templateSaveErrorTitle),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(value: TemplateValues) {
    await mutation.mutateAsync({ workspaceId, data: { ...value, purpose } })
  }

  return (
    <>
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <Radio.Group
            label={t(($) => $.templates.purposeLabel)}
            description={t(($) => $.templates.purposeDescription)}
            withAsterisk
            value={purpose}
            onChange={(value) => {
              // The footer is a marketing Template's alone: the choice adds or removes it and no
              // more, what was typed stays; the editor, which reads its document once, is mounted
              // again (its key).
              const chosen = zTemplatePurpose.parse(value)
              form.setFieldValue('doc', withPurposeFooter(form.getFieldValue('doc'), kit, chosen))
              setPurpose(chosen)
            }}
          >
            <Stack gap="xs">
              {zTemplatePurpose.options.map((option) => (
                <Radio key={option} value={option} label={t(($) => $.templates.purposes[option])} />
              ))}
            </Stack>
          </Radio.Group>
          <TemplateFields key={purpose} form={form} />
          <TemplateButtons workspaceId={workspaceId} pending={mutation.isPending} />
        </Stack>
      </SaveForm>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={mutation.isPending} />
      </form.AppForm>
    </>
  )
}

export function TemplateEditPage() {
  const { t } = useTranslation()
  const { templateId } = templatesEditRoute.useParams()
  return (
    <QueryBoundary
      fallback={<PageSkeleton />}
      errorTitle={t(($) => $.alerts.templateLoadErrorTitle)}
    >
      {/* Another Template's edit is a form of its own, not this one with other values. */}
      <TemplateEdit key={templateId} />
    </QueryBoundary>
  )
}

// The edit of a read Template (ADR 0205): its Save blocks the form and sends the form's values, and
// the Template the server answered is the form's new start, so the form is clean once it is saved.
// The lint's warnings are those of what is stored, which the read gives.
function TemplateEdit() {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { workspaceId, templateId } = templatesEditRoute.useParams()

  const { data } = useSuspenseQuery(
    getSiteTemplatesGetSuspenseQueryOptions(workspaceId, templateId),
  )
  // The read Template is the form's values as it is; it is typed as the values its fields edit.
  const template: TemplateValues = data
  const form = useAppForm({
    defaultValues: template,
    validators: {
      onDynamic: templateUpdate,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useSiteTemplatesUpdate({
    mutation: {
      onSuccess: (updated) => {
        actionFeedback.success(t(($) => $.notifications.templateUpdated))
        return form.reset(updated)
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.templateSaveErrorTitle),
          form,
        ),
    },
  })
  async function save(value: TemplateValues) {
    await mutation.mutateAsync({ workspaceId, templateId, data: value })
  }

  return (
    <Stack>
      {/* The header names the Template (docs/standards/ui.md, "Page header"). */}
      <PageHeader
        title={t(($) => $.actions.editNamed, { name: data.name })}
        description="templates"
        trail={
          <AnchorLink to={templatesRoute.to} params={{ workspaceId }}>
            {t(($) => $.nav.templates)}
          </AnchorLink>
        }
        rightSection={<Badge variant="light">{t(($) => $.templates.purposes[data.purpose])}</Badge>}
      />
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <TemplateFields form={form} />
          <LintWarnings warnings={data.warnings} />
          <TemplateButtons workspaceId={workspaceId} pending={mutation.isPending} />
        </Stack>
      </SaveForm>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={mutation.isPending} />
      </form.AppForm>
    </Stack>
  )
}

function TemplateButtons({ workspaceId, pending }: { workspaceId: string; pending: boolean }) {
  const { t } = useTranslation()
  // A picture still uploading has no address in the message yet: Save waits for it.
  const uploading = useUploadRunning()
  return (
    <Group justify="flex-end">
      <ButtonLink variant="default" to={templatesRoute.to} params={{ workspaceId }}>
        {t(($) => $.actions.cancel)}
      </ButtonLink>
      <Button type="submit" loading={pending} disabled={uploading}>
        {t(($) => $.actions.save)}
      </Button>
    </Group>
  )
}
