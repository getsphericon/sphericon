# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Request body for scheduling a broadcast
      class ScheduleBroadcastInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The broadcast's `revision` the schedule was made on (ADR 0119): the one of what the person scheduling was shown, so a broadcast changed since is a 409 revision_changed and is not scheduled
        def revision
          @backing_store.get("revision")
        end

        def revision=(value)
          @backing_store.set("revision", value)
        end

        # When the broadcast should be sent
        def scheduled_at
          @backing_store.get("scheduledAt")
        end

        def scheduled_at=(value)
          @backing_store.set("scheduledAt", value)
        end

        # Instantiates a new ScheduleBroadcastInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a schedule_broadcast_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ScheduleBroadcastInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "revision" => ->(n) { @backing_store.set("revision", n.get_number_value) },
            "scheduledAt" => ->(n) { @backing_store.set("scheduledAt", n.get_date_time_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_number_value("revision", @backing_store.get("revision"))
          writer.write_date_time_value("scheduledAt", @backing_store.get("scheduledAt"))
        end
      end
    end
  end
end
