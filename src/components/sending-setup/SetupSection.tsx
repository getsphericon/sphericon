import { Stack, Text } from '@mantine/core'
import type { ReactNode } from 'react'
import { useId } from 'react'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../PageHeader.tsx'
import { StatusIndicator } from '../StatusIndicator.tsx'

// SetupSection is one part of a sender's setup: a region named by its heading, marked done or to
// do in words. A finished part is its heading and one line, with what is still worth reading of it
// below; an open one shows what is left. A section without `done` is only a region (the readiness lines).
export function SetupSection({
  title,
  done,
  doneText,
  doneDetails,
  actions,
  children,
}: {
  title: string
  done?: boolean
  doneText?: string
  doneDetails?: ReactNode
  // The section's controls, at the right of its heading (docs/standards/ui.md, "Page header").
  actions?: ReactNode
  children?: ReactNode
}) {
  const { t } = useTranslation()
  const headingId = useId()
  return (
    <Stack component="section" aria-labelledby={headingId} gap="sm">
      <PageHeader
        order={2}
        title={title}
        headingProps={{ id: headingId }}
        rightSection={
          done === undefined ? undefined : (
            <StatusIndicator type={done ? 'success' : 'notStarted'}>
              {done
                ? t(($) => $.settings.sendingProviders.setup.done)
                : t(($) => $.settings.sendingProviders.setup.toDo)}
            </StatusIndicator>
          )
        }
      >
        {actions}
      </PageHeader>
      {done && doneText ? (
        <>
          <Text size="sm">{doneText}</Text>
          {doneDetails}
        </>
      ) : (
        children
      )}
    </Stack>
  )
}
