# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The message an opt-out answered, by its Broadcast or its Automation
      class OptOutMessage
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

        # The Automation whose message the person answered; null when the message was a Broadcast's
        def automation_id
          @backing_store.get("automationId")
        end

        def automation_id=(value)
          @backing_store.set("automationId", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # The Broadcast whose message the person answered; null when the message was an Automation's
        def broadcast_id
          @backing_store.get("broadcastId")
        end

        def broadcast_id=(value)
          @backing_store.set("broadcastId", value)
        end

        # Instantiates a new OptOutMessage and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a opt_out_message
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          OptOutMessage.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "automationId" => ->(n) { @backing_store.set("automationId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "broadcastId" => ->(n) { @backing_store.set("broadcastId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("automationId", @backing_store.get("automationId"))
          writer.write_object_value("broadcastId", @backing_store.get("broadcastId"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
