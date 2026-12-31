import { Accordion, Alert, Box, Button, Group, SegmentedControl, Stack, Text } from '@mantine/core'
import { Puck, migrate } from '@puckeditor/core'
import type { Viewports } from '@puckeditor/core'
import type { FormDocument } from '@sphericon/analytics/form-blocks'
import { FormStep, isFormDocument } from '@sphericon/analytics/form-document'

import '@puckeditor/core/puck.css'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { isEqual, omit } from 'es-toolkit'
import { useId, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { LeaveDialog } from '../../components/LeaveDialog.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { ViewLink } from '../../components/ResourceLinks.tsx'
import { PageSkeleton } from '../../components/Skeletons.tsx'
import { refusalsAt, refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  FormScheduleInput as zFormScheduleInput,
  SiteOnsiteFormDefinition as zSiteOnsiteFormDefinition,
  SiteOnsiteFormURLRule as zSiteOnsiteFormUrlRule,
} from '../../generated/site-orval/forms.ts'
import type {
  SiteOnsiteFormDetail,
  SiteOnsiteFormEditableDefinition,
  SiteOnsiteFormFormat,
} from '../../generated/site-orval/models.ts'
import {
  getSiteOnsiteFormsGetSuspenseQueryOptions,
  useSiteOnsiteFormsUpdate,
} from '../../generated/site-orval/site-on-site-forms/site-on-site-forms.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { useStillHere } from '../../hooks/useStillHere.ts'
import { i18n } from '../../i18n.ts'
import { Route } from '../../routes/workspaces/$workspaceId/onsite-forms_/$onsiteFormId/edit.tsx'
import { Route as detailRoute } from '../../routes/workspaces/$workspaceId/onsite-forms_/$onsiteFormId/index.tsx'
import { isOneOf } from '../../utils/oneOf.ts'
import { workspaceOptions } from '../../utils/workspace.ts'
import { AfterSubmit } from './AfterSubmit.tsx'
import { canvasConfig, canvasOverrides, canvasPlugins } from './canvas.tsx'
import { DisplayRules } from './DisplayRules.tsx'
import {
  afterSubmitOf,
  asksSignup,
  CanvasFieldError,
  CanvasFormat,
  CanvasStep,
  documentErrors,
  stepLabel,
} from './document.ts'
import { formDraftSaveKey } from './mutations.ts'
import { PreviewSavedDraft } from './preview.tsx'
import { FormPublication } from './publication.tsx'
import { FormStatus, FormsTrail } from './state.tsx'

const legacyDocument = z.looseObject({ root: z.looseObject({}), content: z.tuple([]) })

export function OnsiteFormEditorPage() {
  const { t } = useTranslation()
  return (
    <QueryBoundary fallback={<PageSkeleton />} errorTitle={t(($) => $.onsiteForms.loadError)}>
      <EditorContent />
    </QueryBoundary>
  )
}

function EditorContent() {
  const { t } = useTranslation()
  const params = Route.useParams()
  const { workspaceId, onsiteFormId } = params
  const { data: form } = useSuspenseQuery(
    getSiteOnsiteFormsGetSuspenseQueryOptions(workspaceId, onsiteFormId),
  )
  const config = useMemo(() => canvasConfig(t), [t])
  const definition = form.definition
  // A document of an older format is brought to the current one when it opens (ADR 0094).
  const document = useMemo(() => {
    const content = definition?.content
    if (isFormDocument(content)) {
      return content
    }
    const legacy = legacyDocument.safeParse(content)
    if (!legacy.success) {
      return undefined
    }
    try {
      const migrated = migrate(legacy.data, config)
      return isFormDocument(migrated) ? migrated : undefined
    } catch {
      return undefined
    }
  }, [config, definition])
  return (
    <Stack>
      {!form.archivedAt && definition && document ? (
        <DraftEditor
          key={form.id}
          form={form}
          definition={definition}
          document={document}
          config={config}
        />
      ) : (
        <>
          <PageHeader
            description="onsiteForms"
            trail={<FormsTrail workspaceId={workspaceId} />}
            title={t(($) => $.actions.editNamed, { name: form.name })}
          />
          <Alert color="red">{t(($) => $.onsiteForms.uneditable)}</Alert>
        </>
      )}
    </Stack>
  )
}

function DraftEditor({
  form,
  definition,
  document,
  config,
}: {
  form: SiteOnsiteFormDetail
  definition: SiteOnsiteFormEditableDefinition
  document: FormDocument
  config: ReturnType<typeof canvasConfig>
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { workspaceId, onsiteFormId } = Route.useParams()
  const navigate = useNavigate()
  const stillHere = useStillHere()
  const { data: workspace } = useSuspenseQuery(workspaceOptions(workspaceId))
  const saveId = useId()
  const target = { to: detailRoute.to, params: { workspaceId, onsiteFormId } } as const
  // Puck recomputes its starting viewport and replaces the first history entry when these change.
  const viewports = useMemo<Viewports>(
    () => [
      { width: 768, height: 'auto', label: t(($) => $.onsiteForms.desktop), icon: 'Monitor' },
      { width: 375, height: 'auto', label: t(($) => $.onsiteForms.phone), icon: 'Smartphone' },
    ],
    [t],
  )
  const [step, setStep] = useState<FormStep>(FormStep.capture)
  const [saved, setSaved] = useState({
    definition: { ...definition, content: document },
    revision: form.revision,
  })
  // The form stands on what was saved, not on the query: until the read after a save answers, the
  // query holds the document from before it, and the form would go back to that.
  const defaults = { name: form.name, definition: saved.definition }
  const draft = useAppForm({
    defaultValues: defaults,
    validators: {
      onDynamic: ({ value }) => {
        const issues = [
          ...documentErrors(t, form.format, value.definition.content),
          ...displayRulesErrors(form.format, value.definition),
        ]
        return issues.length > 0 ? { fields: { definition: issues } } : undefined
      },
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, saveDraft(value)),
    },
  })
  const editedDefinition = useSelector(draft.store, (state) => state.values.definition)
  const dirty = !isEqual(editedDefinition, saved.definition)
  const save = useSiteOnsiteFormsUpdate({
    mutation: {
      mutationKey: formDraftSaveKey(workspaceId, onsiteFormId),
      onSuccess: (updated) => {
        actionFeedback.success(t(($) => $.onsiteForms.saved))

        const next = updated.definition?.content
        if (updated.definition && isFormDocument(next)) {
          const nextDefinition = { ...updated.definition, content: next }
          draft.reset({ name: updated.name, definition: nextDefinition })
          setSaved({ definition: nextDefinition, revision: updated.revision })
        }
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.onsiteForms.saveError),
          draft,
        ),
    },
  })

  async function saveDraft(value: typeof defaults) {
    await save.mutateAsync({
      workspaceId,
      onsiteFormId,
      data: { ...value, definition: writable(value.definition) },
    })
  }

  return (
    <>
      <LeaveDialog dirty={dirty} message={t(($) => $.onsiteForms.leaveDesign)} />
      <draft.AppField name="definition">
        {(field) => {
          const issues = refusalsAt({ definition: field.state.meta }, 'definition')
          // A banner has one screen: it sends nothing, so it has nothing to thank for.
          const { content } = field.state.value
          const hasSteps = asksSignup(form.format, content) || content.root.props.success.length > 0
          const shownStep = hasSteps ? step : FormStep.capture
          const afterSubmit = workspace && afterSubmitOf(content, workspace.requireVerifiedAddress)
          function canvasError(id: string, prop: string) {
            const slots = field.state.value.content.root.props
            for (const stepKey of Object.values(FormStep)) {
              const index = slots[stepKey].findIndex((block) => block.props.id === id)
              if (index !== -1) {
                return issues.find(
                  ({ path }) => path === `content.root.props.${stepKey}[${index}].props.${prop}`,
                )?.message
              }
            }
            return undefined
          }
          return (
            <>
              <PageHeader
                title={t(($) => $.actions.editNamed, { name: form.name })}
                rightSection={<FormStatus form={form} />}
                description="onsiteForms"
                trail={<FormsTrail workspaceId={workspaceId} />}
              >
                <FormPublication
                  form={form}
                  workspaceId={workspaceId}
                  dirty={dirty}
                  onReverted={async () => {
                    if (stillHere()) {
                      await navigate({ ...target, ignoreBlocker: true })
                    }
                  }}
                >
                  <ViewLink target={target} />
                </FormPublication>
              </PageHeader>
              <SaveForm id={saveId} form={draft} pending={save.isPending}>
                <Stack>
                  <Group justify="space-between">
                    {form.draftVersion !== null && (
                      <PreviewSavedDraft
                        key={saved.revision}
                        path={{ workspaceId, onsiteFormId }}
                        revision={saved.revision}
                      />
                    )}
                    {hasSteps && (
                      <SegmentedControl
                        aria-label={t(($) => $.onsiteForms.step)}
                        value={shownStep}
                        onChange={(value) => {
                          if (isOneOf(Object.values(FormStep), value)) {
                            setStep(value)
                          }
                        }}
                        data={Object.values(FormStep).map((value) => ({
                          value,
                          label: stepLabel(t, value),
                        }))}
                      />
                    )}
                  </Group>
                  {afterSubmit && (
                    <AfterSubmit workspaceId={workspaceId} afterSubmit={afterSubmit} />
                  )}
                  {issues
                    .filter(
                      ({ path }) =>
                        !path ||
                        path === 'content' ||
                        /^content\.root\.props\.(capture|success)(?:\[\d+\])?$/.test(path),
                    )
                    .map(({ path, message }) => (
                      <Text key={path + message} role="alert" size="sm" c="red">
                        {message}
                      </Text>
                    ))}
                  <Accordion variant="separated">
                    <Accordion.Item value="display">
                      <Accordion.Control>{t(($) => $.onsiteForms.display.title)}</Accordion.Control>
                      <Accordion.Panel>
                        <DisplayRules
                          format={form.format}
                          workspaceId={workspaceId}
                          liveSegment={form.liveSegment}
                          definition={field.state.value}
                          savedDefinition={saved.definition}
                          issues={issues}
                          onChange={(value) =>
                            field.handleChange({ ...value, content: field.state.value.content })
                          }
                        />
                      </Accordion.Panel>
                    </Accordion.Item>
                  </Accordion>
                </Stack>
              </SaveForm>
              <Box inert={save.isPending}>
                <CanvasFieldError value={canvasError}>
                  <CanvasFormat value={form.format}>
                    <CanvasStep value={shownStep}>
                      <Puck
                        key={saved.revision}
                        config={config}
                        headerTitle={t(($) => $.onsiteForms.resourceName)}
                        data={saved.definition.content}
                        plugins={canvasPlugins}
                        overrides={canvasOverrides}
                        height="70vh"
                        viewports={viewports}
                        onChange={(data) => {
                          if (isFormDocument(data)) {
                            field.handleChange({ ...field.state.value, content: data })
                          }
                        }}
                      />
                    </CanvasStep>
                  </CanvasFormat>
                </CanvasFieldError>
              </Box>
              <Group justify="flex-end">
                <Button disabled={!dirty} loading={save.isPending} form={saveId} type="submit">
                  {t(($) => $.onsiteForms.saveDraft)}
                </Button>
              </Group>
            </>
          )
        }}
      </draft.AppField>
    </>
  )
}

