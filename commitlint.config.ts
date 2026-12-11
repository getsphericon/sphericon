import { RuleConfigSeverity } from '@commitlint/types'
import type { UserConfig } from '@commitlint/types'

// Conventional Commits drive release-please (versioning and changelog), so every
// commit on main must parse. Header limit is raised from the 100-char default to fit
// the project's descriptive scopes. The body and footer limit is above it: GitHub's squash lists
// the pull request's commits in its body, one `* <header>` line each (up to 122 characters).
export default {
  extends: ['@commitlint/config-conventional'],
  rules: {
    'header-max-length': [RuleConfigSeverity.Error, 'always', 120],
    'body-max-line-length': [RuleConfigSeverity.Error, 'always', 150],
    'footer-max-line-length': [RuleConfigSeverity.Error, 'always', 150],
  },
} satisfies UserConfig
