import { Paper, Text } from '@mantine/core'

// What an SMS Broadcast says: a bubble of its text, its lines kept. Merge tags stay as written.
export function SmsMessage({ text }: { text: string }) {
  return (
    <Paper withBorder radius="md" p="sm" maw={360}>
      <Text size="sm">
        {text.split('\n').flatMap((line, i) =>
          // oxlint-disable-next-line react/no-array-index-key -- the lines are only read, in their order, and two may be alike
          i === 0 ? [line] : [<br key={i} />, line],
        )}
      </Text>
    </Paper>
  )
}
