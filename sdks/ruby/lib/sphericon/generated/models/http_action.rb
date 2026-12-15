# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # An Action that POSTs a JSON body to a URL (ADR 0039). Its URL, header values and signing secretare secrets: never read back.
      class HttpAction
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

        # Stores model information.
        attr_accessor :backing_store

        # Liquid JSON request body: Contact bindings plus `event.action` and `event.properties`, strings JSON-escaped
        def body
          @backing_store.get("body")
        end

        def body=(value)
          @backing_store.set("body", value)
        end

        # Whether a signing secret is stored
        def has_secret
          @backing_store.get("hasSecret")
        end

        def has_secret=(value)
          @backing_store.set("hasSecret", value)
        end

        # The request headers, only the names are returned
        def headers
          @backing_store.get("headers")
        end

        def headers=(value)
          @backing_store.set("headers", value)
        end

        # Action id. Send it back on edit so the Action keeps its secrets.
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # The type property
        def type
          @backing_store.get("type")
        end

        def type=(value)
          @backing_store.set("type", value)
        end

        # Instantiates a new HttpAction and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a http_action
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          HttpAction.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "body" => ->(n) { @backing_store.set("body", n.get_string_value) },
            "hasSecret" => ->(n) { @backing_store.set("hasSecret", n.get_boolean_value) },
            "headers" => ->(n) { @backing_store.set("headers", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::AutomationHttpHeader.create_from_discriminator_value(pn) })) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "type" => ->(n) { @backing_store.set("type", n.get_enum_value(Sphericon::Generated::Models::HttpActionType)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("body", @backing_store.get("body"))
          writer.write_boolean_value("hasSecret", @backing_store.get("hasSecret"))
          writer.write_collection_of_object_values("headers", @backing_store.get("headers"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_enum_value("type", @backing_store.get("type"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
