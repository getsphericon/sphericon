import { setupWorker } from 'msw/browser'

import {
  handleSiteAttentionGet,
  handleSiteAuthSignInProvidersList,
  handleSiteBrandKitGet,
  handleSiteIdentitiesList,
  handleSiteLegalDocumentsSignUpItemsList,
  handleSiteOptionalConsentsList,
  handleSiteOnsiteFormReportsGet,
  handleSiteAuthSessionPasskeyChallengeCreate,
  handleSitePasskeysList,
  handleSiteUserGetMe,
  handleSiteWorkspacesGetConfirmedOptIn,
  handleSiteWorkspacesGetEngagementTrackingDefault,
  handleSiteWorkspacesGetLinkIdentity,
  handleSiteWorkspacesGetTrackerConsent,
  handleSiteWorkspacesList,
} from '../generated/site/msw.gen.ts'
import { TIMESTAMPS, UNSAVED_BRAND_KIT, workspace } from './payloads.ts'
import { siteRefusal } from './siteRefusal.ts'

// The MSW service-worker worker of this test file (started and reset in setup.tsx). A test
// installs the generated `handle*` handlers it needs with `worker.use(...)`, over the default
// answers below of reads many pages make; resetting the worker after a test brings them back.
export const worker = setupWorker(
  // Every page with a message editor reads the Workspace's Brand kit, and the Workspace, which says
  // whether upload is on.
  handleSiteBrandKitGet({ body: UNSAVED_BRAND_KIT }),
  handleSiteWorkspacesList({ body: [workspace()] }),
  // The settings forms of a Workspace read the singleton each saves; by default every setting is at
  // its initial value. A test of a setting installs its own answer.
  handleSiteWorkspacesGetTrackerConsent({ body: { requireTrackerConsent: false, revision: 1 } }),
  handleSiteWorkspacesGetLinkIdentity({
    body: { linkIdentityEnabled: false, linkIdentityHosts: [], revision: 1 },
  }),
  handleSiteWorkspacesGetEngagementTrackingDefault({
    body: { engagementTrackingDefault: 'track', revision: 1 },
  }),
  handleSiteWorkspacesGetConfirmedOptIn({
    body: {
      enabled: false,
      consentStatementRequiredWithoutConfirmedOptIn: false,
      confirmationEmail: {
        fromEmail: '',
        fromName: '',
        subject: '',
        intro: '',
        defaults: { fromName: '', subject: '', intro: '' },
      },
      revision: 1,
    },
  }),
  // The login and sign-up pages ask which Sign-in providers are enabled; by default none are.
  handleSiteAuthSignInProvidersList({ body: { items: [], signUpOpen: true } }),
  // The sign-up form asks the Sign-up items in effect; by default the Instance has none.
  handleSiteLegalDocumentsSignUpItemsList({ body: { items: [] } }),
  // Account settings list the optional consents in effect; by default the Instance has none.
  handleSiteOptionalConsentsList({ body: { items: [] } }),
  // The account security page lists the User's Linked identities; by default there are none,
  // and a password to prove a link with.
  handleSiteIdentitiesList({
    body: { items: [], passwordSet: true, identityProofFresh: false },
  }),
  // ...and their Passkeys; by default none, and a password to prove with.
  handleSitePasskeysList({
    body: { items: [], available: true, passwordSet: true, identityProofFresh: false },
  }),
  // An on-site form without report activity has no recorded views or submissions.
  handleSiteOnsiteFormReportsGet({
    body: {
      totals: {
        views: 0,
        closes: 0,
        clicks: 0,
        submits: 0,
        newContacts: 0,
        submitRate: null,
        emailConfirmations: 0,
      },
      daily: [],
    },
  }),
  // The Workspace navigation counts what needs attention; by default nothing does.
  handleSiteAttentionGet({ body: { items: [] } }),
  // The header's user menu shows the signed-in User; a test about the User installs its own.
  handleSiteUserGetMe({
    body: {
      id: 'UserDefault01',
      name: 'Test User',
      email: 'user@example.test',
      emailVerified: true,
      timezone: null,
      regionalFormat: null,
      signupSurveyDue: false,
      createdAt: TIMESTAMPS.createdAt,
    },
  }),
  // The login page starts a Passkey ceremony in the background when the browser can autofill
  // one; by default the Instance offers none, so that begin is refused and the page stays quiet.
  handleSiteAuthSessionPasskeyChallengeCreate(() => siteRefusal(404)),
)
