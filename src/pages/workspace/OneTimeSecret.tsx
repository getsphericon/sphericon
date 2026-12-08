import { Alert } from '@mantine/core'

import { CopyField } from '../../components/CopyField.tsx'

// OneTimeSecret shows a value the API returns once (a token's secret, an invite link) in a field to
// copy, under a notice that it will not be shown again. A long value scrolls within the field and
// leaves the copy button whole.
export function OneTimeSecret({ title, value }: { title: string; value: string }) {
  return (
    <Alert color="yellow" title={title}>
      <CopyField value={value} aria-label={title} />
    </Alert>
  )
}
