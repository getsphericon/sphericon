import { Box, Button, Modal } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconEye } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import { useSiteTelegramPreviewCreate } from '../../generated/site-orval/site-telegram-preview/site-telegram-preview.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { getSiteFieldErrors } from '../../utils/apiErrors.ts'
import { PHONE_WIDTH } from '../../utils/messageWidth.ts'
import type { TelegramContentValue } from '../../utils/telegramContent.ts'
import { ApiErrorAlert } from '../ApiErrorAlert.tsx'
import { Icon } from '../Icon.tsx'
import { BlockSkeleton } from '../Skeletons.tsx'
import { TelegramPreview } from './TelegramPreview.tsx'

// The Preview of a Telegram message (ADR 0210): the text as its editor holds it, unsaved, rendered
// by the server for a sample Contact as a send renders it, drawn with the message's image and
// buttons. `content` reads what the editor holds when the Preview opens.
export function TelegramContentPreview({ content }: { content: () => TelegramContentValue }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const [opened, { open, close }] = useDisclosure(false)
  // A text the server cannot render shows its reasons in the modal; any other failure is the toast.
  const render = useSiteTelegramPreviewCreate({
    mutation: {
      meta: { invalidates: false },
      onError: (error) => {
        if (!(getSiteFieldErrors(error) !== undefined)) {
          actionFeedback.error(
            error,
            t(($) => $.telegramEditor.previewFailedTitle),
          )
        }
      },
    },
  })
  const reasons = Object.values(getSiteFieldErrors(render.error) ?? {})
  const shown = render.variables === undefined ? undefined : content()

  return (
    <>
      <Button
        size="compact-sm"
        variant="default"
        leftSection={<Icon icon={IconEye} />}
        onClick={() => {
          render.reset()
          render.mutate({ workspaceId, data: { text: content().text } })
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
