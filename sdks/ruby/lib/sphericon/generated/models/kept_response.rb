# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The response an Enrollment keeps of one of its HTTP steps (ADR 0161), which later Steps read as`http.<name>`: its status and, when it was a JSON object it could keep, its body.
      class KeptResponse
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

        # The JSON object the response carried; absent when it was dropped
        def body
          @backing_store.get("body")
        end

        def body=(value)
          @backing_store.set("body", value)
        end

        # Why the body was dropped; absent when it was kept
        def dropped
          @backing_store.get("dropped")
        end

        def dropped=(value)
          @backing_store.set("dropped", value)
        end

        # The name of the HTTP step that received it
        def name
          @backing_store.get("name")
        end

        def name=(value)
          @backing_store.set("name", value)
        end

        # The response's status code, a 2xx
        def status
          @backing_store.get("status")
        end

        def status=(value)
          @backing_store.set("status", value)
        end

        # Instantiates a new KeptResponse and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a kept_response
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          KeptResponse.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "body" => ->(n) { @backing_store.set("body", n.get_object_value(->(pn) { Sphericon::Generated::Models::JsonObject.create_from_discriminator_value(pn) })) },
            "dropped" => ->(n) { @backing_store.set("dropped", n.get_enum_value(Sphericon::Generated::Models::HttpBodyDropped)) },
            "name" => ->(n) { @backing_store.set("name", n.get_string_value) },
            "status" => ->(n) { @backing_store.set("status", n.get_number_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("body", @backing_store.get("body"))
          writer.write_enum_value("dropped", @backing_store.get("dropped"))
          writer.write_string_value("name", @backing_store.get("name"))
          writer.write_number_value("status", @backing_store.get("status"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
