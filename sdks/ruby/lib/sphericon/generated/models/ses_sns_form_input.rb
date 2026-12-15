# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # SES's SNS form (`sns`): signed notifications of the one topic your SES events are published to. A signed notification from any other topic is refused
      class SesSnsFormInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The form property
        def form
          @backing_store.get("form")
        end

        def form=(value)
          @backing_store.set("form", value)
        end

        # The SNS topic your SES events are published to
        def topic
          @backing_store.get("topic")
        end

        def topic=(value)
          @backing_store.set("topic", value)
        end

        # Instantiates a new SesSnsFormInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a ses_sns_form_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          SesSnsFormInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "form" => ->(n) { @backing_store.set("form", n.get_enum_value(Sphericon::Generated::Models::SesSnsFormInputForm)) },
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
        end
      end
    end
  end
end
