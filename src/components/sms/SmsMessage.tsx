import { Paper, Text } from '@mantine/core'

// What an SMS says: a bubble of its text, its lines kept, as given: a report shows the merge tags
// as written, a Preview rendered by the server for the sample Contact (SmsPreview).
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
