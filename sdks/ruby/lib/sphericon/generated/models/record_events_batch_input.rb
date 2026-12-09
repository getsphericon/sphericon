# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Request body for recording events one by one with per-item results
      class RecordEventsBatchInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Load history: the events are only recorded, so segments see them but no Automationenrolls on them and no webhook endpoint receives them. Use it to bring the events ofan earlier system into a new setup. Defaults to false.
        def backfill
          @backing_store.get("backfill")
        end

        def backfill=(value)
          @backing_store.set("backfill", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Events to record, at most 1000
        def events
          @backing_store.get("events")
        end

        def events=(value)
          @backing_store.set("events", value)
        end

        # Instantiates a new RecordEventsBatchInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a record_events_batch_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          RecordEventsBatchInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "backfill" => ->(n) { @backing_store.set("backfill", n.get_boolean_value) },
            "events" => ->(n) { @backing_store.set("events", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::EventInput.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_boolean_value("backfill", @backing_store.get("backfill"))
          writer.write_collection_of_object_values("events", @backing_store.get("events"))
        end
      end
    end
  end
end
