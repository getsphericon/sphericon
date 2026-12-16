# The contract as Kiota reads it. Some OpenAPI shapes need an equivalent form for the SDKs.
#
# 1. A `$ref` with a sibling `description` (a property documented where it names a shared enum or
#    model). Kiota documents the shared type with whichever sibling it meets first, so the type's
#    summary changed from run to run. The sibling moves into an `allOf` wrapper, which documents
#    the property only and leaves the type its own description.
# 2. A nullable array of models, `anyOf: [{type: array, items: {$ref}}, {type: "null"}]`, which
#    sometimes lost the model's description. It is the same array with `type: [array, "null"]`.
# 3. A nullable Name refers to a scalar. Kiota treats the reference in anyOf as a model,
#    so use the same string schema directly with null in its type.
.components.schemas.Name as $name
| walk(
  if type == "object" and has("$ref") and has("description")
  then (del(."$ref")) + {allOf: [{"$ref": ."$ref"}]}
  elif type == "object" and (.anyOf | type) == "array" and (.anyOf | length) == 2
    and .anyOf[0].type == "array" and (.anyOf[0].items | has("$ref")?)
    and .anyOf[1] == {type: "null"}
  then (.anyOf[0] | .type = ["array", "null"]) + del(.anyOf)
  elif type == "object" and .anyOf? == [{"$ref": "#/components/schemas/Name"}, {type: "null"}]
  then ($name | del(.description) | .type = ["string", "null"]) + del(.anyOf)
  else . end
)
