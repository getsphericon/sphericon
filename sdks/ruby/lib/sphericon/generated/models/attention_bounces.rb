# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The hard bounces behind a Broadcast held for them (ADR 0269), as they stand when it is read
      class AttentionBounces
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

        # The Broadcast's messages that bounced hard
        def hard_bounces
          @backing_store.get("hardBounces")
        end

        def hard_bounces=(value)
          @backing_store.set("hardBounces", value)
        end

        # The Recipients not sent to yet
        def left
          @backing_store.get("left")
        end

        def left=(value)
          @backing_store.set("left", value)
        end

        # The messages the Broadcast has sent
        def sent
          @backing_store.get("sent")
        end

        def sent=(value)
          @backing_store.set("sent", value)
        end

        # Instantiates a new AttentionBounces and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a attention_bounces
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AttentionBounces.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "hardBounces" => ->(n) { @backing_store.set("hardBounces", n.get_number_value) },
            "left" => ->(n) { @backing_store.set("left", n.get_number_value) },
            "sent" => ->(n) { @backing_store.set("sent", n.get_number_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_number_value("hardBounces", @backing_store.get("hardBounces"))
          writer.write_number_value("left", @backing_store.get("left"))
          writer.write_number_value("sent", @backing_store.get("sent"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
