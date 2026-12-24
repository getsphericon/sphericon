# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Revenue of the whole Workspace
      class AnalyticsRevenue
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

        # The revenue of the Orders the Workspace sent, over some Report days, in the minor unit of theReporting currency (cents for USD). Each sale, refund and cancellation counts on the day ithappened. Orders in another currency are in no figure.
        def current
          @backing_store.get("current")
        end

        def current=(value)
          @backing_store.set("current", value)
        end

        # The revenue of the Orders the Workspace sent, over some Report days, in the minor unit of theReporting currency (cents for USD). Each sale, refund and cancellation counts on the day ithappened. Orders in another currency are in no figure.
        def previous
          @backing_store.get("previous")
        end

        def previous=(value)
          @backing_store.set("previous", value)
        end

        # The Reporting currency, null until the first order or an owner or admin sets it; every figure is zero until then
        def reporting_currency
          @backing_store.get("reportingCurrency")
        end

        def reporting_currency=(value)
          @backing_store.set("reportingCurrency", value)
        end

        # The period by `interval`, oldest first; absent without `interval`
        def series
          @backing_store.get("series")
        end

        def series=(value)
          @backing_store.set("series", value)
        end

        # Instantiates a new AnalyticsRevenue and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a analytics_revenue
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AnalyticsRevenue.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "current" => ->(n) { @backing_store.set("current", n.get_object_value(->(pn) { Sphericon::Generated::Models::AnalyticsRevenueFigures.create_from_discriminator_value(pn) })) },
            "previous" => ->(n) { @backing_store.set("previous", n.get_object_value(->(pn) { Sphericon::Generated::Models::AnalyticsRevenueFigures.create_from_discriminator_value(pn) })) },
            "reportingCurrency" => ->(n) { @backing_store.set("reportingCurrency", n.get_object_value(->(pn) { Sphericon::Generated::Models::CurrencyCode.create_from_discriminator_value(pn) })) },
            "series" => ->(n) { @backing_store.set("series", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::AnalyticsRevenueFigures.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("current", @backing_store.get("current"))
          writer.write_object_value("previous", @backing_store.get("previous"))
          writer.write_object_value("reportingCurrency", @backing_store.get("reportingCurrency"))
          writer.write_collection_of_object_values("series", @backing_store.get("series"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
