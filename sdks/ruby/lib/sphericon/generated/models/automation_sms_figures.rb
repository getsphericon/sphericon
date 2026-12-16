# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # SMS delivery and engagement for this Automation.
      class AutomationSmsFigures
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

        # The channel property
        def channel
          @backing_store.get("channel")
        end

        def channel=(value)
          @backing_store.set("channel", value)
        end

        # Human click Events on this Channel, including repeated clicks.
        def clicks
          @backing_store.get("clicks")
        end

        def clicks=(value)
          @backing_store.set("clicks", value)
        end

        # Outbound messages with a provider delivery stamp.
        def delivered
          @backing_store.get("delivered")
        end

        def delivered=(value)
          @backing_store.set("delivered", value)
        end

        # Outbound messages with an undelivered stamp.
        def undelivered
          @backing_store.get("undelivered")
        end

        def undelivered=(value)
          @backing_store.set("undelivered", value)
        end

        # Outbound messages answered by an opt-out. The count survives a Contact's Erasure.
        def unsubscribed
          @backing_store.get("unsubscribed")
        end

        def unsubscribed=(value)
          @backing_store.set("unsubscribed", value)
        end

        # Instantiates a new AutomationSmsFigures and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a automation_sms_figures
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AutomationSmsFigures.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "channel" => ->(n) { @backing_store.set("channel", n.get_enum_value(Sphericon::Generated::Models::AutomationSmsFiguresChannel)) },
            "clicks" => ->(n) { @backing_store.set("clicks", n.get_number_value) },
            "delivered" => ->(n) { @backing_store.set("delivered", n.get_number_value) },
            "undelivered" => ->(n) { @backing_store.set("undelivered", n.get_number_value) },
            "unsubscribed" => ->(n) { @backing_store.set("unsubscribed", n.get_number_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("channel", @backing_store.get("channel"))
          writer.write_number_value("clicks", @backing_store.get("clicks"))
          writer.write_number_value("delivered", @backing_store.get("delivered"))
          writer.write_number_value("undelivered", @backing_store.get("undelivered"))
          writer.write_number_value("unsubscribed", @backing_store.get("unsubscribed"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
