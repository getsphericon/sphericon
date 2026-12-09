# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The hours a Sending window is open on one day of the week, in the recipient's local time
      class SendingWindowHours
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

        # The day, in the recipient's local time
        def day
          @backing_store.get("day")
        end

        def day=(value)
          @backing_store.set("day", value)
        end

        # The minute of the day it closes, after it opens
        def end_minute
          @backing_store.get("endMinute")
        end

        def end_minute=(value)
          @backing_store.set("endMinute", value)
        end

        # The minute of the day it opens
        def start_minute
          @backing_store.get("startMinute")
        end

        def start_minute=(value)
          @backing_store.set("startMinute", value)
        end

        # Instantiates a new SendingWindowHours and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a sending_window_hours
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          SendingWindowHours.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "day" => ->(n) { @backing_store.set("day", n.get_enum_value(Sphericon::Generated::Models::Weekday)) },
            "endMinute" => ->(n) { @backing_store.set("endMinute", n.get_number_value) },
            "startMinute" => ->(n) { @backing_store.set("startMinute", n.get_number_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("day", @backing_store.get("day"))
          writer.write_number_value("endMinute", @backing_store.get("endMinute"))
          writer.write_number_value("startMinute", @backing_store.get("startMinute"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
