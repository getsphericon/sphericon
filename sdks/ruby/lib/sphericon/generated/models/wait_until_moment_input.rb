# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes WaitUntilDateInput, WaitUntilTimeOfDayInput
      class WaitUntilMomentInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type WaitUntilDateInput
        def wait_until_date_input
          @backing_store.get("WaitUntilDateInput")
        end

        def wait_until_date_input=(value)
          @backing_store.set("WaitUntilDateInput", value)
        end

        # Composed type representation for type WaitUntilTimeOfDayInput
        def wait_until_time_of_day_input
          @backing_store.get("WaitUntilTimeOfDayInput")
        end

        def wait_until_time_of_day_input=(value)
          @backing_store.set("WaitUntilTimeOfDayInput", value)
        end

        # Instantiates a new WaitUntilMomentInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a wait_until_moment_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = WaitUntilMomentInput.new
          mapping_value = parse_node.get_child_node("form")&.get_string_value
          if mapping_value&.downcase == "date".downcase
            result.wait_until_date_input = Sphericon::Generated::Models::WaitUntilDateInput.new
          elsif mapping_value&.downcase == "time_of_day".downcase
            result.wait_until_time_of_day_input = Sphericon::Generated::Models::WaitUntilTimeOfDayInput.new
          else
            result.wait_until_date_input = Sphericon::Generated::Models::WaitUntilDateInput.new
            result.wait_until_time_of_day_input = Sphericon::Generated::Models::WaitUntilTimeOfDayInput.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("WaitUntilDateInput"), @backing_store.get("WaitUntilTimeOfDayInput")) if @backing_store.get("WaitUntilDateInput") || @backing_store.get("WaitUntilTimeOfDayInput")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("WaitUntilDateInput"), @backing_store.get("WaitUntilTimeOfDayInput")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
