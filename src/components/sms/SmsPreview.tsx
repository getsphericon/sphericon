import { Box, Button, Modal, Text } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconEye } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import { siteSmsPreviewRenderMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SitePreviewSmsInput } from '../../generated/site/types.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { getProblemFieldErrors } from '../../utils/apiErrors.ts'
import { PHONE_WIDTH } from '../../utils/messageWidth.ts'
import { ApiErrorAlert } from '../ApiErrorAlert.tsx'
import { BlockSkeleton } from '../Skeletons.tsx'
import { SmsMessage } from './SmsMessage.tsx'

// The Preview of an SMS (ADR 0210): the text as its editor holds it, unsaved, rendered by the server
// for a sample Contact as a send renders it, with the parts it takes. `content` reads what the editor
// holds when the Preview opens.
export function SmsPreview({ content }: { content: () => SitePreviewSmsInput }) {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const [opened, { open, close }] = useDisclosure(false)
  // A text the server cannot render shows its reasons in the modal; any other failure is the toast.
  const render = useResourceMutation({
    mutation: siteSmsPreviewRenderMutation(),
    invalidate: false,
    errorTitle: t(($) => $.smsEditor.previewFailedTitle),
    handleError: (error) => getProblemFieldErrors(error) !== undefined,
  })
  const reasons = Object.values(getProblemFieldErrors(render.error) ?? {}).flat()

  return (
    <>
      <Button
        size="compact-sm"
        variant="default"
        leftSection={<IconEye size={14} />}
        onClick={() => {
          render.reset()
          render.mutate({ path: { workspaceId }, body: content() })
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
              title={t(($) => $.smsEditor.previewRefusedTitle)}
              message={reasons.join(' ')}
            />
          ) : null}
          {render.data === undefined ? null : (
            <Box component="figure" m={0} aria-label={t(($) => $.messageEditor.previewTitle)}>
              <SmsMessage text={render.data.text} />
              <Text size="sm" c="dimmed" mt="xs">
                {t(($) => $.smsEditor.segments, { count: render.data.parts })}
              </Text>
            </Box>
          )}
        </Box>
      </Modal>
    </>
  )
}
