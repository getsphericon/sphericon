# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The local-time form of a request's schedule (ADR 0157): a date and a time of day reached in each Recipient's time zone. A time that has already come in UTC+14 is a 409 `local_time_passed` naming the earliest date the time of day can still take
      class LocalTimeScheduleInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The date the local time is on
        def date
          @backing_store.get("date")
        end

        def date=(value)
          @backing_store.set("date", value)
        end

        # The kind property
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # The local time of day, in whole minutes
        def time
          @backing_store.get("time")
        end

        def time=(value)
          @backing_store.set("time", value)
        end

        # Instantiates a new LocalTimeScheduleInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a local_time_schedule_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          LocalTimeScheduleInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "date" => ->(n) { @backing_store.set("date", n.get_date_value) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::LocalTimeScheduleInputKind)) },
            "time" => ->(n) { @backing_store.set("time", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_date_value("date", @backing_store.get("date"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_string_value("time", @backing_store.get("time"))
        end
      end
    end
  end
end
