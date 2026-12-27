import { Box, Button, Modal } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconEye } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import type { WhatsAppContent, WhatsAppTemplate } from '../../generated/site-orval/models.ts'
import { useSiteWhatsAppPreviewCreate } from '../../generated/site-orval/site-whatsapp-preview/site-whatsapp-preview.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { getSiteFieldErrors } from '../../utils/apiErrors.ts'
import { PHONE_WIDTH } from '../../utils/messageWidth.ts'
import { ApiErrorAlert } from '../ApiErrorAlert.tsx'
import { Icon } from '../Icon.tsx'
import { BlockSkeleton } from '../Skeletons.tsx'
import { WhatsAppMessage } from './WhatsAppMessage.tsx'

// The Preview of a WhatsApp message (ADR 0210): the values as the editor holds them, unsaved,
// rendered by the server for a sample Contact as a send renders them, written into the template's
// text. `content` reads what the editor holds when the Preview opens.
export function WhatsAppPreview({
  template,
  content,
}: {
  template: WhatsAppTemplate
  content: () => WhatsAppContent
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const [opened, { open, close }] = useDisclosure(false)
  // A value the server cannot render shows its reasons in the modal; any other failure is the toast.
  const render = useSiteWhatsAppPreviewCreate({
    mutation: {
      meta: { invalidates: false },
      onError: (error) => {
        if (getSiteFieldErrors(error) === undefined) {
          actionFeedback.error(
            error,
            t(($) => $.whatsappEditor.previewFailedTitle),
          )
        }
      },
    },
  })
  const reasons = Object.values(getSiteFieldErrors(render.error) ?? {})

  return (
    <>
      <Button
        size="compact-sm"
        variant="default"
        leftSection={<Icon icon={IconEye} />}
        onClick={() => {
          render.reset()
          render.mutate({ workspaceId, data: { content: content() } })
          open()
        }}
      >
        {t(($) => $.messageEditor.previewButton)}
      </Button>
      <Modal opened={opened} onClose={close} title={t(($) => $.messageEditor.previewTitle)}>
        <Box maw={PHONE_WIDTH} mx="auto">
          {render.isPending ? <BlockSkeleton /> : null}
          {reasons.length > 0 ? (
            <ApiErrorAlert
              error={render.error}
              title={t(($) => $.whatsappEditor.previewRefusedTitle)}
              message={reasons.join(' ')}
            />
          ) : null}
          {render.data === undefined ? null : (
            <Box component="figure" m={0} aria-label={t(($) => $.messageEditor.previewTitle)}>
              <WhatsAppMessage template={template} values={render.data} />
            </Box>
          )}
        </Box>
      </Modal>
    </>
  )
}
