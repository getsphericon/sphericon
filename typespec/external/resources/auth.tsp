using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace Sphericon;

model ApiTokenInfo {
  id: EntityId;
  name: string;
  scopes: ApiTokenScope[];
  expiresAt: Timestamp | null;
  revokedAt: Timestamp | null;
  lastUsedAt: Timestamp | null;
  createdAt: Timestamp;
  updatedAt: Timestamp;
}

model ApiTokenListResponse {
  items: ApiTokenInfo[];
}

model CreateApiTokenInput {
  name: Name;
  scopes: ApiTokenScope[];
  expiresAt?: Timestamp | null;
}

model CreateApiTokenResponse {
  token: string;
  tokenInfo: ApiTokenInfo;
}

@route("/auth")
@tag("Auth")
namespace Auth {
  @post
  @route("/tokens")
  @requiresScopes(#[ApiTokenScope.tokensWrite])
  @effect(Effect.create)
  op tokensCreate(@body body: CreateApiTokenInput):
    | {
        @statusCode statusCode: 201;
        @body body: CreateApiTokenResponse;
      }
    | Problem;

  @get
  @route("/tokens")
  @requiresScopes(#[ApiTokenScope.tokensRead])
  op tokensList(): ApiTokenListResponse | Problem;

  @delete
  @route("/tokens/{id}")
  @requiresScopes(#[ApiTokenScope.tokensWrite])
  @effect(Effect.remove)
  op tokensDelete(@path id: EntityId): NoContentResponse | Problem;

  @get
  @route("/me")
  @requiresScopes(#[])
  op meGet(): ApiTokenInfo | Problem;

  @post
  @route("/tokens/bootstrap")
  @useAuth([])
  @requiresScopes(#[])
  @effect(Effect.create)
  op tokensBootstrap(
    @header("X-Bootstrap-Token") bootstrapToken: string,
    @body body: CreateApiTokenInput,
  ):
    | {
        @statusCode statusCode: 201;
        @body body: CreateApiTokenResponse;
      }
    | Problem;
}
