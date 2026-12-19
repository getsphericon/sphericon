import { Anchor, Button, Card, List, Stack, Text, Title } from '@mantine/core'
import type { ReactNode } from 'react'
import { Link } from 'react-router'

import { comparedPlans } from '../tracking.ts'

// One page per live On-site form of the Brightpath fixtures (fixtures/onsite_forms.yml): each form's
// URL rule names its page, so a page shows its own form and no other.
const SCENARIOS = [
  {
    path: 'welcome',
    title: 'Welcome offer',
    shows: 'A popup three seconds after the page opens',
    audience: 'Anonymous visitors: sign up first and it no longer shows',
  },
  {
    path: 'guide',
    title: 'Free study guide',
    shows: 'A slide-in once half of the page is scrolled',
    audience: 'Everyone',
  },
  {
    path: 'webinar',
    title: 'Webinar registration',
    shows: 'A popup on a click of the "Save my seat" button',
    audience: 'Everyone',
  },
  {
    path: 'upgrade',
    title: 'Upgrade nudge',
    shows: 'A popup when the page tracks the compared_plans event',
    audience: 'Known visitors: sign up first',
  },
  {
    path: 'members',
    title: "Members' corner",
    shows: 'A bar on page load',
    audience: 'The "Pro & team members" Segment: sign up as mei.lin@proseware.example',
  },
  {
    path: 'leaving',
    title: 'Before you go',
    shows: 'A popup when the pointer leaves the window (desktop only)',
    audience: 'Everyone outside the "Pro & team members" Segment',
  },
  {
    path: 'newsletter',
    title: 'Newsletter',
    shows: 'An embedded form inside the page',
    audience: 'Everyone',
  },
] as const

type ScenarioPath = (typeof SCENARIOS)[number]['path']

function Scenario({ path, children }: { path: ScenarioPath; children?: ReactNode }) {
  const scenario = SCENARIOS.find((item) => item.path === path)
  if (!scenario) {
    throw new Error(`Unknown form scenario: ${path}`)
  }
  return (
    <Stack>
      <Anchor component={Link} to="/forms">
        ← All forms
      </Anchor>
      <Title order={1}>{scenario.title}</Title>
      <Card withBorder>
        <Text>
          <b>Shows:</b> {scenario.shows}
        </Text>
        <Text>
          <b>Audience:</b> {scenario.audience}
        </Text>
      </Card>
      {children}
    </Stack>
  )
}

export function FormsPage() {
  return (
    <Stack>
      <Title order={1}>On-site forms</Title>
      <Text>
        Each page below shows one live form of the Brightpath workspace. A closed form stays hidden
        until the next visit; a submitted one, for good. Open a private window to see them again.
      </Text>
      <List spacing="sm">
        {SCENARIOS.map((scenario) => (
          <List.Item key={scenario.path}>
            <Anchor component={Link} to={`/forms/${scenario.path}`}>
              {scenario.title}
            </Anchor>
            <Text size="sm" c="dimmed">
              {scenario.shows}. {scenario.audience}.
            </Text>
          </List.Item>
        ))}
      </List>
    </Stack>
  )
}

export function WelcomeFormPage() {
  return <Scenario path="welcome" />
}

const LESSONS = [
  'Pick one course and finish its first module before starting another.',
  'Block thirty minutes a day in your calendar, at the same time.',
  'Write a one-line summary after each lesson.',
  'Redo the exercises you got wrong a week later.',
  'Share what you built with the course community.',
  'Take the module quiz before you look at the answers.',
  'Review your summaries at the end of each week.',
  'Pair up with another learner for the final project.',
]

export function GuideFormPage() {
  return (
    <Scenario path="guide">
      {LESSONS.map((lesson, index) => (
        <Card key={lesson} withBorder mih={180}>
          <Title order={3}>Week {index + 1}</Title>
          <Text>{lesson}</Text>
        </Card>
      ))}
    </Scenario>
  )
}

export function WebinarFormPage() {
  return (
    <Scenario path="webinar">
      <Text>Live Q&amp;A with our instructors, Thursday at 6 pm.</Text>
      <Button data-form="webinar" w="fit-content">
        Save my seat
      </Button>
    </Scenario>
  )
}

export function UpgradeFormPage() {
  return (
    <Scenario path="upgrade">
      <Button onClick={comparedPlans} w="fit-content">
        Compare plans
      </Button>
    </Scenario>
  )
}

export function MembersFormPage() {
  return <Scenario path="members" />
}

export function LeavingFormPage() {
  return (
    <Scenario path="leaving">
      <Text>Move the pointer out of the top of the window.</Text>
    </Scenario>
  )
}

export function NewsletterFormPage() {
  return (
    <Scenario path="newsletter">
      <div data-sphericon-placement="newsletter" />
    </Scenario>
  )
}
