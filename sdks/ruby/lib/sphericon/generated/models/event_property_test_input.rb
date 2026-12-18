# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes BooleanPropertyTestInput, ListTestInput, NumberTestInput, PresenceTestInput, TextTestInput
      class EventPropertyTestInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type BooleanPropertyTestInput
        def boolean_property_test_input
          @backing_store.get("BooleanPropertyTestInput")
        end

        def boolean_property_test_input=(value)
          @backing_store.set("BooleanPropertyTestInput", value)
        end

        # Composed type representation for type ListTestInput
        def list_test_input
          @backing_store.get("ListTestInput")
        end

        def list_test_input=(value)
          @backing_store.set("ListTestInput", value)
        end

        # Composed type representation for type NumberTestInput
        def number_test_input
          @backing_store.get("NumberTestInput")
        end

        def number_test_input=(value)
          @backing_store.set("NumberTestInput", value)
        end

        # Composed type representation for type PresenceTestInput
        def presence_test_input
          @backing_store.get("PresenceTestInput")
        end

        def presence_test_input=(value)
          @backing_store.set("PresenceTestInput", value)
        end

        # Composed type representation for type TextTestInput
        def text_test_input
          @backing_store.get("TextTestInput")
        end

        def text_test_input=(value)
          @backing_store.set("TextTestInput", value)
        end

        # Instantiates a new EventPropertyTestInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a event_property_test_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = EventPropertyTestInput.new
          mapping_value = parse_node.get_child_node("kind")&.get_string_value
          if mapping_value&.downcase == "boolean".downcase
            result.boolean_property_test_input = Sphericon::Generated::Models::BooleanPropertyTestInput.new
          elsif mapping_value&.downcase == "list".downcase
            result.list_test_input = Sphericon::Generated::Models::ListTestInput.new
          elsif mapping_value&.downcase == "number".downcase
            result.number_test_input = Sphericon::Generated::Models::NumberTestInput.new
          elsif mapping_value&.downcase == "presence".downcase
            result.presence_test_input = Sphericon::Generated::Models::PresenceTestInput.new
          elsif mapping_value&.downcase == "text".downcase
            result.text_test_input = Sphericon::Generated::Models::TextTestInput.new
          else
            result.boolean_property_test_input = Sphericon::Generated::Models::BooleanPropertyTestInput.new
            result.list_test_input = Sphericon::Generated::Models::ListTestInput.new
            result.number_test_input = Sphericon::Generated::Models::NumberTestInput.new
            result.presence_test_input = Sphericon::Generated::Models::PresenceTestInput.new
            result.text_test_input = Sphericon::Generated::Models::TextTestInput.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("BooleanPropertyTestInput"), @backing_store.get("ListTestInput"), @backing_store.get("NumberTestInput"), @backing_store.get("PresenceTestInput"), @backing_store.get("TextTestInput")) if @backing_store.get("BooleanPropertyTestInput") || @backing_store.get("ListTestInput") || @backing_store.get("NumberTestInput") || @backing_store.get("PresenceTestInput") || @backing_store.get("TextTestInput")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("BooleanPropertyTestInput"), @backing_store.get("ListTestInput"), @backing_store.get("NumberTestInput"), @backing_store.get("PresenceTestInput"), @backing_store.get("TextTestInput")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
