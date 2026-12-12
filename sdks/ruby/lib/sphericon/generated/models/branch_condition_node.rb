# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes AttributeLeaf, BirthdayLeaf, BranchCondition, BranchPropertyLeaf, ChannelStateLeaf, CustomFieldLeaf, EngagementTrackingLeaf, EventLeaf, OrderLeaf, StepMessageLeaf, TagLeaf
      class BranchConditionNode
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Composed type representation for type AttributeLeaf
        def attribute_leaf
          @backing_store.get("AttributeLeaf")
        end

        def attribute_leaf=(value)
          @backing_store.set("AttributeLeaf", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type BirthdayLeaf
        def birthday_leaf
          @backing_store.get("BirthdayLeaf")
        end

        def birthday_leaf=(value)
          @backing_store.set("BirthdayLeaf", value)
        end

        # Composed type representation for type BranchCondition
        def branch_condition
          @backing_store.get("BranchCondition")
        end

        def branch_condition=(value)
          @backing_store.set("BranchCondition", value)
        end

        # Composed type representation for type BranchPropertyLeaf
        def branch_property_leaf
          @backing_store.get("BranchPropertyLeaf")
        end

        def branch_property_leaf=(value)
          @backing_store.set("BranchPropertyLeaf", value)
        end

        # Composed type representation for type ChannelStateLeaf
        def channel_state_leaf
          @backing_store.get("ChannelStateLeaf")
        end

        def channel_state_leaf=(value)
          @backing_store.set("ChannelStateLeaf", value)
        end

        # Composed type representation for type CustomFieldLeaf
        def custom_field_leaf
          @backing_store.get("CustomFieldLeaf")
        end

        def custom_field_leaf=(value)
          @backing_store.set("CustomFieldLeaf", value)
        end

        # Composed type representation for type EngagementTrackingLeaf
        def engagement_tracking_leaf
          @backing_store.get("EngagementTrackingLeaf")
        end

        def engagement_tracking_leaf=(value)
          @backing_store.set("EngagementTrackingLeaf", value)
        end

        # Composed type representation for type EventLeaf
        def event_leaf
          @backing_store.get("EventLeaf")
        end

        def event_leaf=(value)
          @backing_store.set("EventLeaf", value)
        end

        # Composed type representation for type OrderLeaf
        def order_leaf
          @backing_store.get("OrderLeaf")
        end

        def order_leaf=(value)
          @backing_store.set("OrderLeaf", value)
        end

        # Composed type representation for type StepMessageLeaf
        def step_message_leaf
          @backing_store.get("StepMessageLeaf")
        end

        def step_message_leaf=(value)
          @backing_store.set("StepMessageLeaf", value)
        end

        # Composed type representation for type TagLeaf
        def tag_leaf
          @backing_store.get("TagLeaf")
        end

        def tag_leaf=(value)
          @backing_store.set("TagLeaf", value)
        end

        # Instantiates a new BranchConditionNode and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a branch_condition_node
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = BranchConditionNode.new
          mapping_value = parse_node.get_child_node("kind")&.get_string_value
          if mapping_value&.downcase == "attribute".downcase
            result.attribute_leaf = Sphericon::Generated::Models::AttributeLeaf.new
          elsif mapping_value&.downcase == "birthday".downcase
            result.birthday_leaf = Sphericon::Generated::Models::BirthdayLeaf.new
          elsif mapping_value&.downcase == "group".downcase
            result.branch_condition = Sphericon::Generated::Models::BranchCondition.new
          elsif mapping_value&.downcase == "property".downcase
            result.branch_property_leaf = Sphericon::Generated::Models::BranchPropertyLeaf.new
          elsif mapping_value&.downcase == "channelState".downcase
            result.channel_state_leaf = Sphericon::Generated::Models::ChannelStateLeaf.new
          elsif mapping_value&.downcase == "customField".downcase
            result.custom_field_leaf = Sphericon::Generated::Models::CustomFieldLeaf.new
          elsif mapping_value&.downcase == "engagementTracking".downcase
            result.engagement_tracking_leaf = Sphericon::Generated::Models::EngagementTrackingLeaf.new
          elsif mapping_value&.downcase == "event".downcase
            result.event_leaf = Sphericon::Generated::Models::EventLeaf.new
          elsif mapping_value&.downcase == "order".downcase
            result.order_leaf = Sphericon::Generated::Models::OrderLeaf.new
          elsif mapping_value&.downcase == "stepMessage".downcase
            result.step_message_leaf = Sphericon::Generated::Models::StepMessageLeaf.new
          elsif mapping_value&.downcase == "tag".downcase
            result.tag_leaf = Sphericon::Generated::Models::TagLeaf.new
          else
            result.attribute_leaf = Sphericon::Generated::Models::AttributeLeaf.new
            result.birthday_leaf = Sphericon::Generated::Models::BirthdayLeaf.new
            result.branch_condition = Sphericon::Generated::Models::BranchCondition.new
            result.branch_property_leaf = Sphericon::Generated::Models::BranchPropertyLeaf.new
            result.channel_state_leaf = Sphericon::Generated::Models::ChannelStateLeaf.new
            result.custom_field_leaf = Sphericon::Generated::Models::CustomFieldLeaf.new
            result.engagement_tracking_leaf = Sphericon::Generated::Models::EngagementTrackingLeaf.new
            result.event_leaf = Sphericon::Generated::Models::EventLeaf.new
            result.order_leaf = Sphericon::Generated::Models::OrderLeaf.new
            result.step_message_leaf = Sphericon::Generated::Models::StepMessageLeaf.new
            result.tag_leaf = Sphericon::Generated::Models::TagLeaf.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("AttributeLeaf"), @backing_store.get("BirthdayLeaf"), @backing_store.get("BranchCondition"), @backing_store.get("BranchPropertyLeaf"), @backing_store.get("ChannelStateLeaf"), @backing_store.get("CustomFieldLeaf"), @backing_store.get("EngagementTrackingLeaf"), @backing_store.get("EventLeaf"), @backing_store.get("OrderLeaf"), @backing_store.get("StepMessageLeaf"), @backing_store.get("TagLeaf")) if @backing_store.get("AttributeLeaf") || @backing_store.get("BirthdayLeaf") || @backing_store.get("BranchCondition") || @backing_store.get("BranchPropertyLeaf") || @backing_store.get("ChannelStateLeaf") || @backing_store.get("CustomFieldLeaf") || @backing_store.get("EngagementTrackingLeaf") || @backing_store.get("EventLeaf") || @backing_store.get("OrderLeaf") || @backing_store.get("StepMessageLeaf") || @backing_store.get("TagLeaf")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("AttributeLeaf"), @backing_store.get("BirthdayLeaf"), @backing_store.get("BranchCondition"), @backing_store.get("BranchPropertyLeaf"), @backing_store.get("ChannelStateLeaf"), @backing_store.get("CustomFieldLeaf"), @backing_store.get("EngagementTrackingLeaf"), @backing_store.get("EventLeaf"), @backing_store.get("OrderLeaf"), @backing_store.get("StepMessageLeaf"), @backing_store.get("TagLeaf")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
