# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes EventFilter, FilterPropertyLeaf, SentByLeaf
      class EventFilterNode
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type EventFilter
        def event_filter
          @backing_store.get("EventFilter")
        end

        def event_filter=(value)
          @backing_store.set("EventFilter", value)
        end

        # Composed type representation for type FilterPropertyLeaf
        def filter_property_leaf
          @backing_store.get("FilterPropertyLeaf")
        end

        def filter_property_leaf=(value)
          @backing_store.set("FilterPropertyLeaf", value)
        end

        # Composed type representation for type SentByLeaf
        def sent_by_leaf
          @backing_store.get("SentByLeaf")
        end

        def sent_by_leaf=(value)
          @backing_store.set("SentByLeaf", value)
        end

        # Instantiates a new EventFilterNode and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a event_filter_node
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = EventFilterNode.new
          mapping_value = parse_node.get_child_node("kind")&.get_string_value
          if mapping_value&.downcase == "group".downcase
            result.event_filter = Sphericon::Generated::Models::EventFilter.new
          elsif mapping_value&.downcase == "property".downcase
            result.filter_property_leaf = Sphericon::Generated::Models::FilterPropertyLeaf.new
          elsif mapping_value&.downcase == "sentBy".downcase
            result.sent_by_leaf = Sphericon::Generated::Models::SentByLeaf.new
          else
            result.event_filter = Sphericon::Generated::Models::EventFilter.new
            result.filter_property_leaf = Sphericon::Generated::Models::FilterPropertyLeaf.new
            result.sent_by_leaf = Sphericon::Generated::Models::SentByLeaf.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("EventFilter"), @backing_store.get("FilterPropertyLeaf"), @backing_store.get("SentByLeaf")) if @backing_store.get("EventFilter") || @backing_store.get("FilterPropertyLeaf") || @backing_store.get("SentByLeaf")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("EventFilter"), @backing_store.get("FilterPropertyLeaf"), @backing_store.get("SentByLeaf")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
