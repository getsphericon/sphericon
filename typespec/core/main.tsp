// An internal generator input. No HTTP operations or client models are published here.
import "@typespec/openapi";
import "../lib/main.tsp";
import "../lib/system-event-policies.tsp";
import "./events.tsp";
import "./refusals.tsp";

@service(#{ title: "Core vocabulary" })
namespace Sphericon;
