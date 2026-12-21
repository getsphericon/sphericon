import { Button, Group, Modal, Stack, Text } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useSelector } from '@tanstack/react-form'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { ApiErrorAlert } from '../../components/ApiErrorAlert.tsx'
import { CopyTextButton } from '../../components/CopyTextButton.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { useSiteOnsiteFormsPreview } from '../../generated/site-orval/site-on-site-forms/site-on-site-forms.ts'
import type { SiteOnsiteFormsPreviewMutationVariables } from '../../generated/site-orval/site-on-site-forms/site-on-site-forms.ts'

interface PreviewProps {
  path: Omit<SiteOnsiteFormsPreviewMutationVariables, 'data'>
  revision: SiteOnsiteFormsPreviewMutationVariables['data']['revision']
}

export function PreviewSavedDraft(props: PreviewProps) {
  const { t } = useTranslation()
  const [opened, { open, close }] = useDisclosure()
  const title = t(($) => $.onsiteForms.previewSavedDraft)
  return (
    <>
      <Button type="button" variant="default" onClick={open}>
        {title}
      </Button>
      <Modal opened={opened} onClose={close} title={title}>
        {opened && <PreviewLinkForm {...props} />}
      </Modal>
    </>
  )
}

function PreviewLinkForm({ path, revision }: PreviewProps) {
  const { t } = useTranslation()
  const [preview, setPreview] = useState<{ input: string; href: string }>()
  const request = useSiteOnsiteFormsPreview({ mutation: { gcTime: 0 } })
  const form = useAppForm({
    defaultValues: { page: '' },
    validators: {
      onDynamic: ({ value }) =>
        parsePage(value.page)
          ? undefined
          : { fields: { page: t(($) => $.onsiteForms.previewInvalidPage) } },
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, issueLink(value.page)),
    },
    listeners: {
      onChange: () => {
        request.reset()
        setPreview(undefined)
      },
    },
  })
  const page = useSelector(form.store, (state) => state.values.page)
  const link = preview?.input === page ? preview.href : undefined

  async function issueLink(input: string) {
    const url = parsePage(input)
    if (!url) {
      return
    }
    const { token } = await request.mutateAsync({
      workspaceId: path.workspaceId,
      onsiteFormId: path.onsiteFormId,
      data: { revision },
    })
    url.hash += (url.hash ? '&' : '#') + 'sph_form_preview=' + token
    setPreview({ input, href: url.href })
  }

  return (
    <SaveForm form={form} pending={request.isPending}>
      <Stack>
        <Text size="sm">{t(($) => $.onsiteForms.previewDescription)}</Text>
        <form.AppField name="page">
          {(field) => (
            <field.TextField label={t(($) => $.onsiteForms.previewPage)} type="url" required />
          )}
        </form.AppField>
        {request.isError && (
          <ApiErrorAlert error={request.error} title={t(($) => $.onsiteForms.previewError)} />
        )}
        <Group justify="flex-end">
          {link ? (
            <>
              <CopyTextButton value={link} label={t(($) => $.onsiteForms.previewCopy)} />
              <Button component="a" href={link} target="_blank" rel="noopener noreferrer">
                {t(($) => $.onsiteForms.previewOpen)}
              </Button>
            </>
          ) : (
            <Button type="submit" loading={request.isPending}>
              {t(($) => $.onsiteForms.previewCreate)}
            </Button>
          )}
        </Group>
      </Stack>
    </SaveForm>
  )
}

function parsePage(value: string): URL | undefined {
  const url = URL.parse(value)
  if (url && ['http:', 'https:'].includes(url.protocol) && !url.username && !url.password) {
    return url
  }
  return undefined
}
