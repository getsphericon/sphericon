# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes DateTrigger, EventTrigger, SegmentTrigger
      class AutomationTrigger
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type DateTrigger
        def date_trigger
          @backing_store.get("DateTrigger")
        end

        def date_trigger=(value)
          @backing_store.set("DateTrigger", value)
        end

        # Composed type representation for type EventTrigger
        def event_trigger
          @backing_store.get("EventTrigger")
        end

        def event_trigger=(value)
          @backing_store.set("EventTrigger", value)
        end

        # Composed type representation for type SegmentTrigger
        def segment_trigger
          @backing_store.get("SegmentTrigger")
        end

        def segment_trigger=(value)
          @backing_store.set("SegmentTrigger", value)
        end

        # Instantiates a new AutomationTrigger and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a automation_trigger
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = AutomationTrigger.new
          mapping_value = parse_node.get_child_node("kind")&.get_string_value
          if mapping_value&.downcase == "date".downcase
            result.date_trigger = Sphericon::Generated::Models::DateTrigger.new
          elsif mapping_value&.downcase == "event".downcase
            result.event_trigger = Sphericon::Generated::Models::EventTrigger.new
          elsif mapping_value&.downcase == "segment".downcase
            result.segment_trigger = Sphericon::Generated::Models::SegmentTrigger.new
          else
            result.date_trigger = Sphericon::Generated::Models::DateTrigger.new
            result.event_trigger = Sphericon::Generated::Models::EventTrigger.new
            result.segment_trigger = Sphericon::Generated::Models::SegmentTrigger.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("DateTrigger"), @backing_store.get("EventTrigger"), @backing_store.get("SegmentTrigger")) if @backing_store.get("DateTrigger") || @backing_store.get("EventTrigger") || @backing_store.get("SegmentTrigger")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("DateTrigger"), @backing_store.get("EventTrigger"), @backing_store.get("SegmentTrigger")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
