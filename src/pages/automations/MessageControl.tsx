import { Button, Group, Menu, Modal, Stack } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useSelector } from '@tanstack/react-form'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { EmailContentFields } from '../../components/EmailContentFields.tsx'
import { withForm } from '../../forms/useAppForm.ts'
import {
  siteTemplatesGetOptions,
  siteTemplatesListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { EmailDocument, MessageStyle } from '../../generated/site/types.gen.ts'
import { zSiteTemplatesListQuery } from '../../generated/site/zod.gen.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { useUploadGuard } from '../../hooks/useUploadGuard.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { maxPageSize } from '../../utils/bounds.ts'
import { NOTHING_BOUND } from '../../utils/mergeTags.ts'

// An email step's panel as its form holds it: the draft, its style given (the Brand kit's for a new
// step).
export interface EmailStepValues {
  integrationId: string | null
  subject: string
  previewText: string
  style: MessageStyle
  doc: EmailDocument | null
}

const noValues: EmailStepValues = {
  integrationId: null,
  subject: '',
  previewText: '',
  style: {
    backgroundColor: '',
    textColor: '',
    accentColor: '',
    buttonTextColor: '',
    headingFont: '',
    bodyFont: '',
    buttonRadius: 0,
  },
  doc: null,
}

// The side panel is narrow, so an email step's message (its preview text, its style and its
// document of Email blocks, ADR 0218) is written in a dialog opened from it; the server renders its
// body from them. The message may start from a Template, whose content is copied into the step.
export const MessageControl = withForm({
  defaultValues: noValues,
  props: { bound: NOTHING_BOUND },
  render: function Render({ form, bound }) {
    const { t } = useTranslation()
    const [opened, { open, close }] = useDisclosure(false)
    const { workspaceId } = workspaceRoute.useParams()
    const confirm = useConfirmation()
    const queryClient = useQueryClient()
    const written = useSelector(form.store, (state) => state.values.doc !== null)
    // Closing the dialog takes the editor away, and with it the address an upload puts into the
    // message: the dialog stays open until the upload answers. (A Save while one uploads is refused
    // for every write.)
    const uploadRunning = useUploadGuard()
    const done = () => {
      if (!uploadRunning()) {
        close()
      }
    }
    // The editor reads its document once, when it mounts: a copy mounts it again (its key below).
    const [copies, setCopies] = useState(0)

    const templates =
      useQuery({
        ...siteTemplatesListOptions({
          path: { workspaceId },
          query: { pageSize: maxPageSize(zSiteTemplatesListQuery) },
        }),
        enabled: opened,
      }).data?.items ?? []

    // A copy, never a reference (ADR 0003): the Template as it is stored now is read, and its
    // subject, preview text, style and document are written into the step; editing the Template
    // afterwards changes nothing here.
    const copy = useResourceMutation({
      mutation: {
        mutationFn: async (id: string) =>
          queryClient.query({
            ...siteTemplatesGetOptions({ path: { workspaceId, id } }),
            staleTime: 0,
          }),
      },
      invalidate: false,
      errorTitle: t(($) => $.alerts.templateLoadErrorTitle),
      onDone: (tpl) => {
        if (tpl.subject !== '') {
          form.setFieldValue('subject', tpl.subject)
        }
        form.setFieldValue('previewText', tpl.previewText)
        form.setFieldValue('style', tpl.style)
        form.setFieldValue('doc', tpl.doc)
        setCopies((n) => n + 1)
      },
    })

    // It replaces what is written, so a message that has content asks first.
    const applyTemplate = (id: string, name: string) => {
      if (!written) {
        copy.mutate(id)
        return
      }
      confirm({
        title: t(($) => $.automations.templateReplace.title),
        description: t(($) => $.automations.templateReplace.description, { template: name }),
        confirmLabel: t(($) => $.automations.templateReplace.confirm),
        destructive: true,
        onConfirm: () => copy.mutate(id),
      })
    }

    return (
      <Stack gap="xs">
        <Button variant="default" onClick={open}>
          {t(($) => $.automations.editMessage)}
        </Button>
        <Modal
          opened={opened}
          onClose={done}
          title={t(($) => $.automations.emailBodyLabel)}
          size="xl"
        >
          <Stack>
            {templates.length > 0 && (
              <Group>
                <Menu position="bottom-start">
                  <Menu.Target>
                    <Button variant="default" size="xs" loading={copy.isPending}>
                      {t(($) => $.automations.useTemplate)}
                    </Button>
                  </Menu.Target>
                  <Menu.Dropdown>
                    {templates.map((tpl) => (
                      <Menu.Item key={tpl.id} onClick={() => applyTemplate(tpl.id, tpl.name)}>
                        {tpl.name}
                      </Menu.Item>
                    ))}
                  </Menu.Dropdown>
                </Menu>
              </Group>
            )}
            {/* An Automation's message also binds the Event its Enrollment began on (#752) and
                those earlier Wait for events arrived on (ADR 0136). */}
            <EmailContentFields
              key={copies}
              form={form}
              fields={{ previewText: 'previewText', style: 'style', doc: 'doc' }}
              bound={bound}
            />
            <Button onClick={done}>{t(($) => $.automations.messageDone)}</Button>
          </Stack>
        </Modal>
      </Stack>
    )
  },
})
