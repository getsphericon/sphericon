# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A Wait for event's Condition (ADR 0124, ADR 0180): the tree of tests the Contact, on its livedata when the awaited Event is handled, and the Event the Enrollment began with match. An Eventits matcher matches arrives only when the Condition holds; false and unknown leave theEnrollment waiting.
      class WaitForEventCondition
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

        # How the entries combine
        def combinator
          @backing_store.get("combinator")
        end

        def combinator=(value)
          @backing_store.set("combinator", value)
        end

        # The group's tests and nested groups
        def entries
          @backing_store.get("entries")
        end

        def entries=(value)
          @backing_store.set("entries", value)
        end

        # The kind property
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # Negate the whole group
        def not_escaped
          @backing_store.get("not")
        end

        def not_escaped=(value)
          @backing_store.set("not", value)
        end

        # Instantiates a new WaitForEventCondition and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a wait_for_event_condition
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          WaitForEventCondition.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "combinator" => ->(n) { @backing_store.set("combinator", n.get_enum_value(Sphericon::Generated::Models::ConditionCombinator)) },
            "entries" => ->(n) { @backing_store.set("entries", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::WaitForEventConditionNode.create_from_discriminator_value(pn) })) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::WaitForEventConditionKind)) },
            "not" => ->(n) { @backing_store.set("not", n.get_boolean_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("combinator", @backing_store.get("combinator"))
          writer.write_collection_of_object_values("entries", @backing_store.get("entries"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_boolean_value("not", @backing_store.get("not"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
