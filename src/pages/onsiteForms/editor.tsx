import { Accordion, Alert, Box, Button, Group, SegmentedControl, Stack, Text } from '@mantine/core'
import { Puck, migrate } from '@puckeditor/core'
import type { Viewports } from '@puckeditor/core'

import '@puckeditor/core/puck.css'
import type { FormDocument } from '@sphericon/analytics/form-blocks'
import { isFormDocument } from '@sphericon/analytics/form-document'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQuery } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { isEqual } from 'es-toolkit'
import type { TFunction } from 'i18next'
import { useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { LeaveDialog } from '../../components/LeaveDialog.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { PageSkeleton } from '../../components/Skeletons.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteOnsiteFormsGetOptions,
  siteOnsiteFormsUpdateMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  SiteOnsiteFormDetail,
  SiteOnsiteFormEditableDefinition,
} from '../../generated/site/types.gen.ts'
import { zSiteOnsiteFormDefinition } from '../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route } from '../../routes/workspaces/$workspaceId/onsite-forms/$onsiteFormId/edit.tsx'
import { Route as detailRoute } from '../../routes/workspaces/$workspaceId/onsite-forms/$onsiteFormId/index.tsx'
import { canvasConfig, canvasOverrides, canvasPlugins } from './canvas.tsx'
import { DisplayRules } from './DisplayRules.tsx'
import { CanvasStep, documentError, stepLabel } from './document.ts'
import { formDraftSaveKey } from './mutations.ts'
import { PreviewSavedDraft } from './preview.tsx'
import { FormFormat } from './state.tsx'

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
    siteOnsiteFormsGetOptions({ path: { workspaceId, id: onsiteFormId } }),
  )
  const config = useMemo(() => canvasConfig(t), [t])
  const definition = form.definition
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
      <PageHeader title={t(($) => $.onsiteForms.editDesign)}>
        <Button
          renderRoot={(props) => <Link {...props} to={detailRoute.to} params={params} />}
          variant="default"
        >
          {form.name}
        </Button>
      </PageHeader>
      {form.format === 'popup' && !form.archivedAt && definition && document ? (
        <DraftEditor
          key={form.id}
          form={form}
          definition={definition}
          document={document}
          config={config}
        />
      ) : (
        <Alert color="red">{t(($) => $.onsiteForms.uneditable)}</Alert>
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
  const { t } = useTranslation()
  const { workspaceId, onsiteFormId } = Route.useParams()
  // Puck recomputes its starting viewport and replaces the first history entry when these change.
  const viewports = useMemo<Viewports>(
    () => [
      { width: 768, height: 'auto', label: t(($) => $.onsiteForms.desktop), icon: 'Monitor' },
      { width: 375, height: 'auto', label: t(($) => $.onsiteForms.phone), icon: 'Smartphone' },
    ],
    [t],
  )
  const [step, setStep] = useState<'capture' | 'success'>('capture')
  const defaults = { name: form.name, definition: { ...definition, content: document } }
  const [saved, setSaved] = useState({ definition: defaults.definition, revision: form.revision })
  const draft = useAppForm({
    defaultValues: defaults,
    validators: {
      onDynamic: ({ value }) => {
        const message =
          documentError(t, value.definition.content) ?? displayRulesError(t, value.definition)
        return message ? { fields: { definition: message } } : undefined
      },
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, saveDraft(value)),
    },
  })
  const editedDefinition = useSelector(draft.store, (state) => state.values.definition)
  const dirty = !isEqual(editedDefinition, saved.definition)
  const save = useResourceMutation({
    mutation: {
      ...siteOnsiteFormsUpdateMutation(),
      mutationKey: formDraftSaveKey(workspaceId, onsiteFormId),
    },
    successMessage: t(($) => $.onsiteForms.saved),
    errorTitle: t(($) => $.onsiteForms.saveError),
    form: draft,
    onDone: (updated) => {
      const next = updated.definition?.content
      if (updated.definition && isFormDocument(next)) {
        const nextDefinition = { ...updated.definition, content: next }
        draft.reset({ name: updated.name, definition: nextDefinition })
        setSaved({ definition: nextDefinition, revision: updated.revision })
      }
    },
  })

  async function saveDraft(value: typeof defaults) {
    await save.mutateAsync({ path: { workspaceId, id: onsiteFormId }, body: value })
  }

  return (
    <>
      <LeaveDialog dirty={dirty} message={t(($) => $.onsiteForms.leaveDesign)} />
      <draft.AppField name="definition">
        {(field) => (
          <>
            <SaveForm form={draft} pending={save.isPending}>
              <Stack>
                <Group justify="space-between">
                  <Group>
                    <Text>
                      <FormFormat format={form.format} />
                    </Text>
                    {form.draftVersion !== null && (
                      <PreviewSavedDraft
                        key={saved.revision}
                        path={{ workspaceId, id: onsiteFormId }}
                        revision={saved.revision}
                      />
                    )}
                  </Group>
                  <SegmentedControl
                    aria-label={t(($) => $.onsiteForms.step)}
                    value={step}
                    onChange={(value) => setStep(value === 'success' ? 'success' : 'capture')}
                    data={[
                      { value: 'capture', label: stepLabel(t, 'capture') },
                      { value: 'success', label: stepLabel(t, 'success') },
                    ]}
                  />
                  <Button disabled={!dirty} loading={save.isPending} type="submit">
                    {t(($) => $.onsiteForms.saveDraft)}
                  </Button>
                </Group>
                <Box role="alert">
                  <field.ErrorText />
                </Box>
                <Accordion variant="separated">
                  <Accordion.Item value="display">
                    <Accordion.Control>{t(($) => $.onsiteForms.display.title)}</Accordion.Control>
                    <Accordion.Panel>
                      <DisplayRules
                        definition={field.state.value}
                        savedDefinition={saved.definition}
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
              <CanvasStep value={step}>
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
            </Box>
          </>
        )}
      </draft.AppField>
    </>
  )
}

function displayRulesError(
  t: TFunction,
  definition: SiteOnsiteFormEditableDefinition,
): string | undefined {
  const { schedule, clickSelector, urlInclude, urlExclude, entryReferrer } = definition
  if (schedule && (!schedule.startsAt.trim() || !schedule.endsAt.trim())) {
    return t(($) => $.onsiteForms.display.scheduleRequired)
  }
  if (clickSelector !== undefined && !clickSelector.trim()) {
    return t(($) => $.onsiteForms.display.selectorRequired)
  }
  if ([urlInclude, urlExclude, entryReferrer].some((rule) => rule && !rule.value.trim())) {
    return t(($) => $.onsiteForms.display.urlRequired)
  }
  if (!zSiteOnsiteFormDefinition.safeParse(definition).success) {
    return t(($) => $.onsiteForms.display.invalid)
  }
  return undefined
}
