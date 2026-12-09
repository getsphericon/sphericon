# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes WaitUntilDate, WaitUntilTimeOfDay
      class WaitUntilMoment
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type WaitUntilDate
        def wait_until_date
          @backing_store.get("WaitUntilDate")
        end

        def wait_until_date=(value)
          @backing_store.set("WaitUntilDate", value)
        end

        # Composed type representation for type WaitUntilTimeOfDay
        def wait_until_time_of_day
          @backing_store.get("WaitUntilTimeOfDay")
        end

        def wait_until_time_of_day=(value)
          @backing_store.set("WaitUntilTimeOfDay", value)
        end

        # Instantiates a new WaitUntilMoment and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a wait_until_moment
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = WaitUntilMoment.new
          mapping_value = parse_node.get_child_node("form")&.get_string_value
          if mapping_value&.downcase == "date".downcase
            result.wait_until_date = Sphericon::Generated::Models::WaitUntilDate.new
          elsif mapping_value&.downcase == "time_of_day".downcase
            result.wait_until_time_of_day = Sphericon::Generated::Models::WaitUntilTimeOfDay.new
          else
            result.wait_until_date = Sphericon::Generated::Models::WaitUntilDate.new
            result.wait_until_time_of_day = Sphericon::Generated::Models::WaitUntilTimeOfDay.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("WaitUntilDate"), @backing_store.get("WaitUntilTimeOfDay")) if @backing_store.get("WaitUntilDate") || @backing_store.get("WaitUntilTimeOfDay")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("WaitUntilDate"), @backing_store.get("WaitUntilTimeOfDay")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
