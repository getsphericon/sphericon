# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # One Action of a Rule, run in order when the Rule fires. A flat shape: tag actions carry the tag name, http actions the call.
      class RuleAction
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
        def additional_data
          @backing_store.get("AdditionalData")
        end

        def additional_data=(value)
          @backing_store.set("AdditionalData", value)
        end

        # Automation to enroll the Contact in, once ever (enroll_automation)
        def automation_id
          @backing_store.get("automationId")
        end

        def automation_id=(value)
          @backing_store.set("automationId", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Liquid JSON request body (http actions): Contact bindings plus `event.action` and `event.properties`, strings JSON-escaped, up to 64 KiB, must render to valid JSON
        def body
          @backing_store.get("body")
        end

        def body=(value)
          @backing_store.set("body", value)
        end

        # Remove the signing secret on save (http actions)
        def clear_secret
          @backing_store.get("clearSecret")
        end

        def clear_secret=(value)
          @backing_store.set("clearSecret", value)
        end

        # Whether a signing secret is stored (http actions, read only)
        def has_secret
          @backing_store.get("hasSecret")
        end

        def has_secret=(value)
          @backing_store.set("hasSecret", value)
        end

        # Up to 5 request headers (http actions). On read, only the names are returned.
        def headers
          @backing_store.get("headers")
        end

        def headers=(value)
          @backing_store.set("headers", value)
        end

        # Action id (http actions). Assigned on save; send it back on edit so the action keeps its secrets.
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # Signing secret (http actions): when set, the request is signed with Standard Webhooks. Never returned. Omit it when editing to keep the stored secret.
        def secret
          @backing_store.get("secret")
        end

        def secret=(value)
          @backing_store.set("secret", value)
        end

        # Tag name to apply to or remove from the Contact (apply_tag and remove_tag)
        def tag
          @backing_store.get("tag")
        end

        def tag=(value)
          @backing_store.set("tag", value)
        end

        # Action kind
        def type
          @backing_store.get("type")
        end

        def type=(value)
          @backing_store.set("type", value)
        end

        # URL to POST to (http actions). A secret: never returned. Omit it when editing to keep the stored URL. Up to 2 KiB, http or https.
        def url
          @backing_store.get("url")
        end

        def url=(value)
          @backing_store.set("url", value)
        end

        # Instantiates a new RuleAction and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a rule_action
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          RuleAction.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "automationId" => ->(n) { @backing_store.set("automationId", n.get_string_value) },
            "body" => ->(n) { @backing_store.set("body", n.get_string_value) },
            "clearSecret" => ->(n) { @backing_store.set("clearSecret", n.get_boolean_value) },
            "hasSecret" => ->(n) { @backing_store.set("hasSecret", n.get_boolean_value) },
            "headers" => ->(n) { @backing_store.set("headers", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::AutomationHttpHeader.create_from_discriminator_value(pn) })) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "secret" => ->(n) { @backing_store.set("secret", n.get_string_value) },
            "tag" => ->(n) { @backing_store.set("tag", n.get_string_value) },
            "type" => ->(n) { @backing_store.set("type", n.get_enum_value(Sphericon::Generated::Models::RuleActionType)) },
            "url" => ->(n) { @backing_store.set("url", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("automationId", @backing_store.get("automationId"))
          writer.write_string_value("body", @backing_store.get("body"))
          writer.write_boolean_value("clearSecret", @backing_store.get("clearSecret"))
          writer.write_boolean_value("hasSecret", @backing_store.get("hasSecret"))
          writer.write_collection_of_object_values("headers", @backing_store.get("headers"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_string_value("secret", @backing_store.get("secret"))
          writer.write_string_value("tag", @backing_store.get("tag"))
          writer.write_enum_value("type", @backing_store.get("type"))
          writer.write_string_value("url", @backing_store.get("url"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
