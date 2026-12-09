# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes AwaitedSource, HttpSource, TriggerSource
      class BranchPropertySource
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Composed type representation for type AwaitedSource
        def awaited_source
          @backing_store.get("AwaitedSource")
        end

        def awaited_source=(value)
          @backing_store.set("AwaitedSource", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type HttpSource
        def http_source
          @backing_store.get("HttpSource")
        end

        def http_source=(value)
          @backing_store.set("HttpSource", value)
        end

        # Composed type representation for type TriggerSource
        def trigger_source
          @backing_store.get("TriggerSource")
        end

        def trigger_source=(value)
          @backing_store.set("TriggerSource", value)
        end

        # Instantiates a new BranchPropertySource and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a branch_property_source
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = BranchPropertySource.new
          mapping_value = parse_node.get_child_node("kind")&.get_string_value
          if mapping_value&.downcase == "awaited".downcase
            result.awaited_source = Sphericon::Generated::Models::AwaitedSource.new
          elsif mapping_value&.downcase == "http".downcase
            result.http_source = Sphericon::Generated::Models::HttpSource.new
          elsif mapping_value&.downcase == "trigger".downcase
            result.trigger_source = Sphericon::Generated::Models::TriggerSource.new
          else
            result.awaited_source = Sphericon::Generated::Models::AwaitedSource.new
            result.http_source = Sphericon::Generated::Models::HttpSource.new
            result.trigger_source = Sphericon::Generated::Models::TriggerSource.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("AwaitedSource"), @backing_store.get("HttpSource"), @backing_store.get("TriggerSource")) if @backing_store.get("AwaitedSource") || @backing_store.get("HttpSource") || @backing_store.get("TriggerSource")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("AwaitedSource"), @backing_store.get("HttpSource"), @backing_store.get("TriggerSource")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
