# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Safe processing details for a verified Business event delivery.
      class StoreOrderEvent
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # When a Member acknowledged this Conflict; only a conflicting delivery has it.
        def acknowledged_at
          @backing_store.get("acknowledgedAt")
        end

        def acknowledged_at=(value)
          @backing_store.set("acknowledgedAt", value)
        end

        # The User id of the Member who acknowledged this Conflict; absent once that User is erased.
        def acknowledged_by
          @backing_store.get("acknowledgedBy")
        end

        def acknowledged_by=(value)
          @backing_store.set("acknowledgedBy", value)
        end

        # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
        def additional_data
          @backing_store.get("AdditionalData")
        end

        def additional_data=(value)
          @backing_store.set("AdditionalData", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # The kind property
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # The operations property
        def operations
          @backing_store.get("operations")
        end

        def operations=(value)
          @backing_store.set("operations", value)
        end

        # Outcome of one verified store order delivery.
        def outcome
          @backing_store.get("outcome")
        end

        def outcome=(value)
          @backing_store.set("outcome", value)
        end

        # The receivedAt property
        def received_at
          @backing_store.get("receivedAt")
        end

        def received_at=(value)
          @backing_store.set("receivedAt", value)
        end

        # Instantiates a new StoreOrderEvent and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a store_order_event
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          StoreOrderEvent.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "acknowledgedAt" => ->(n) { @backing_store.set("acknowledgedAt", n.get_date_time_value) },
            "acknowledgedBy" => ->(n) { @backing_store.set("acknowledgedBy", n.get_string_value) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_string_value) },
            "operations" => ->(n) { @backing_store.set("operations", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::BusinessOperation.create_from_discriminator_value(pn) })) },
            "outcome" => ->(n) { @backing_store.set("outcome", n.get_enum_value(Sphericon::Generated::Models::StoreOrderEventOutcome)) },
            "receivedAt" => ->(n) { @backing_store.set("receivedAt", n.get_date_time_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_date_time_value("acknowledgedAt", @backing_store.get("acknowledgedAt"))
          writer.write_string_value("acknowledgedBy", @backing_store.get("acknowledgedBy"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_string_value("kind", @backing_store.get("kind"))
          writer.write_collection_of_object_values("operations", @backing_store.get("operations"))
          writer.write_enum_value("outcome", @backing_store.get("outcome"))
          writer.write_date_time_value("receivedAt", @backing_store.get("receivedAt"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
