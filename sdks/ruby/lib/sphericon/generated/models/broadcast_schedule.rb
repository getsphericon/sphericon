# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A Broadcast's schedule, by `kind`: the moment it sends at, or the local time it sends at in each Recipient's time zone (ADR 0157)
      class BroadcastSchedule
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

        # The instant the broadcast sends at
        def at
          @backing_store.get("at")
        end

        def at=(value)
          @backing_store.set("at", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # The date the local time is on
        def date
          @backing_store.get("date")
        end

        def date=(value)
          @backing_store.set("date", value)
        end

        # When the send ends: the moment the time comes in UTC−12, the last time zone to reach it. A send held or paced later ends later
        def ends_at
          @backing_store.get("endsAt")
        end

        def ends_at=(value)
          @backing_store.set("endsAt", value)
        end

        # The kind property
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # When the send starts: the moment the time comes in UTC+14, the first time zone to reach it. The plan runs then
        def starts_at
          @backing_store.get("startsAt")
        end

        def starts_at=(value)
          @backing_store.set("startsAt", value)
        end

        # The local time of day, in whole minutes
        def time
          @backing_store.get("time")
        end

        def time=(value)
          @backing_store.set("time", value)
        end

        # Instantiates a new BroadcastSchedule and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a broadcast_schedule
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          BroadcastSchedule.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "at" => ->(n) { @backing_store.set("at", n.get_date_time_value) },
            "date" => ->(n) { @backing_store.set("date", n.get_date_value) },
            "endsAt" => ->(n) { @backing_store.set("endsAt", n.get_date_time_value) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::BroadcastScheduleKind)) },
            "startsAt" => ->(n) { @backing_store.set("startsAt", n.get_date_time_value) },
            "time" => ->(n) { @backing_store.set("time", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_date_time_value("at", @backing_store.get("at"))
          writer.write_date_value("date", @backing_store.get("date"))
          writer.write_date_time_value("endsAt", @backing_store.get("endsAt"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_date_time_value("startsAt", @backing_store.get("startsAt"))
          writer.write_string_value("time", @backing_store.get("time"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
