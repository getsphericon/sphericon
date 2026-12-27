/* oxlint-disable -- PROTOTYPE, thrown away: never merged */
// PROTOTYPE, throwaway: sphericon#4065. How does a Staff member write a Sign-up line, and what do
// people see of it? Three variants of the Staff screen on /prototype/signup-line, switchable by
// `?variant=`. A route of its own, since the three screens share one state in memory.
import { Alert, Box, Container, SimpleGrid, Stack, Text, Title } from '@mantine/core'
import { getRouteApi } from '@tanstack/react-router'

import { PrototypeSwitcher, WhatPeopleSee } from './parts.tsx'
import { useSignupLines } from './state.ts'
import { VariantA, VariantB, VariantC } from './variants.tsx'

const route = getRouteApi('/prototype/signup-line')
const VARIANTS = { A: VariantA, B: VariantB, C: VariantC }
const NAMES = {
  A: 'Key, one field, no draft',
  B: 'The form is the editor',
  C: 'Name, link rows, saved draft',
}

export function SignupLinePrototype() {
  const { variant } = route.useSearch()
  const navigate = route.useNavigate()
  const store = useSignupLines()
  const Variant = VARIANTS[variant]
  return (
    <Container size="xl" py="lg" pb={96}>
      <Alert color="yellow" mb="lg">
        Prototype of #4065. Everything lives in memory: reload to start over.
      </Alert>
      <SimpleGrid cols={{ base: 1, md: 2 }} spacing="xl">
        <Stack>
          <Box>
            <Title order={2}>Staff console: Sign-up items</Title>
            <Text size="sm" c="dimmed">
              Publish here and watch the right side
            </Text>
          </Box>
          <Variant store={store} />
        </Stack>
        <Stack>
          <Box>
            <Title order={2}>What people see</Title>
            <Text size="sm" c="dimmed">
              The same in every variant
            </Text>
          </Box>
          <WhatPeopleSee store={store} />
        </Stack>
      </SimpleGrid>
      <PrototypeSwitcher
        current={variant}
        names={NAMES}
        onChange={(next) =>
          void navigate({ search: { variant: next as keyof typeof NAMES }, replace: true })
        }
      />
    </Container>
  )
}
