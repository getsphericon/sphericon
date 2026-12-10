# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes AutomationPeriodResultsAverageDurationSecondsMember1, number
      class AutomationPeriodResultsAverageDurationSeconds
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Composed type representation for type AutomationPeriodResultsAverageDurationSecondsMember1
        def automation_period_results_average_duration_seconds_member1
          @backing_store.get("AutomationPeriodResults_averageDurationSecondsMember1")
        end

        def automation_period_results_average_duration_seconds_member1=(value)
          @backing_store.set("AutomationPeriodResults_averageDurationSecondsMember1", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type number
        def int64
          @backing_store.get("int64")
        end

        def int64=(value)
          @backing_store.set("int64", value)
        end

        # Instantiates a new AutomationPeriodResultsAverageDurationSeconds and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a automation_period_results_average_duration_seconds
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = AutomationPeriodResultsAverageDurationSeconds.new
          val_int64 = parse_node.get_number_value
          if !val_int64.nil?
            result.int64 = val_int64
          else
            result.automation_period_results_average_duration_seconds_member1 = Sphericon::Generated::Models::AutomationPeriodResultsAverageDurationSecondsMember1.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("AutomationPeriodResults_averageDurationSecondsMember1")) if @backing_store.get("AutomationPeriodResults_averageDurationSecondsMember1")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          if !@backing_store.get("int64").nil?
            writer.write_number_value(nil, @backing_store.get("int64"))
          else
            composed_values = [@backing_store.get("AutomationPeriodResults_averageDurationSecondsMember1")].compact
            writer.write_object_value(nil, *composed_values) unless composed_values.empty?
          end
        end
      end
    end
  end
end
