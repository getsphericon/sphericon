# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes DateTriggerInput, EventTriggerInput, SegmentTriggerInput
      class AutomationTriggerInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type DateTriggerInput
        def date_trigger_input
          @backing_store.get("DateTriggerInput")
        end

        def date_trigger_input=(value)
          @backing_store.set("DateTriggerInput", value)
        end

        # Composed type representation for type EventTriggerInput
        def event_trigger_input
          @backing_store.get("EventTriggerInput")
        end

        def event_trigger_input=(value)
          @backing_store.set("EventTriggerInput", value)
        end

        # Composed type representation for type SegmentTriggerInput
        def segment_trigger_input
          @backing_store.get("SegmentTriggerInput")
        end

        def segment_trigger_input=(value)
          @backing_store.set("SegmentTriggerInput", value)
        end

        # Instantiates a new AutomationTriggerInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a automation_trigger_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = AutomationTriggerInput.new
          mapping_value = parse_node.get_child_node("kind")&.get_string_value
          if mapping_value&.downcase == "date".downcase
            result.date_trigger_input = Sphericon::Generated::Models::DateTriggerInput.new
          elsif mapping_value&.downcase == "event".downcase
            result.event_trigger_input = Sphericon::Generated::Models::EventTriggerInput.new
          elsif mapping_value&.downcase == "segment".downcase
            result.segment_trigger_input = Sphericon::Generated::Models::SegmentTriggerInput.new
          else
            result.date_trigger_input = Sphericon::Generated::Models::DateTriggerInput.new
            result.event_trigger_input = Sphericon::Generated::Models::EventTriggerInput.new
            result.segment_trigger_input = Sphericon::Generated::Models::SegmentTriggerInput.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("DateTriggerInput"), @backing_store.get("EventTriggerInput"), @backing_store.get("SegmentTriggerInput")) if @backing_store.get("DateTriggerInput") || @backing_store.get("EventTriggerInput") || @backing_store.get("SegmentTriggerInput")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("DateTriggerInput"), @backing_store.get("EventTriggerInput"), @backing_store.get("SegmentTriggerInput")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
