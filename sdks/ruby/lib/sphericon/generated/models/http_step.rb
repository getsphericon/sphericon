# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A Step that POSTs a JSON body to a hook URL (ADR 0039). Its URL, header values and signing secret are secrets: never read back, they read blank, and a blank one written keeps the stored one.
      class HttpStep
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

        # The Liquid JSON request body, bound as an email Step's body is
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

        # The request headers, each with its value blank
        def headers
          @backing_store.get("headers")
        end

        def headers=(value)
          @backing_store.set("headers", value)
        end

        # The Step's id: send it back on edit so the Step keeps its secrets
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # The Step's name, fixed when it is created: later Steps read the response it kept as`http.<name>` (ADR 0161)
        def name
          @backing_store.get("name")
        end

        def name=(value)
          @backing_store.set("name", value)
        end

        # Signing secret: a secret, blank on a read
        def secret
          @backing_store.get("secret")
        end

        def secret=(value)
          @backing_store.set("secret", value)
        end

        # The type property
        def type
          @backing_store.get("type")
        end

        def type=(value)
          @backing_store.set("type", value)
        end

        # Hook URL to POST to: a secret, blank on a read
        def url
          @backing_store.get("url")
        end

        def url=(value)
          @backing_store.set("url", value)
        end

        # Instantiates a new HttpStep and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a http_step
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          HttpStep.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "body" => ->(n) { @backing_store.set("body", n.get_string_value) },
            "hasSecret" => ->(n) { @backing_store.set("hasSecret", n.get_boolean_value) },
            "headers" => ->(n) { @backing_store.set("headers", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::AutomationHttpHeader.create_from_discriminator_value(pn) })) },
            "id" => ->(n) { @backing_store.set("id", n.get_guid_value) },
            "name" => ->(n) { @backing_store.set("name", n.get_string_value) },
            "secret" => ->(n) { @backing_store.set("secret", n.get_string_value) },
            "type" => ->(n) { @backing_store.set("type", n.get_enum_value(Sphericon::Generated::Models::HttpStepType)) },
            "url" => ->(n) { @backing_store.set("url", n.get_string_value) }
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
          writer.write_guid_value("id", @backing_store.get("id"))
          writer.write_string_value("name", @backing_store.get("name"))
          writer.write_string_value("secret", @backing_store.get("secret"))
          writer.write_enum_value("type", @backing_store.get("type"))
          writer.write_string_value("url", @backing_store.get("url"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
