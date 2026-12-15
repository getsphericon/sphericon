# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # SES's SNS form as saved
      class SesSnsFormResource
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

        # The form property
        def form
          @backing_store.get("form")
        end

        def form=(value)
          @backing_store.set("form", value)
        end

        # The topic the notifications are read from
        def topic
          @backing_store.get("topic")
        end

        def topic=(value)
          @backing_store.set("topic", value)
        end

        # Instantiates a new SesSnsFormResource and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a ses_sns_form_resource
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          SesSnsFormResource.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "form" => ->(n) { @backing_store.set("form", n.get_enum_value(Sphericon::Generated::Models::SesSnsFormResourceForm)) },
            "topic" => ->(n) { @backing_store.set("topic", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("form", @backing_store.get("form"))
          writer.write_string_value("topic", @backing_store.get("topic"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
