import { Box, Button, Modal } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconEye } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import { siteTelegramPreviewRenderMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { getProblemFieldErrors } from '../../utils/apiErrors.ts'
import { PHONE_WIDTH } from '../../utils/messageWidth.ts'
import type { TelegramContentValue } from '../../utils/telegramContent.ts'
import { ApiErrorAlert } from '../ApiErrorAlert.tsx'
import { BlockSkeleton } from '../Skeletons.tsx'
import { TelegramPreview } from './TelegramPreview.tsx'

// The Preview of a Telegram message (ADR 0210): the text as its editor holds it, unsaved, rendered
// by the server for a sample Contact as a send renders it, drawn with the message's image and
// buttons. `content` reads what the editor holds when the Preview opens.
export function TelegramContentPreview({ content }: { content: () => TelegramContentValue }) {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const [opened, { open, close }] = useDisclosure(false)
  // A text the server cannot render shows its reasons in the modal; any other failure is the toast.
  const render = useResourceMutation({
    mutation: siteTelegramPreviewRenderMutation(),
    invalidate: false,
    errorTitle: t(($) => $.telegramEditor.previewFailedTitle),
    handleError: (error) => getProblemFieldErrors(error) !== undefined,
  })
  const reasons = Object.values(getProblemFieldErrors(render.error) ?? {}).flat()
  const shown = render.variables === undefined ? undefined : content()

  return (
    <>
      <Button
        size="compact-sm"
        variant="default"
        leftSection={<IconEye size={14} />}
        onClick={() => {
          render.reset()
          render.mutate({ path: { workspaceId }, body: { text: content().text } })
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
              title={t(($) => $.telegramEditor.previewRefusedTitle)}
              message={reasons.join(' ')}
            />
          ) : null}
          {render.data === undefined || shown === undefined ? null : (
            <TelegramPreview content={{ ...shown, text: render.data.text }} />
          )}
        </Box>
      </Modal>
    </>
  )
}
