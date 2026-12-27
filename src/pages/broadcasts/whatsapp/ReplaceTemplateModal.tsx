import { Button, Group, Modal, Stack } from '@mantine/core'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { WhatsAppContentEditor } from '../../../components/whatsapp/WhatsAppContentEditor.tsx'
import { NO_TEMPLATE } from '../../../components/whatsapp/whatsappTemplate.ts'
import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { useAppForm } from '../../../forms/useAppForm.ts'
import { SiteReplaceWhatsAppTemplateInput as zSiteReplaceWhatsAppTemplateInput } from '../../../generated/site-orval/forms.ts'
import type {
  SiteWhatsAppBroadcastResource,
  WhatsAppContent,
} from '../../../generated/site-orval/models.ts'
import { useSiteWhatsAppBroadcastsReplaceTemplate } from '../../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { Route as workspaceRoute } from '../../../routes/workspaces/$workspaceId/route.tsx'
import { NOTHING_BOUND } from '../../../utils/mergeTags.ts'
import { useBroadcastSender } from '../useBroadcastSender.ts'

const replaceSchema = zSiteReplaceWhatsAppTemplateInput.pick({ content: true })
type Values = Omit<z.input<typeof replaceSchema>, 'content'> & { content: WhatsAppContent }

// Another template for a Broadcast held for the one it has (ADR 0079): its remaining recipients are
// sent the new one.
export function ReplaceTemplateModal({
  broadcast,
  opened,
  onClose,
}: {
  broadcast: SiteWhatsAppBroadcastResource
  opened: boolean
  onClose: () => void
}) {
  const { t } = useTranslation()
  return (
    <Modal
      opened={opened}
      onClose={onClose}
      title={t(($) => $.broadcasts.templateHold.pick)}
      size="lg"
    >
      {opened ? <ReplaceTemplateForm broadcast={broadcast} onClose={onClose} /> : null}
    </Modal>
  )
}

// Mounted with the modal, so each opening starts with no template picked.
function ReplaceTemplateForm({
  broadcast,
  onClose,
}: {
  broadcast: SiteWhatsAppBroadcastResource
  onClose: () => void
}) {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const sender = useBroadcastSender('whatsapp', broadcast.integrationId)
  const actionFeedback = useMutationFeedback()
  const blank: Values = { content: NO_TEMPLATE }
  const form = useAppForm({
    defaultValues: blank,
    validators: {
      onDynamic: replaceSchema,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, send(value)),
    },
  })
  const replace = useSiteWhatsAppBroadcastsReplaceTemplate({
    mutation: {
      onSuccess: () => {
        actionFeedback.success(t(($) => $.notifications.broadcastTemplateReplaced))
        onClose()
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.broadcastTemplateReplaceErrorTitle),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function send({ content }: Values) {
    await replace.mutateAsync({
      workspaceId,
      broadcastId: broadcast.id,
      data: { revision: broadcast.revision, content },
    })
  }

  return (
    <SaveForm form={form} pending={replace.isPending}>
      <Stack>
        {sender.selected ? (
          <WhatsAppContentEditor
            form={form}
            fields="content"
            integrationId={sender.selected.id}
            bound={NOTHING_BOUND}
          />
        ) : null}
        <Group justify="flex-end">
          <Button variant="default" onClick={onClose}>
            {t(($) => $.actions.cancel)}
          </Button>
          <Button type="submit" loading={replace.isPending}>
            {t(($) => $.broadcasts.templateHold.submit)}
          </Button>
        </Group>
      </Stack>
    </SaveForm>
  )
}
