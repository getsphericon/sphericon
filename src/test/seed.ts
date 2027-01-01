import { faker } from '@faker-js/faker'
import { beforeEach } from 'vitest'

// The generated factories fill the fields a test does not name. The same seeds and the same "now" give
// the same values on every run, so a failure repeats. What a file makes as it loads has a seed of its
// own: it never gets the ids of what a test makes.
faker.setDefaultRefDate('2026-01-01T00:00:00Z')
faker.seed(2)
beforeEach(() => {
  faker.seed(1)
})
