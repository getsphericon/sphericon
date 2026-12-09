# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # An automation's results over a period of Report days, read from its enrollments, with theperiod just before it to compare with
      class AutomationResults
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
        def additional_data
          @backing_store.get("AdditionalData")
        end

        def additional_data=(value)
          @backing_store.set("AdditionalData", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # The period ending today
        def current
          @backing_store.get("current")
        end

        def current=(value)
          @backing_store.set("current", value)
        end

        # The period the results are read over
        def period
          @backing_store.get("period")
        end

        def period=(value)
          @backing_store.set("period", value)
        end

        # As many Report days just before it
        def previous
          @backing_store.get("previous")
        end

        def previous=(value)
          @backing_store.set("previous", value)
        end

        # The current period by Report day, oldest first, a day with nothing at zero
        def series
          @backing_store.get("series")
        end

        def series=(value)
          @backing_store.set("series", value)
        end

        # Instantiates a new AutomationResults and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a automation_results
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AutomationResults.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "current" => ->(n) { @backing_store.set("current", n.get_object_value(->(pn) { Sphericon::Generated::Models::AutomationPeriodResults.create_from_discriminator_value(pn) })) },
            "period" => ->(n) { @backing_store.set("period", n.get_enum_value(Sphericon::Generated::Models::AutomationReportPeriod)) },
            "previous" => ->(n) { @backing_store.set("previous", n.get_object_value(->(pn) { Sphericon::Generated::Models::AutomationPeriodResults.create_from_discriminator_value(pn) })) },
            "series" => ->(n) { @backing_store.set("series", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::AutomationResultsPoint.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("current", @backing_store.get("current"))
          writer.write_enum_value("period", @backing_store.get("period"))
          writer.write_object_value("previous", @backing_store.get("previous"))
          writer.write_collection_of_object_values("series", @backing_store.get("series"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
