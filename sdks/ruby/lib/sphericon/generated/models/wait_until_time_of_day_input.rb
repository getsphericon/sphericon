# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Wait until the next moment a local time comes, as a request writes it
      class WaitUntilTimeOfDayInput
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

        # The local time of day
        def local_time
          @backing_store.get("localTime")
        end

        def local_time=(value)
          @backing_store.set("localTime", value)
        end

        # The weekdays the local time counts on, each at most once; omitted or empty is every day
        def weekdays
          @backing_store.get("weekdays")
        end

        def weekdays=(value)
          @backing_store.set("weekdays", value)
        end

        # Instantiates a new WaitUntilTimeOfDayInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a wait_until_time_of_day_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          WaitUntilTimeOfDayInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "form" => ->(n) { @backing_store.set("form", n.get_enum_value(Sphericon::Generated::Models::WaitUntilTimeOfDayInputForm)) },
            "localTime" => ->(n) { @backing_store.set("localTime", n.get_string_value) },
            "weekdays" => ->(n) { @backing_store.set("weekdays", n.get_collection_of_enum_values(Sphericon::Generated::Models::Weekday)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("form", @backing_store.get("form"))
          writer.write_string_value("localTime", @backing_store.get("localTime"))
          writer.write_collection_of_enum_values("weekdays", @backing_store.get("weekdays"))
        end
      end
    end
  end
end
