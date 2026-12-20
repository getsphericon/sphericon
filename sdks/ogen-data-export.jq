# A Data export as ogen builds its server from. The contract answers it with one media type,
# `application/json`, a `ContactExportDocument`; ogen can only stream an `io.Reader` for a binary
# body, so the server is generated with `application/octet-stream` listed before it: the handler
# streams that variant, encoding each member as it reads keyset pages, and the JSON variant is what
# gives the document's members their Go types (ADR 0021). The published contract and the SDKs
# keep the single media type.
def streamed: {
  "application/octet-stream": { "schema": { "type": "string", "format": "binary" } }
};

.paths |= with_entries(
  .value |= with_entries(
    if (.value | type) == "object" and (.value.responses["200"].content["application/json"].schema["$ref"]? == "#/components/schemas/ContactExportDocument")
    then .value.responses["200"].content |= (streamed + .)
    else . end))
