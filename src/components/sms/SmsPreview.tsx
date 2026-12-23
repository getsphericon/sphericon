import { Box, Button, Modal, Text } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconEye } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import type { SitePreviewSmsInput } from '../../generated/site-orval/models.ts'
import { useSiteSmsPreviewCreate } from '../../generated/site-orval/site-sms-preview/site-sms-preview.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { getSiteFieldErrors } from '../../utils/apiErrors.ts'
import { PHONE_WIDTH } from '../../utils/messageWidth.ts'
import { ApiErrorAlert } from '../ApiErrorAlert.tsx'
import { Icon } from '../Icon.tsx'
import { BlockSkeleton } from '../Skeletons.tsx'
import { SmsMessage } from './SmsMessage.tsx'

// The Preview of an SMS (ADR 0210): the text as its editor holds it, unsaved, rendered by the server
// for a sample Contact as a send renders it, with the parts it takes. `content` reads what the editor
// holds when the Preview opens.
export function SmsPreview({ content }: { content: () => SitePreviewSmsInput }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const [opened, { open, close }] = useDisclosure(false)
  // A text the server cannot render shows its reasons in the modal; any other failure is the toast.
  const render = useSiteSmsPreviewCreate({
    mutation: {
      meta: { invalidates: false },
      onError: (error) => {
        if (!(getSiteFieldErrors(error) !== undefined)) {
          actionFeedback.error(
            error,
            t(($) => $.smsEditor.previewFailedTitle),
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
          render.mutate({ workspaceId, data: content() })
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