// A value a display rule needs, which the contract leaves free: blank text is not one.
const filled = (message: () => string) => z.string().trim().min(1, { error: message })

const urlRule = zSiteOnsiteFormUrlRule
  .extend({ value: filled(() => i18n.t(($) => $.onsiteForms.display.urlRequired)) })
  .exactOptional()

// The display rules as the editor checks them: the contract's definition, with each rule that is
// switched on holding its value.
const displayRules = zSiteOnsiteFormDefinition.extend({
  schedule: zFormScheduleInput
    .extend({
      startsAt: filled(() => i18n.t(($) => $.onsiteForms.display.scheduleRequired)),
      endsAt: filled(() => i18n.t(($) => $.onsiteForms.display.scheduleRequired)),
    })
    .exactOptional(),
  clickSelector: filled(() =>
    i18n.t(($) => $.onsiteForms.display.selectorRequired),
  ).exactOptional(),
  urlInclude: urlRule,
  urlExclude: urlRule,
  entryReferrer: urlRule,
})

// The pinned Segment version is read-only: the server takes it at Publish, and a write never names it.
function writable(definition: SiteOnsiteFormEditableDefinition) {
  return omit(definition, ['segmentVersion'])
}

function displayRulesErrors(
  format: SiteOnsiteFormFormat,
  definition: SiteOnsiteFormEditableDefinition,
) {
  const parsed = displayRules.safeParse(writable(definition))
  const issues = (parsed.error?.issues ?? []).map(({ path, message }) => ({
    path: path.join('.'),
    message,
  }))
  if (format === 'embedded' && !definition.placement?.trim()) {
    issues.push({ path: 'placement', message: i18n.t(($) => $.onsiteForms.placementRequired) })
  }
  return issues
}
