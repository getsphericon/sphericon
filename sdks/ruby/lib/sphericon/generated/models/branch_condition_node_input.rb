# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes AttributeLeafInput, BirthdayLeafInput, BranchConditionInput, BranchPropertyLeafInput, ChannelStateLeafInput, CustomFieldLeafInput, EngagementTrackingLeafInput, EventLeafInput, OrderLeafInput, StepMessageLeafInput, TagLeafInput
      class BranchConditionNodeInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Composed type representation for type AttributeLeafInput
        def attribute_leaf_input
          @backing_store.get("AttributeLeafInput")
        end

        def attribute_leaf_input=(value)
          @backing_store.set("AttributeLeafInput", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type BirthdayLeafInput
        def birthday_leaf_input
          @backing_store.get("BirthdayLeafInput")
        end

        def birthday_leaf_input=(value)
          @backing_store.set("BirthdayLeafInput", value)
        end

        # Composed type representation for type BranchConditionInput
        def branch_condition_input
          @backing_store.get("BranchConditionInput")
        end

        def branch_condition_input=(value)
          @backing_store.set("BranchConditionInput", value)
        end

        # Composed type representation for type BranchPropertyLeafInput
        def branch_property_leaf_input
          @backing_store.get("BranchPropertyLeafInput")
        end

        def branch_property_leaf_input=(value)
          @backing_store.set("BranchPropertyLeafInput", value)
        end

        # Composed type representation for type ChannelStateLeafInput
        def channel_state_leaf_input
          @backing_store.get("ChannelStateLeafInput")
        end

        def channel_state_leaf_input=(value)
          @backing_store.set("ChannelStateLeafInput", value)
        end

        # Composed type representation for type CustomFieldLeafInput
        def custom_field_leaf_input
          @backing_store.get("CustomFieldLeafInput")
        end

        def custom_field_leaf_input=(value)
          @backing_store.set("CustomFieldLeafInput", value)
        end

        # Composed type representation for type EngagementTrackingLeafInput
        def engagement_tracking_leaf_input
          @backing_store.get("EngagementTrackingLeafInput")
        end

        def engagement_tracking_leaf_input=(value)
          @backing_store.set("EngagementTrackingLeafInput", value)
        end

        # Composed type representation for type EventLeafInput
        def event_leaf_input
          @backing_store.get("EventLeafInput")
        end

        def event_leaf_input=(value)
          @backing_store.set("EventLeafInput", value)
        end

        # Composed type representation for type OrderLeafInput
        def order_leaf_input
          @backing_store.get("OrderLeafInput")
        end

        def order_leaf_input=(value)
          @backing_store.set("OrderLeafInput", value)
        end

        # Composed type representation for type StepMessageLeafInput
        def step_message_leaf_input
          @backing_store.get("StepMessageLeafInput")
        end

        def step_message_leaf_input=(value)
          @backing_store.set("StepMessageLeafInput", value)
        end

        # Composed type representation for type TagLeafInput
        def tag_leaf_input
          @backing_store.get("TagLeafInput")
        end

        def tag_leaf_input=(value)
          @backing_store.set("TagLeafInput", value)
        end

        # Instantiates a new BranchConditionNodeInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a branch_condition_node_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = BranchConditionNodeInput.new
          mapping_value = parse_node.get_child_node("kind")&.get_string_value
          if mapping_value&.downcase == "attribute".downcase
            result.attribute_leaf_input = Sphericon::Generated::Models::AttributeLeafInput.new
          elsif mapping_value&.downcase == "birthday".downcase
            result.birthday_leaf_input = Sphericon::Generated::Models::BirthdayLeafInput.new
          elsif mapping_value&.downcase == "group".downcase
            result.branch_condition_input = Sphericon::Generated::Models::BranchConditionInput.new
          elsif mapping_value&.downcase == "property".downcase
            result.branch_property_leaf_input = Sphericon::Generated::Models::BranchPropertyLeafInput.new
          elsif mapping_value&.downcase == "channelState".downcase
            result.channel_state_leaf_input = Sphericon::Generated::Models::ChannelStateLeafInput.new
          elsif mapping_value&.downcase == "customField".downcase
            result.custom_field_leaf_input = Sphericon::Generated::Models::CustomFieldLeafInput.new
          elsif mapping_value&.downcase == "engagementTracking".downcase
            result.engagement_tracking_leaf_input = Sphericon::Generated::Models::EngagementTrackingLeafInput.new
          elsif mapping_value&.downcase == "event".downcase
            result.event_leaf_input = Sphericon::Generated::Models::EventLeafInput.new
          elsif mapping_value&.downcase == "order".downcase
            result.order_leaf_input = Sphericon::Generated::Models::OrderLeafInput.new
          elsif mapping_value&.downcase == "stepMessage".downcase
            result.step_message_leaf_input = Sphericon::Generated::Models::StepMessageLeafInput.new
          elsif mapping_value&.downcase == "tag".downcase
            result.tag_leaf_input = Sphericon::Generated::Models::TagLeafInput.new
          else
            result.attribute_leaf_input = Sphericon::Generated::Models::AttributeLeafInput.new
            result.birthday_leaf_input = Sphericon::Generated::Models::BirthdayLeafInput.new
            result.branch_condition_input = Sphericon::Generated::Models::BranchConditionInput.new
            result.branch_property_leaf_input = Sphericon::Generated::Models::BranchPropertyLeafInput.new
            result.channel_state_leaf_input = Sphericon::Generated::Models::ChannelStateLeafInput.new
            result.custom_field_leaf_input = Sphericon::Generated::Models::CustomFieldLeafInput.new
            result.engagement_tracking_leaf_input = Sphericon::Generated::Models::EngagementTrackingLeafInput.new
            result.event_leaf_input = Sphericon::Generated::Models::EventLeafInput.new
            result.order_leaf_input = Sphericon::Generated::Models::OrderLeafInput.new
            result.step_message_leaf_input = Sphericon::Generated::Models::StepMessageLeafInput.new
            result.tag_leaf_input = Sphericon::Generated::Models::TagLeafInput.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("AttributeLeafInput"), @backing_store.get("BirthdayLeafInput"), @backing_store.get("BranchConditionInput"), @backing_store.get("BranchPropertyLeafInput"), @backing_store.get("ChannelStateLeafInput"), @backing_store.get("CustomFieldLeafInput"), @backing_store.get("EngagementTrackingLeafInput"), @backing_store.get("EventLeafInput"), @backing_store.get("OrderLeafInput"), @backing_store.get("StepMessageLeafInput"), @backing_store.get("TagLeafInput")) if @backing_store.get("AttributeLeafInput") || @backing_store.get("BirthdayLeafInput") || @backing_store.get("BranchConditionInput") || @backing_store.get("BranchPropertyLeafInput") || @backing_store.get("ChannelStateLeafInput") || @backing_store.get("CustomFieldLeafInput") || @backing_store.get("EngagementTrackingLeafInput") || @backing_store.get("EventLeafInput") || @backing_store.get("OrderLeafInput") || @backing_store.get("StepMessageLeafInput") || @backing_store.get("TagLeafInput")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("AttributeLeafInput"), @backing_store.get("BirthdayLeafInput"), @backing_store.get("BranchConditionInput"), @backing_store.get("BranchPropertyLeafInput"), @backing_store.get("ChannelStateLeafInput"), @backing_store.get("CustomFieldLeafInput"), @backing_store.get("EngagementTrackingLeafInput"), @backing_store.get("EventLeafInput"), @backing_store.get("OrderLeafInput"), @backing_store.get("StepMessageLeafInput"), @backing_store.get("TagLeafInput")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
