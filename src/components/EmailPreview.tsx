import { Box, Button, Modal, Tabs } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconEye } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import type { SitePreviewEmailInput } from '../generated/site-orval/models.ts'
import { useSiteEmailPreviewCreate } from '../generated/site-orval/site-email-preview/site-email-preview.ts'
import { useMutationFeedback } from '../hooks/useMutationFeedback.ts'
import { Route as workspaceRoute } from '../routes/workspaces/$workspaceId/route.tsx'
import { getSiteFieldErrors } from '../utils/apiErrors.ts'
import { PHONE_WIDTH } from '../utils/messageWidth.ts'
import { ApiErrorAlert } from './ApiErrorAlert.tsx'
import { Icon } from './Icon.tsx'
import { MessageFrame } from './MessageFrame.tsx'
import { BlockSkeleton } from './Skeletons.tsx'

// The Preview of a message's content on email (ADR 0218): the content as its editor holds it,
// unsaved, rendered by the server as a save renders it, in the message frame at desktop and phone
// width (PHONE_WIDTH; the desktop frame takes the modal's width, wider than the email's 600 px).
// `content` reads what the editor holds when the Preview opens.
export function EmailPreview({ content }: { content: () => SitePreviewEmailInput }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const [opened, { open, close }] = useDisclosure(false)
  // A refused render shows its reasons in the modal, each as the server words it for a person; the
  // paths it lists them under are for a client, not for the person. Any other failure is the toast.
  const render = useSiteEmailPreviewCreate({
    mutation: {
      meta: { invalidates: false },
      onError: (error) => {
        if (!(getSiteFieldErrors(error) !== undefined)) {
          actionFeedback.error(
            error,
            t(($) => $.emailEditor.previewFailedTitle),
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
        {t(($) => $.emailEditor.previewButton)}
      </Button>
      <Modal opened={opened} onClose={close} size="xl" title={t(($) => $.emailEditor.previewTitle)}>
        {render.isPending ? <BlockSkeleton /> : null}
        {reasons.length > 0 ? (
          <ApiErrorAlert
            error={render.error}
            title={t(($) => $.emailEditor.previewRefusedTitle)}
            message={reasons.join(' ')}
          />
        ) : null}
        {render.data === undefined ? null : (
          <Tabs defaultValue="desktop">
            <Tabs.List mb="sm">
              <Tabs.Tab value="desktop">{t(($) => $.emailEditor.previewDesktop)}</Tabs.Tab>
              <Tabs.Tab value="phone">{t(($) => $.emailEditor.previewPhone)}</Tabs.Tab>
            </Tabs.List>
            <Tabs.Panel value="desktop">
              <MessageFrame
                html={render.data.body}
                title={t(($) => $.emailEditor.previewDesktopTitle)}
              />
            </Tabs.Panel>
            <Tabs.Panel value="phone">
              <Box w={PHONE_WIDTH} mx="auto">
                <MessageFrame
                  html={render.data.body}
                  title={t(($) => $.emailEditor.previewPhoneTitle)}
                />
              </Box>
            </Tabs.Panel>
          </Tabs>
        )}
      </Modal>
    </>
  )
}
