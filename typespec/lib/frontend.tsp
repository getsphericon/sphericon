import "./main.tsp";

namespace Sphericon;

/** A frontend POST that reads without changing state. No promise of caching or automatic replay. */
extern dec effect(target: Reflection.Operation, value: valueof "read");
