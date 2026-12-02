import { Alert, Code, Group } from '@mantine/core'
import type { ButtonProps } from '@mantine/core'

import { CopyTextButton } from '../../components/CopyTextButton.tsx'

// OneTimeSecret shows a value the API returns once (a token's secret, an invite link) with a copy
// button, under a notice that it will not be shown again.
export function OneTimeSecret({
  title,
  value,
  copySize = 'compact-xs',
}: {
  title: string
  value: string
  copySize?: ButtonProps['size']
}) {
  return (
    <Alert color="yellow" title={title}>
      <Group align="center" gap="sm" wrap="nowrap">
        <Code>{value}</Code>
        <CopyTextButton value={value} size={copySize} />
      </Group>
    </Alert>
  )
}
