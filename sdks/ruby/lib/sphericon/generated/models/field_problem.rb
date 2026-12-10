# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # One field of the request a problem is about (ADR 0222)
      class FieldProblem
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

        # Why the field is refused: one value of the error catalog
        def code
          @backing_store.get("code")
        end

        def code=(value)
          @backing_store.set("code", value)
        end

        # A human-readable explanation of this field's refusal
        def detail
          @backing_store.get("detail")
        end

        def detail=(value)
          @backing_store.set("detail", value)
        end

        # A JSON Pointer (RFC 6901) to the field in the request body: `/name`, `/content/subject`, `/entries/1/name`;an empty string is the body itself
        def pointer
          @backing_store.get("pointer")
        end

        def pointer=(value)
          @backing_store.set("pointer", value)
        end

        # Instantiates a new FieldProblem and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a field_problem
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          FieldProblem.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "code" => ->(n) { @backing_store.set("code", n.get_enum_value(Sphericon::Generated::Models::ProblemCode)) },
            "detail" => ->(n) { @backing_store.set("detail", n.get_string_value) },
            "pointer" => ->(n) { @backing_store.set("pointer", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("code", @backing_store.get("code"))
          writer.write_string_value("detail", @backing_store.get("detail"))
          writer.write_string_value("pointer", @backing_store.get("pointer"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
