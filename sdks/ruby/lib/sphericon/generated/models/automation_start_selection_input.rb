# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes AutomationStartSystemSelectionInput, CustomerEventSelectionInput, InstanceActivityEventSelectionInput
      class AutomationStartSelectionInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Composed type representation for type AutomationStartSystemSelectionInput
        def automation_start_system_selection_input
          @backing_store.get("AutomationStartSystemSelectionInput")
        end

        def automation_start_system_selection_input=(value)
          @backing_store.set("AutomationStartSystemSelectionInput", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type CustomerEventSelectionInput
        def customer_event_selection_input
          @backing_store.get("CustomerEventSelectionInput")
        end

        def customer_event_selection_input=(value)
          @backing_store.set("CustomerEventSelectionInput", value)
        end

        # Composed type representation for type InstanceActivityEventSelectionInput
        def instance_activity_event_selection_input
          @backing_store.get("InstanceActivityEventSelectionInput")
        end

        def instance_activity_event_selection_input=(value)
          @backing_store.set("InstanceActivityEventSelectionInput", value)
        end

        # Instantiates a new AutomationStartSelectionInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a automation_start_selection_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = AutomationStartSelectionInput.new
          mapping_value = parse_node.get_child_node("kind")&.get_string_value
          if mapping_value&.downcase == "system".downcase
            result.automation_start_system_selection_input = Sphericon::Generated::Models::AutomationStartSystemSelectionInput.new
          elsif mapping_value&.downcase == "customer".downcase
            result.customer_event_selection_input = Sphericon::Generated::Models::CustomerEventSelectionInput.new
          elsif mapping_value&.downcase == "instanceActivity".downcase
            result.instance_activity_event_selection_input = Sphericon::Generated::Models::InstanceActivityEventSelectionInput.new
          else
            result.automation_start_system_selection_input = Sphericon::Generated::Models::AutomationStartSystemSelectionInput.new
            result.customer_event_selection_input = Sphericon::Generated::Models::CustomerEventSelectionInput.new
            result.instance_activity_event_selection_input = Sphericon::Generated::Models::InstanceActivityEventSelectionInput.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("AutomationStartSystemSelectionInput"), @backing_store.get("CustomerEventSelectionInput"), @backing_store.get("InstanceActivityEventSelectionInput")) if @backing_store.get("AutomationStartSystemSelectionInput") || @backing_store.get("CustomerEventSelectionInput") || @backing_store.get("InstanceActivityEventSelectionInput")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("AutomationStartSystemSelectionInput"), @backing_store.get("CustomerEventSelectionInput"), @backing_store.get("InstanceActivityEventSelectionInput")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
