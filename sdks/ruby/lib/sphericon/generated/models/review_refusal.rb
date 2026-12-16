# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # One reason Schedule and Send would refuse a broadcast now (ADR 0272): the code, the message and the field at fault they refuse with
      class ReviewRefusal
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

        # The code Schedule refuses with
        def code
          @backing_store.get("code")
        end

        def code=(value)
          @backing_store.set("code", value)
        end

        # A JSON Pointer (RFC 6901) to the field of the broadcast's body at fault; absent when the refusal is about no one field
        def field
          @backing_store.get("field")
        end

        def field=(value)
          @backing_store.set("field", value)
        end

        # What is wrong, as Schedule words it
        def message
          @backing_store.get("message")
        end

        def message=(value)
          @backing_store.set("message", value)
        end

        # Instantiates a new ReviewRefusal and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a review_refusal
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ReviewRefusal.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "code" => ->(n) { @backing_store.set("code", n.get_enum_value(Sphericon::Generated::Models::ProblemCode)) },
            "field" => ->(n) { @backing_store.set("field", n.get_string_value) },
            "message" => ->(n) { @backing_store.set("message", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("code", @backing_store.get("code"))
          writer.write_string_value("field", @backing_store.get("field"))
          writer.write_string_value("message", @backing_store.get("message"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
