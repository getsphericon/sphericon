import { Alert, Button, Code, Group, HoverCard, List, ScrollArea, Text } from '@mantine/core'
import { IconAlertTriangle } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import type { LintFinding } from '../generated/site-orval/models.ts'

// LintWarnings shows the email lint's warnings of a saved message (ADR 0040, ADR 0188): advice that
// never blocks a save, a Schedule or a Publish. Each is shown by what the server says of it, its
// message, with the element and the value it names, whatever its code: a new check shows without a
// change here. The element and the value quote the message or the Brand kit, untrusted text that
// is only ever rendered as text. Nothing renders while there is no warning.
export function LintWarnings({
  warnings,
  title,
  compact = false,
}: {
  warnings: LintFinding[] | undefined
  // What the warnings are about, when it is not the message on screen (an Automation's Step).
  title?: string
  compact?: boolean
}) {
  const { t } = useTranslation()
  if (warnings === undefined || warnings.length === 0) {
    return null
  }
  const label = title ?? t(($) => $.lintWarnings.title, { count: warnings.length })
  const findings = (
    <List size="sm" spacing="xs" styles={{ itemLabel: { overflowWrap: 'anywhere' } }}>
      {warnings.map((warning, index) => (
        // oxlint-disable-next-line react/no-array-index-key -- a message may hold two findings alike; the list is the server's, in its order
        <List.Item key={`${warning.code}-${index}`}>
          <Text size="sm">{warning.message}</Text>
          {(warning.element !== undefined || warning.detail !== undefined) && (
            <Group gap="xs" wrap="wrap">
              {warning.element !== undefined && <Code>{warning.element}</Code>}
              {warning.detail !== undefined && <Code>{warning.detail}</Code>}
            </Group>
          )}
        </List.Item>
      ))}
    </List>
  )
  if (compact) {
    return (
      <HoverCard
        role="tooltip"
        position="bottom-start"
        width="min(26rem, calc(100vw - 2rem))"
        events={{ touch: true }}
        interactive
      >
        <HoverCard.Target>
          <Button
            me="auto"
            size="compact-sm"
            variant="default"
            aria-label={label}
            leftSection={<IconAlertTriangle size={14} aria-hidden />}
          >
            {warnings.length}
          </Button>
        </HoverCard.Target>
        <HoverCard.Dropdown>
          <Text fw={600} size="sm" mb="xs">
            {label}
          </Text>
          <ScrollArea.Autosize mah="55dvh">{findings}</ScrollArea.Autosize>
        </HoverCard.Dropdown>
      </HoverCard>
    )
  }
  return (
    <Alert color="yellow" variant="light" icon={<IconAlertTriangle size={16} />} title={label}>
      {findings}
    </Alert>
  )
}
