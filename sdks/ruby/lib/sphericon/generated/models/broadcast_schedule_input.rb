# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes LocalTimeScheduleInput, MomentScheduleInput
      class BroadcastScheduleInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type LocalTimeScheduleInput
        def local_time_schedule_input
          @backing_store.get("LocalTimeScheduleInput")
        end

        def local_time_schedule_input=(value)
          @backing_store.set("LocalTimeScheduleInput", value)
        end

        # Composed type representation for type MomentScheduleInput
        def moment_schedule_input
          @backing_store.get("MomentScheduleInput")
        end

        def moment_schedule_input=(value)
          @backing_store.set("MomentScheduleInput", value)
        end

        # Instantiates a new BroadcastScheduleInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a broadcast_schedule_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = BroadcastScheduleInput.new
          mapping_value = parse_node.get_child_node("kind")&.get_string_value
          if mapping_value&.downcase == "localTime".downcase
            result.local_time_schedule_input = Sphericon::Generated::Models::LocalTimeScheduleInput.new
          elsif mapping_value&.downcase == "moment".downcase
            result.moment_schedule_input = Sphericon::Generated::Models::MomentScheduleInput.new
          else
            result.local_time_schedule_input = Sphericon::Generated::Models::LocalTimeScheduleInput.new
            result.moment_schedule_input = Sphericon::Generated::Models::MomentScheduleInput.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("LocalTimeScheduleInput"), @backing_store.get("MomentScheduleInput")) if @backing_store.get("LocalTimeScheduleInput") || @backing_store.get("MomentScheduleInput")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("LocalTimeScheduleInput"), @backing_store.get("MomentScheduleInput")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
