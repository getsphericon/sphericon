import "../transport/scopes.tsp";

using TypeSpec.Http;

namespace Sphericon;

/** What an MCP client (dynamically registered) is asking permission for, as
 * validated by the authorization server. Rendered on the consent screen. */
model SiteOAuthAuthorizationRequest {
  /** Self-declared client name (untrusted: show as text) */
  clientName: string;

  /** Host of the client's metadata document URL when its client_id is one; absent for a registered client */
  clientHost?: string;

  /** The URL the user is sent back to */
  redirectUri: string;

  /** The redirect URI is on a loopback host: any program on the user's machine can be listening there */
  localRedirect: boolean;

  /** Scopes the client asked for that sphericon will grant by default */
  scopes: GrantableScope[];

  /** Requested send-class scopes: granted only when the user opts in explicitly */
  sendScopes: SendScope[];

  /** Requested setup scopes (Sending domains, Integrations): granted only when the user opts in explicitly, apart from the send class */
  setupScopes: SetupScope[];

  /** The Permission a User must hold in the chosen Workspace to grant a requested scope, keyed by the scope; a scope absent here is any member's to grant (ADR 0061). The consent screen offers only what the User may grant, and the server refuses the rest. */
  requiredPermissions: Record<Permission>;

  /** The scopes of a connection to an Organization, which a consent that names one grants whole, whatever the client asked for (ADR 0412) */
  organizationScopes: OrganizationTokenScope[];
}

/** The user's consent to an authorization request */
model SiteOAuthConsentInput {
  clientId: string;
  redirectUri: string;

  /** Opaque client state, echoed back unchanged */
  state?: string;

  /** PKCE S256 challenge from the authorization request */
  codeChallenge: string;

  /** Space-delimited scopes from the authorization request */
  scope?: string;

  /** Id of the Workspace the Agent connection will belong to (the signed-in User must be a member). A consent names it or `organizationId`, not both */
  workspaceId?: EntityId;

  /** Id of the Organization the agent connection will belong to, in place of a Workspace: the signed-in User must be an Organization Owner of it. The connection manages its Workspaces and people and reads none of their data; the send, setup and Persistent approval choices mean nothing for it (ADR 0412) */
  organizationId?: EntityId;

  /** Opt in to the requested send-class scopes (default: not granted) */
  allowSend?: boolean;

  /** Give the Agent connection a Persistent approval (default: not given): a message to one address goes without asking a person each time (ADR 0365). Counts only with `allowSend` */
  allowPersistentApproval?: boolean;

  /** Opt in to the requested setup scopes (default: not granted); independent of `allowSend` */
  allowSetup?: boolean;

  ...SiteReauthentication;
}

/** The user's denial of an authorization request */
model SiteOAuthDenialInput {
  clientId: string;
  redirectUri: string;

  /** Opaque client state, echoed back unchanged */
  state?: string;

  /** Id of the Workspace the request was made for (the signed-in User must be a member). A denial names it or `organizationId` */
  workspaceId?: EntityId;

  /** Id of the Organization the request was made for (the signed-in User must be an Organization Owner of it) */
  organizationId?: EntityId;
}

/** Where to send the user's browser next (back to the client, with a code or an error) */
model SiteOAuthDecisionResult {
  @secret
  redirectUrl: string;
}

// An OAuth endpoint whose path the OAuth flow fixes (an authorization and a denial a browser follows).  The routes of its operations extend it.
@route("/oauth/authorization")
@tag("Site OAuth")
namespace SiteOAuth {
  /** Validate an OAuth authorization request for the consent screen */
  @get
  op describe(
    @query clientId: string,
    @query redirectUri: string,
    @query scope?: string,
  ):
    | {
        @statusCode statusCode: 200;
        @body body: SiteOAuthAuthorizationRequest;
      }
    | SiteErrorResponse;

  /** Consent to an OAuth authorization request as the signed-in user. Consenting creates an Agent connection tied to the User's Membership, so any member may consent; a scope whose Permission the User's Role lacks is refused (403 permission_required). It asks for the proof of identity, as adding a Passkey does: 403 on a wrong password (429 while the Login throttle's delay runs) or without a fresh proof for a User with no password. The owner is mailed once the client exchanges the code. A denial asks for none. */
  @post
  op consent(@body body: SiteOAuthConsentInput):
    | {
        @statusCode statusCode: 200;
        @body body: SiteOAuthDecisionResult;
      }
    | SiteErrorResponse;
}

// An OAuth endpoint whose path the OAuth flow fixes (an authorization and a denial a browser follows).  The routes of its operations extend it.
@route("/oauth/denials")
@tag("Site OAuth")
namespace SiteOAuthDenials {
  /** Deny an OAuth authorization request as the signed-in user: the answer sends the browser back to the client with `access_denied`. */
  @post
  op create(@body body: SiteOAuthDenialInput):
    | {
        @statusCode statusCode: 200;
        @body body: SiteOAuthDecisionResult;
      }
    | SiteErrorResponse;
}
