# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes CountCustomerEventSelectionInput, CountSystemEventSelectionInput, InstanceActivityEventSelectionInput
      class EventCountSelectionInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type CountCustomerEventSelectionInput
        def count_customer_event_selection_input
          @backing_store.get("CountCustomerEventSelectionInput")
        end

        def count_customer_event_selection_input=(value)
          @backing_store.set("CountCustomerEventSelectionInput", value)
        end

        # Composed type representation for type CountSystemEventSelectionInput
        def count_system_event_selection_input
          @backing_store.get("CountSystemEventSelectionInput")
        end

        def count_system_event_selection_input=(value)
          @backing_store.set("CountSystemEventSelectionInput", value)
        end

        # Composed type representation for type InstanceActivityEventSelectionInput
        def instance_activity_event_selection_input
          @backing_store.get("InstanceActivityEventSelectionInput")
        end

        def instance_activity_event_selection_input=(value)
          @backing_store.set("InstanceActivityEventSelectionInput", value)
        end

        # Instantiates a new EventCountSelectionInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a event_count_selection_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = EventCountSelectionInput.new
          mapping_value = parse_node.get_child_node("kind")&.get_string_value
          if mapping_value&.downcase == "customer".downcase
            result.count_customer_event_selection_input = Sphericon::Generated::Models::CountCustomerEventSelectionInput.new
          elsif mapping_value&.downcase == "system".downcase
            result.count_system_event_selection_input = Sphericon::Generated::Models::CountSystemEventSelectionInput.new
          elsif mapping_value&.downcase == "instanceActivity".downcase
            result.instance_activity_event_selection_input = Sphericon::Generated::Models::InstanceActivityEventSelectionInput.new
          else
            result.count_customer_event_selection_input = Sphericon::Generated::Models::CountCustomerEventSelectionInput.new
            result.count_system_event_selection_input = Sphericon::Generated::Models::CountSystemEventSelectionInput.new
            result.instance_activity_event_selection_input = Sphericon::Generated::Models::InstanceActivityEventSelectionInput.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("CountCustomerEventSelectionInput"), @backing_store.get("CountSystemEventSelectionInput"), @backing_store.get("InstanceActivityEventSelectionInput")) if @backing_store.get("CountCustomerEventSelectionInput") || @backing_store.get("CountSystemEventSelectionInput") || @backing_store.get("InstanceActivityEventSelectionInput")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("CountCustomerEventSelectionInput"), @backing_store.get("CountSystemEventSelectionInput"), @backing_store.get("InstanceActivityEventSelectionInput")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
