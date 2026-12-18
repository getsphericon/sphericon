# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A count of how many times a Contact performed an Event action, over all time or within thelast `withinDays` days, of the Events that pass its `filter` (ADR 0153). Performed is atLeast 1,not performed is atMost 0; "exactly" is a group of both. Engagement Events made by software(machine opens and clicks) are not counted. All time is every Event the Contact ever recorded(ADR 0215).
      class EventLeaf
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

        # Count only the Events whose properties pass these tests, as an Event matcher's filter does;absent, every Event of the action counts. On a message's sent, delivery and engagement Eventsit may name the Broadcast or Automation that sent the message (`sentBy`). The `tag` ofcontact.tagged and contact.untagged and the `customFieldKey` of contact.field_changed, tested by eq or neq,name a Tag or Custom field, which is then kept from removal while the Condition names it.
        def filter
          @backing_store.get("filter")
        end

        def filter=(value)
          @backing_store.set("filter", value)
        end

        # The kind property
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # How the count is bounded
        def operator
          @backing_store.get("operator")
        end

        def operator=(value)
          @backing_store.set("operator", value)
        end

        # The Event action and applicable Channels counted
        def selection
          @backing_store.get("selection")
        end

        def selection=(value)
          @backing_store.set("selection", value)
        end

        # The bound: atLeast takes 1 or more, atMost 0 or more
        def times
          @backing_store.get("times")
        end

        def times=(value)
          @backing_store.set("times", value)
        end

        # Count only the Events of the last this many days; absent counts all time
        def within_days
          @backing_store.get("withinDays")
        end

        def within_days=(value)
          @backing_store.set("withinDays", value)
        end

        # Instantiates a new EventLeaf and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a event_leaf
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          EventLeaf.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "filter" => ->(n) { @backing_store.set("filter", n.get_object_value(->(pn) { Sphericon::Generated::Models::EventFilter.create_from_discriminator_value(pn) })) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::EventLeafKind)) },
            "operator" => ->(n) { @backing_store.set("operator", n.get_enum_value(Sphericon::Generated::Models::EventCountOperator)) },
            "selection" => ->(n) { @backing_store.set("selection", n.get_object_value(->(pn) { Sphericon::Generated::Models::EventCountSelection.create_from_discriminator_value(pn) })) },
            "times" => ->(n) { @backing_store.set("times", n.get_number_value) },
            "withinDays" => ->(n) { @backing_store.set("withinDays", n.get_number_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("filter", @backing_store.get("filter"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_enum_value("operator", @backing_store.get("operator"))
          writer.write_object_value("selection", @backing_store.get("selection"))
          writer.write_number_value("times", @backing_store.get("times"))
          writer.write_number_value("withinDays", @backing_store.get("withinDays"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
