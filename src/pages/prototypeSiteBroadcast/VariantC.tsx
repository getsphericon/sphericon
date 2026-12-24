/* oxlint-disable react/jsx-no-literals, typescript/no-non-null-assertion -- a throwaway prototype, never merged */
// PROTOTYPE — throwaway (getsphericon/sphericon#3047). C: made for this message. Three questions on the
// left; on the right both places at once, each turned on where it is seen, with its own problems
// under it; the test does both ways.
import {
  Alert,
  Anchor,
  Button,
  Collapse,
  Drawer,
  Grid,
  Group,
  Paper,
  SegmentedControl,
  Stack,
  Switch,
  Text,
  TextInput,
  Title,
  Select,
} from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useState } from 'react'

import { endText, people } from './model.ts'
import type { EditorProps } from './model.ts'
import {
  Checks,
  ContentFields,
  EndFields,
  FormatFields,
  InboxItemView,
  InboxNote,
  PageRuleFields,
  PersonSelect,
  ReviewModal,
  SitePage,
  slotsOf,
} from './parts.tsx'

const DEADLINE =
  /\b(until|till|by|before|ends?|today|tomorrow|tonight|midnight|deadline|last day)\b/i

export function VariantC({ draft, set, site }: EditorProps) {
  const [who, setWho] = useState('maya')
  const [device, setDevice] = useState('desktop')
  const [rules, showRules] = useDisclosure()
  const [split, splitting] = useDisclosure()
  const [test, testing] = useDisclosure()
  const [review, reviewing] = useDisclosure()
  const person = people.find(({ key }) => key === who) ?? people[0]!
  const slots = slotsOf(draft, person)
  const silent = draft.expiry === 'date' && !DEADLINE.test(`${draft.title} ${draft.text}`)
  return (
    <Stack>
      <Group justify="space-between" align="end">
        <Group align="end">
          <TextInput
            label="Name"
            w={280}
            value={draft.name}
            onChange={(e) => set({ name: e.currentTarget.value })}
          />
          <Select
            label="To"
            w={220}
            defaultValue="Active learners"
            data={['Active learners', 'All contacts']}
          />
        </Group>
        <Group>
          <Button variant="default">Save</Button>
          <Button variant="default" onClick={testing.open}>
            Test
          </Button>
          <Button onClick={reviewing.open}>Review and send</Button>
        </Group>
      </Group>
      <Grid gap="xl">
        <Grid.Col span={5}>
          <Stack gap="xl">
            <Stack gap="xs">
              <Title order={3}>What does it say?</Title>
              <ContentFields draft={draft} set={set} />
              <Checks draft={draft} site={site} about={['content']} />
              {draft.display && draft.inbox && (
                <Text size="xs" c="dimmed">
                  One text for the page and the Inbox.{' '}
                  <Anchor component="button" size="xs" onClick={splitting.toggle}>
                    Need different texts?
                  </Anchor>
                </Text>
              )}
              <Collapse expanded={split}>
                <Alert title="That is two broadcasts">
                  Each person then gets two messages: both count in the report and in the Frequency
                  cap, and closing or buying from one does not end the other.
                  <Group mt="xs">
                    <Button size="compact-sm" variant="default">
                      Split into two broadcasts
                    </Button>
                  </Group>
                </Alert>
              </Collapse>
            </Stack>
            <Stack gap="xs">
              <Title order={3}>When does it end?</Title>
              <EndFields draft={draft} set={set} />
              <Text size="sm">
                It leaves the page and the Inbox {endText(draft)}. People are not shown this.
              </Text>
              {silent && (
                <Alert color="orange" p="xs">
                  The text does not say that the offer ends.{' '}
                  <Anchor
                    component="button"
                    size="sm"
                    onClick={() => set({ text: `${draft.text} Until ${draft.date}.` })}
                  >
                    Add "Until {draft.date}."
                  </Anchor>
                </Alert>
              )}
            </Stack>
          </Stack>
        </Grid.Col>
        <Grid.Col span={7}>
          <Stack>
            <Group justify="space-between" align="end">
              <Title order={3}>Where is it seen?</Title>
              <Group align="end">
                <PersonSelect value={who} onChange={setWho} />
                <SegmentedControl
                  size="xs"
                  value={device}
                  onChange={setDevice}
                  data={[
                    { value: 'desktop', label: 'Desktop' },
                    { value: 'phone', label: 'Phone' },
                  ]}
                />
              </Group>
            </Group>
            <Paper withBorder p="md">
              <Stack gap="sm">
                <Switch
                  label="On a page of the site, until the person closes it"
                  checked={draft.display}
                  onChange={(e) => set({ display: e.currentTarget.checked })}
                />
                {draft.display && (
                  <>
                    <FormatFields draft={draft} set={set} />
                    <SitePage
                      draft={draft}
                      slots={slots}
                      site={site}
                      phone={device === 'phone'}
                      height={device === 'phone' ? 600 : 480}
                    />
                    <Checks draft={draft} site={site} about={['display']} />
                    <Text size="sm">
                      {draft.include ? `Only on ${draft.include}` : 'On any page'}
                      {draft.exclude && `, not on ${draft.exclude}`},{' '}
                      {draft.device === 'all' ? 'any device' : draft.device}.{' '}
                      <Anchor component="button" size="sm" onClick={showRules.toggle}>
                        {rules ? 'Done' : 'Change'}
                      </Anchor>
                    </Text>
                    <Collapse expanded={rules}>
                      <Stack gap="sm">
                        <PageRuleFields draft={draft} set={set} />
                      </Stack>
                    </Collapse>
                  </>
                )}
              </Stack>
            </Paper>
            <Paper withBorder p="md">
              <Stack gap="sm">
                <Switch
                  label="In the Inbox on the site, to come back to"
                  checked={draft.inbox}
                  onChange={(e) => set({ inbox: e.currentTarget.checked })}
                />
                {draft.inbox && (
                  <>
                    <InboxItemView draft={draft} slots={slots} />
                    <InboxNote />
                    <Checks draft={draft} site={site} about={['inbox']} />
                  </>
                )}
              </Stack>
            </Paper>
          </Stack>
        </Grid.Col>
      </Grid>
      <Drawer opened={test} onClose={testing.close} position="right" title="Test">
        <Stack gap="xl">
          <Stack gap="xs">
            <Title order={4}>1. See it on your site</Title>
            <Text size="sm">
              Opens the saved draft on a real page, for you only. Checks the Placement and the look.
              Sends nothing.
            </Text>
            <TextInput label="Page" defaultValue="https://brightpath.example/courses" />
            <Button variant="default">Open the page</Button>
          </Stack>
          <Stack gap="xs">
            <Title order={4}>2. Send it to yourself</Title>
            <Text size="sm">
              A real message to one Contact, on the page and in the Inbox. Sign in to your site as
              them. It is in no report and ends in a day.
            </Text>
            <TextInput label="Contact" defaultValue="maya@brightpath.example" />
            <Button variant="default">Send test</Button>
          </Stack>
        </Stack>
      </Drawer>
      <ReviewModal draft={draft} site={site} opened={review} onClose={reviewing.close} />
    </Stack>
  )
}
