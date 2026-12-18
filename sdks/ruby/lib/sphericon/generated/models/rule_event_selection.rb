# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes CustomerEventSelection, InstanceActivityEventSelection, RuleSystemEventSelection
      class RuleEventSelection
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type CustomerEventSelection
        def customer_event_selection
          @backing_store.get("CustomerEventSelection")
        end

        def customer_event_selection=(value)
          @backing_store.set("CustomerEventSelection", value)
        end

        # Composed type representation for type InstanceActivityEventSelection
        def instance_activity_event_selection
          @backing_store.get("InstanceActivityEventSelection")
        end

        def instance_activity_event_selection=(value)
          @backing_store.set("InstanceActivityEventSelection", value)
        end

        # Composed type representation for type RuleSystemEventSelection
        def rule_system_event_selection
          @backing_store.get("RuleSystemEventSelection")
        end

        def rule_system_event_selection=(value)
          @backing_store.set("RuleSystemEventSelection", value)
        end

        # Instantiates a new RuleEventSelection and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a rule_event_selection
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = RuleEventSelection.new
          mapping_value = parse_node.get_child_node("kind")&.get_string_value
          if mapping_value&.downcase == "customer".downcase
            result.customer_event_selection = Sphericon::Generated::Models::CustomerEventSelection.new
          elsif mapping_value&.downcase == "instanceActivity".downcase
            result.instance_activity_event_selection = Sphericon::Generated::Models::InstanceActivityEventSelection.new
          elsif mapping_value&.downcase == "system".downcase
            result.rule_system_event_selection = Sphericon::Generated::Models::RuleSystemEventSelection.new
          else
            result.customer_event_selection = Sphericon::Generated::Models::CustomerEventSelection.new
            result.instance_activity_event_selection = Sphericon::Generated::Models::InstanceActivityEventSelection.new
            result.rule_system_event_selection = Sphericon::Generated::Models::RuleSystemEventSelection.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("CustomerEventSelection"), @backing_store.get("InstanceActivityEventSelection"), @backing_store.get("RuleSystemEventSelection")) if @backing_store.get("CustomerEventSelection") || @backing_store.get("InstanceActivityEventSelection") || @backing_store.get("RuleSystemEventSelection")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("CustomerEventSelection"), @backing_store.get("InstanceActivityEventSelection"), @backing_store.get("RuleSystemEventSelection")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
