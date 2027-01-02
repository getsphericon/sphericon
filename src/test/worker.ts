import { http } from 'msw'
import { setupWorker } from 'msw/browser'

import { getSiteAttentionGetMockHandler } from '../generated/site-orval/site-attention/site-attention.msw.ts'
import { getSiteAuthSignInProvidersListMockHandler } from '../generated/site-orval/site-auth/site-auth.msw.ts'
import { getSiteAuthSessionPasskeyChallengeCreateUrl } from '../generated/site-orval/site-auth/site-auth.ts'
import { getSiteBrandKitGetMockHandler } from '../generated/site-orval/site-brand-kit/site-brand-kit.msw.ts'
import { getSiteIdentitiesListMockHandler } from '../generated/site-orval/site-linked-identities/site-linked-identities.msw.ts'
import { getSiteOnsiteFormReportsGetMockHandler } from '../generated/site-orval/site-on-site-forms/site-on-site-forms.msw.ts'
import { getSitePasskeysListMockHandler } from '../generated/site-orval/site-passkeys/site-passkeys.msw.ts'
import { getSiteSignUpItemsListMockHandler } from '../generated/site-orval/site-sign-up-items/site-sign-up-items.msw.ts'
import {
  getSiteOptionalConsentsListMockHandler,
  getSiteFirstOrganizationGetMockHandler,
  getSiteUserGetMeMockHandler,
} from '../generated/site-orval/site-user/site-user.msw.ts'
import {
  getSiteWorkspacesListMockHandler,
  getSiteWorkspacesGetTrackerConsentMockHandler,
  getSiteWorkspacesGetExcludedReferrersMockHandler,
  getSiteWorkspacesGetVerifiedAddressRuleMockHandler,
  getSiteWorkspacesGetVisitorRetentionMockHandler,
  getSiteWorkspacesGetLinkIdentityMockHandler,
  getSiteWorkspacesGetEngagementTrackingDefaultMockHandler,
  getSiteWorkspacesGetConfirmationEmailMockHandler,
} from '../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { testId, TIMESTAMPS, UNSAVED_BRAND_KIT, workspace } from './payloads.ts'
import { siteRefusal } from './siteRefusal.ts'

// The MSW service-worker worker of this test file (started and reset in setup.tsx). A test
// installs the generated `get*MockHandler` handlers it needs with `worker.use(...)`, over the default
// answers below of reads many pages make; resetting the worker after a test brings them back.
export const worker = setupWorker(
  // Every page with a message editor reads the Workspace's Brand kit, and the Workspace, which says
  // whether upload is on.
  getSiteBrandKitGetMockHandler(UNSAVED_BRAND_KIT),
  getSiteWorkspacesListMockHandler([workspace()]),
  // The settings forms of a Workspace read the singleton each saves; by default every setting is at
  // its initial value. A test of a setting installs its own answer.
  getSiteWorkspacesGetTrackerConsentMockHandler({ requireTrackerConsent: false, revision: 1 }),
  getSiteWorkspacesGetLinkIdentityMockHandler({
    linkIdentityEnabled: false,
    linkIdentityHosts: [],
    revision: 1,
  }),
  getSiteWorkspacesGetExcludedReferrersMockHandler({ excludedReferrers: [], revision: 1 }),
  getSiteWorkspacesGetEngagementTrackingDefaultMockHandler({
    engagementTrackingDefault: 'track',
    revision: 1,
  }),
  getSiteWorkspacesGetVisitorRetentionMockHandler({ visitorRetention: '13m', revision: 1 }),
  getSiteWorkspacesGetVerifiedAddressRuleMockHandler({
    requireVerifiedAddress: true,
    heldBackAt: null,
    revision: 1,
  }),
  getSiteWorkspacesGetConfirmationEmailMockHandler({
    fromEmail: '',
    fromName: '',
    subject: '',
    intro: '',
    buttonLabel: '',
    closing: '',
    defaults: { fromName: '', subject: '', intro: '', buttonLabel: '', closing: '' },
    revision: 1,
  }),
  // The login and sign-up pages ask which Sign-in providers are enabled; by default none are.
  getSiteAuthSignInProvidersListMockHandler({ items: [], signUpOpen: true }),
  // The sign-up form asks the Sign-up items in effect; by default the Instance has none.
  getSiteSignUpItemsListMockHandler({ items: [] }),
  // Account settings list the optional consents in effect; by default the Instance has none.
  getSiteOptionalConsentsListMockHandler({ items: [] }),
  // The account security page lists the User's Linked identities; by default there are none,
  // and a password to prove a link with.
  getSiteIdentitiesListMockHandler({ items: [], passwordSet: true, identityProofFresh: false }),
  // ...and their Passkeys; by default none, and a password to prove with.
  getSitePasskeysListMockHandler({
    items: [],
    available: true,
    passwordSet: true,
    identityProofFresh: false,
  }),
  // An on-site form without report activity has no recorded views or submissions.
  getSiteOnsiteFormReportsGetMockHandler({
    versions: [],
    byDevice: [],
    capturedRevenue: '0',
    reportingCurrency: null,
    totals: {
      views: 0,
      closes: 0,
      clicks: 0,
      submits: 0,
      newContacts: 0,
      submitRate: null,
      emailConfirmations: 0,
      spam: 0,
    },
    daily: [],
  }),
  // The Workspace navigation counts what needs attention; by default nothing does.
  getSiteAttentionGetMockHandler({ items: [] }),
  // The header's user menu shows the signed-in User; a test about the User installs its own.
  getSiteUserGetMeMockHandler({
    id: testId(1),
    name: 'Test User',
    email: 'user@example.test',
    emailVerified: true,
    timezone: null,
    regionalFormat: null,
    signupSurveyDue: false,
    organizations: [],
    createdAt: TIMESTAMPS.createdAt,
  }),
  // A User with no Workspace is asked what to name their Organization; by default nothing is due.
  getSiteFirstOrganizationGetMockHandler({ due: false, name: '' }),
  // The login page starts a Passkey ceremony in the background when the browser can autofill
  // one; by default the Instance offers none, so that begin is refused and the page stays quiet.
  http.post(getSiteAuthSessionPasskeyChallengeCreateUrl(), () => siteRefusal(404)),
)
