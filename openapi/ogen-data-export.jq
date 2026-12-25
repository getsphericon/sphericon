# A Data export as ogen builds its server from. The contract answers it with one media type,
# `application/json`, a `ContactExportDocument`; ogen can only stream an `io.Reader` for a binary
# body, and it names the media type of such a body itself unless the contract gives a range. So the
# server's 200 is a binary body of `application/*`: the handler streams it, encoding each member as
# it reads keyset pages, and names the media type it sends, the contract's `application/json`. ogen
# drops a range listed beside a type it covers, so the document moves to a 206 no handler answers,
# which gives its members their Go types and MCP its schema (ADR 0021). The published contract and
# the SDKs keep the single 200.
def streamed: { "application/*": { "schema": { "type": "string", "format": "binary" } } };

.paths |= with_entries(
  .value |= with_entries(
    if (.value | type) == "object" and (.value.responses["200"].content["application/json"].schema["$ref"]? == "#/components/schemas/ContactExportDocument")
    then .value.responses |= (
      .["206"] = { "description": "The Go types of the document", "content": .["200"].content }
      | .["200"].content = streamed)
    else . end))
