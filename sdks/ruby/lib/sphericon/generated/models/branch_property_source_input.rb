# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes AwaitedSourceInput, HttpSourceInput, TriggerSourceInput
      class BranchPropertySourceInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Composed type representation for type AwaitedSourceInput
        def awaited_source_input
          @backing_store.get("AwaitedSourceInput")
        end

        def awaited_source_input=(value)
          @backing_store.set("AwaitedSourceInput", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type HttpSourceInput
        def http_source_input
          @backing_store.get("HttpSourceInput")
        end

        def http_source_input=(value)
          @backing_store.set("HttpSourceInput", value)
        end

        # Composed type representation for type TriggerSourceInput
        def trigger_source_input
          @backing_store.get("TriggerSourceInput")
        end

        def trigger_source_input=(value)
          @backing_store.set("TriggerSourceInput", value)
        end

        # Instantiates a new BranchPropertySourceInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a branch_property_source_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = BranchPropertySourceInput.new
          mapping_value = parse_node.get_child_node("kind")&.get_string_value
          if mapping_value&.downcase == "awaited".downcase
            result.awaited_source_input = Sphericon::Generated::Models::AwaitedSourceInput.new
          elsif mapping_value&.downcase == "http".downcase
            result.http_source_input = Sphericon::Generated::Models::HttpSourceInput.new
          elsif mapping_value&.downcase == "trigger".downcase
            result.trigger_source_input = Sphericon::Generated::Models::TriggerSourceInput.new
          else
            result.awaited_source_input = Sphericon::Generated::Models::AwaitedSourceInput.new
            result.http_source_input = Sphericon::Generated::Models::HttpSourceInput.new
            result.trigger_source_input = Sphericon::Generated::Models::TriggerSourceInput.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("AwaitedSourceInput"), @backing_store.get("HttpSourceInput"), @backing_store.get("TriggerSourceInput")) if @backing_store.get("AwaitedSourceInput") || @backing_store.get("HttpSourceInput") || @backing_store.get("TriggerSourceInput")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("AwaitedSourceInput"), @backing_store.get("HttpSourceInput"), @backing_store.get("TriggerSourceInput")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
