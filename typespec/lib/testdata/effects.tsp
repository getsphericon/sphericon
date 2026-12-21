import "@typespec/http";
import "../../external/effect.tsp";
import "../../external/transport/scopes.tsp";

using Sphericon;
using TypeSpec.Http;

@service
@everyOperationDeclares("effect")
namespace Fixture;

// expect-next-line: sphericon/effect-missing
@post op missing(): void;

@get op implicitRead(): void;

@route("/read")
@get
@effect(Effect.read)
op explicitRead(): void;

@route("/publish")
@post
@effect(Effect.send)
@requiresScopes(#[ApiTokenScope.broadcastsWrite, ApiTokenScope.broadcastsSend])
op publish(): void;

@route("/preview")
@post
@effect(Effect.read)
op preview(): void;

// expect-next-line: sphericon/effect-get
@route("/changing")
@get
@effect(Effect.change)
op changing(): void;

// expect-next-line: sphericon/effect-send-scope
@route("/schedule")
@post
@effect(Effect.change)
@requiresScopes(#[ApiTokenScope.broadcastsSend])
op schedule(): void;

// expect-next-line: sphericon/effect-send-scope
@route("/edit")
@post
@effect(Effect.send)
@requiresScopes(#[ApiTokenScope.broadcastsWrite])
op edit(): void;

interface Missing<T> {
  // expect-next-line: sphericon/effect-missing
  @post save(@body body: T): void;
}

@route("/first")
interface First extends Missing<string> {}
@route("/second")
interface Second extends Missing<int32> {}
