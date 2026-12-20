# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A warning about one setting: a code from a closed set and the property of the Provider's schema it concerns.
      class SenderWarning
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

        # What a check or a sender's setting found wrong, from a closed set the console words itself from the code and the title of the property.
        def code
          @backing_store.get("code")
        end

        def code=(value)
          @backing_store.set("code", value)
        end

        # The property of the Provider's use schema (or account schema) the warning concerns.
        def property
          @backing_store.get("property")
        end

        def property=(value)
          @backing_store.set("property", value)
        end

        # Instantiates a new SenderWarning and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a sender_warning
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          SenderWarning.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "code" => ->(n) { @backing_store.set("code", n.get_enum_value(Sphericon::Generated::Models::SenderWarningCode)) },
            "property" => ->(n) { @backing_store.set("property", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("code", @backing_store.get("code"))
          writer.write_string_value("property", @backing_store.get("property"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
