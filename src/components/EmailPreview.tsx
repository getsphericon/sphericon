import { Box, Button, Modal, Tabs } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconEye } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import { siteEmailPreviewRenderMutation } from '../generated/site/@tanstack/react-query.gen.ts'
import type { SitePreviewEmailInput } from '../generated/site/types.gen.ts'
import { useResourceMutation } from '../hooks/useResourceMutation.ts'
import { Route as workspaceRoute } from '../routes/workspaces/$workspaceId/route.tsx'
import { getProblemFieldErrors } from '../utils/apiErrors.ts'
import { ApiErrorAlert } from './ApiErrorAlert.tsx'
import { MessageFrame } from './MessageFrame.tsx'
import { BlockSkeleton } from './Skeletons.tsx'

// The width of a phone's screen the email is shown at; the desktop frame takes the modal's width,
// wider than the email's 600 px.
const PHONE_WIDTH = 375

// The Preview of a message's content on email (ADR 0218): the content as its editor holds it,
// unsaved, rendered by the server as a save renders it, in the message frame at desktop and phone
// width. `content` reads what the editor holds when the Preview opens.
export function EmailPreview({ content }: { content: () => SitePreviewEmailInput }) {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const [opened, { open, close }] = useDisclosure(false)
  // A refused render shows its reasons in the modal, each as the server words it for a person; the
  // paths it lists them under are for a client, not for the person. Any other failure is the toast.
  const render = useResourceMutation({
    mutation: siteEmailPreviewRenderMutation(),
    invalidate: false,
    errorTitle: t(($) => $.emailEditor.previewFailedTitle),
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
