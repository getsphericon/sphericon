# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A Wait for event waits for an Event one of its Event matchers matches, as a request writes it
      class AwaitedEventInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The tests the Contact and the Event the Enrollment began with must pass when the Event ishandled, read on the Contact's live data; false and unknown leave the Enrollment waiting.Omitted, every matching Event arrives.
        def condition
          @backing_store.get("condition")
        end

        def condition=(value)
          @backing_store.set("condition", value)
        end

        # The kind property
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # The Event matchers it waits for, at least one, none twice: an Event of a matcher's action whoseproperties pass its filter. A matcher on an action an exit or the goal of the version matcheswith no filter refuses the save, naming the Step: that Event would end the enrollment, nevertake `arrived`.
        def matchers
          @backing_store.get("matchers")
        end

        def matchers=(value)
          @backing_store.set("matchers", value)
        end

        # Instantiates a new AwaitedEventInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a awaited_event_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AwaitedEventInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "condition" => ->(n) { @backing_store.set("condition", n.get_object_value(->(pn) { Sphericon::Generated::Models::WaitForEventConditionInput.create_from_discriminator_value(pn) })) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::AwaitedEventInputKind)) },
            "matchers" => ->(n) { @backing_store.set("matchers", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::WaitEventMatcherInput.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("condition", @backing_store.get("condition"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_collection_of_object_values("matchers", @backing_store.get("matchers"))
        end
      end
    end
  end
end
