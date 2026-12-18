# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes BooleanPropertyTest, ListTest, NumberTest, PresenceTest, TextTest
      class EventPropertyTest
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type BooleanPropertyTest
        def boolean_property_test
          @backing_store.get("BooleanPropertyTest")
        end

        def boolean_property_test=(value)
          @backing_store.set("BooleanPropertyTest", value)
        end

        # Composed type representation for type ListTest
        def list_test
          @backing_store.get("ListTest")
        end

        def list_test=(value)
          @backing_store.set("ListTest", value)
        end

        # Composed type representation for type NumberTest
        def number_test
          @backing_store.get("NumberTest")
        end

        def number_test=(value)
          @backing_store.set("NumberTest", value)
        end

        # Composed type representation for type PresenceTest
        def presence_test
          @backing_store.get("PresenceTest")
        end

        def presence_test=(value)
          @backing_store.set("PresenceTest", value)
        end

        # Composed type representation for type TextTest
        def text_test
          @backing_store.get("TextTest")
        end

        def text_test=(value)
          @backing_store.set("TextTest", value)
        end

        # Instantiates a new EventPropertyTest and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a event_property_test
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = EventPropertyTest.new
          mapping_value = parse_node.get_child_node("kind")&.get_string_value
          if mapping_value&.downcase == "boolean".downcase
            result.boolean_property_test = Sphericon::Generated::Models::BooleanPropertyTest.new
          elsif mapping_value&.downcase == "list".downcase
            result.list_test = Sphericon::Generated::Models::ListTest.new
          elsif mapping_value&.downcase == "number".downcase
            result.number_test = Sphericon::Generated::Models::NumberTest.new
          elsif mapping_value&.downcase == "presence".downcase
            result.presence_test = Sphericon::Generated::Models::PresenceTest.new
          elsif mapping_value&.downcase == "text".downcase
            result.text_test = Sphericon::Generated::Models::TextTest.new
          else
            result.boolean_property_test = Sphericon::Generated::Models::BooleanPropertyTest.new
            result.list_test = Sphericon::Generated::Models::ListTest.new
            result.number_test = Sphericon::Generated::Models::NumberTest.new
            result.presence_test = Sphericon::Generated::Models::PresenceTest.new
            result.text_test = Sphericon::Generated::Models::TextTest.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("BooleanPropertyTest"), @backing_store.get("ListTest"), @backing_store.get("NumberTest"), @backing_store.get("PresenceTest"), @backing_store.get("TextTest")) if @backing_store.get("BooleanPropertyTest") || @backing_store.get("ListTest") || @backing_store.get("NumberTest") || @backing_store.get("PresenceTest") || @backing_store.get("TextTest")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("BooleanPropertyTest"), @backing_store.get("ListTest"), @backing_store.get("NumberTest"), @backing_store.get("PresenceTest"), @backing_store.get("TextTest")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
