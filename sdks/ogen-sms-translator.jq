# The translator serves this POST, so the public API publishes its models without adding a path.
# A webhook here makes ogen emit codecs for those models without adding a server operation.
def schema($name): {schema: {"$ref": ("#/components/schemas/" + $name)}};
{
  openapi, info,
  paths: {},
  components: {schemas: .components.schemas},
  webhooks: {
    sendSms: {post: {
      operationId: "sendSms",
      requestBody: {required: true, content: {"application/json": schema("SmsTranslatorRequest")}},
      responses: {"200": {description: "Translator answer", content: {"application/json": schema("SmsTranslatorAnswer")}}}
    }}
  }
}
