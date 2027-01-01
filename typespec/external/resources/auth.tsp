using TypeSpec.Http;

namespace Sphericon;

const ExampleApiToken: ApiTokenInfo = #{
  id: "3101",
  name: "CI deploy",
  scopes: #[ApiTokenScope.contactsRead, ApiTokenScope.contactsWrite],
  apiVersion: "2026-12-10",
  expiresAt: null,
  revokedAt: null,
  lastUsedAt: "2026-03-14T09:30:00Z",
  createdAt: "2026-02-01T08:00:00Z",
  updatedAt: "2026-02-01T08:00:00Z",
};

@example(ExampleApiToken)
model ApiTokenInfo {
  id: EntityId;
  name: string;
  scopes: ApiTokenScope[];

  /** The version of the API the token was created at and pins (ADR 0222): a request that sends no
   * `Sphericon-Version` is answered at it */
  apiVersion: PinnedApiVersion;

  expiresAt: Timestamp | null;
  revokedAt: Timestamp | null;
  lastUsedAt: Timestamp | null;
  createdAt: Timestamp;
  updatedAt: Timestamp;
}

/** A page of the Workspace's API tokens, ascending by id, with the exact totals (ADR 0342) */
@example(#{ items: #[ExampleApiToken], totalItems: 1, totalPages: 1 })
model ApiTokenPage is NumberedPage<ApiTokenInfo>;

@example(#{
  name: "CI deploy",
  scopes: #[ApiTokenScope.contactsRead, ApiTokenScope.contactsWrite],
  expiresAt: null,
})
model CreateApiTokenInput {
  name: Name;
  scopes: ApiTokenScope[];
  expiresAt?: Timestamp | null;
}

@example(#{ token: "sph_live_xxxxxxxxxxxxxxxx", tokenInfo: ExampleApiToken })
model CreateApiTokenResponse {
  @secret
  token: string;

  tokenInfo: ApiTokenInfo;
}

/** The one-time bootstrap token that authorizes creating the first API token of a Workspace */
@doc("The one-time bootstrap token that authorizes creating the first API token of a Workspace")
model BootstrapTokenAuth is ApiKeyAuth<
  ApiKeyLocation.header,
  "X-Bootstrap-Token"
>;

@tag("Tokens")
namespace Tokens {
  /** Create an API token for the Workspace; its secret is shown once, in this answer */
  @summary("Create an API token")
  @post
  // The API token has no resource model, and `/initial-tokens` is called with no token at all, so there is nothing to attach it to.
  @route("/tokens")
  @requiresScopes(#[ApiTokenScope.tokensWrite])
  @effect(Effect.create)
  op create(...IdempotencyKeyHeader, @body body: CreateApiTokenInput):
    | Created<CreateApiTokenResponse>
    | ApiProblem;

  /** List the Workspace's API tokens, ascending by id, a page at a time */
  @summary("List API tokens")
  @list
  @get
  // The API token has no resource model, and `/initial-tokens` is called with no token at all, so there is nothing to attach it to.
  @route("/tokens")
  @requiresScopes(#[ApiTokenScope.tokensRead])
  op list(...NumberedQuery): RateLimited<ApiTokenPage> | ApiProblem;

  /** Read an API token of the Workspace by id: what it is named, may do and when it was last used, never its secret */
  @summary("Read an API token")
  @get
  // The API token has no resource model, and `/initial-tokens` is called with no token at all, so there is nothing to attach it to.
  @route("/tokens/{tokenId}")
  @requiresScopes(#[ApiTokenScope.tokensRead])
  op get(
    /** The id of the API token */
    @path tokenId: EntityId,
  ): RateLimited<ApiTokenInfo> | ApiProblem;

  /** Revoke and delete an API token of the Workspace by id */
  @summary("Revoke an API token")
  @delete
  // The API token has no resource model, and `/initial-tokens` is called with no token at all, so there is nothing to attach it to.
  @route("/tokens/{tokenId}")
  @requiresScopes(#[ApiTokenScope.tokensWrite])
  @effect(Effect.remove)
  op delete(
    /** The id of the API token */
    @path tokenId: EntityId,
  ): NoContentRateLimited | ApiProblem;
}

@tag("Me")
namespace Me {
  /** Read the API token the call is made with: its name, scopes and when it was last used */
  @summary("Read the token in use")
  @get
  // The token the call is made with: a singleton with no id to `@key`.
  @route("/me")
  @requiresScopes(#[])
  op get(): RateLimited<ApiTokenInfo> | ApiProblem;
}

@tag("Tokens")
namespace InitialTokens {
  // It takes no Idempotency-Key, on purpose: a key is kept per API token and this call has none yet,
  // since it is the call that makes the Workspace's first one (ADR 0222).
  /** Create the first API token of a Workspace from the Instance's bootstrap token, without any other credential. The bootstrap token works once: after the call that mints, every call that presents it is refused with 409 `bootstrap_token_spent`, also once the minted token is revoked, and further tokens are created by an Owner or Admin in the app. A refused input does not spend it. It takes no `Idempotency-Key`: keys are kept per API token, and this call is made with none */
  @summary("Create the first API token")
  @post
  // The API token has no resource model, and `/initial-tokens` is called with no token at all, so there is nothing to attach it to.
  @route("/initial-tokens")
  @useAuth(BootstrapTokenAuth)
  @requiresScopes(#[])
  @effect(Effect.create)
  op create(@body body: CreateApiTokenInput):
    | Created<CreateApiTokenResponse>
    | ApiProblem;
}
