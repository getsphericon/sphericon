# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The results of the whole Workspace over a period and over the one before it (ADR 0370)
      class AnalyticsOverviewResource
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

        # The moment the figures are of. A period that ends today holds a day that is not over.
        def as_of
          @backing_store.get("asOf")
        end

        def as_of=(value)
          @backing_store.set("asOf", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # A row for each Channel the Workspace can send on, or sent on in either period
        def channels
          @backing_store.get("channels")
        end

        def channels=(value)
          @backing_store.set("channels", value)
        end

        # The Contacts of the Workspace
        def contacts
          @backing_store.get("contacts")
        end

        def contacts=(value)
          @backing_store.set("contacts", value)
        end

        # The period asked for
        def period
          @backing_store.get("period")
        end

        def period=(value)
          @backing_store.set("period", value)
        end

        # As many Report days just before it: each `previous`
        def previous_period
          @backing_store.get("previousPeriod")
        end

        def previous_period=(value)
          @backing_store.set("previousPeriod", value)
        end

        # Revenue of the whole Workspace
        def revenue
          @backing_store.get("revenue")
        end

        def revenue=(value)
          @backing_store.set("revenue", value)
        end

        # Instantiates a new AnalyticsOverviewResource and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a analytics_overview_resource
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AnalyticsOverviewResource.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "asOf" => ->(n) { @backing_store.set("asOf", n.get_date_time_value) },
            "channels" => ->(n) { @backing_store.set("channels", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::AnalyticsChannel.create_from_discriminator_value(pn) })) },
            "contacts" => ->(n) { @backing_store.set("contacts", n.get_object_value(->(pn) { Sphericon::Generated::Models::AnalyticsContacts.create_from_discriminator_value(pn) })) },
            "period" => ->(n) { @backing_store.set("period", n.get_object_value(->(pn) { Sphericon::Generated::Models::AnalyticsDays.create_from_discriminator_value(pn) })) },
            "previousPeriod" => ->(n) { @backing_store.set("previousPeriod", n.get_object_value(->(pn) { Sphericon::Generated::Models::AnalyticsDays.create_from_discriminator_value(pn) })) },
            "revenue" => ->(n) { @backing_store.set("revenue", n.get_object_value(->(pn) { Sphericon::Generated::Models::AnalyticsRevenue.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_date_time_value("asOf", @backing_store.get("asOf"))
          writer.write_collection_of_object_values("channels", @backing_store.get("channels"))
          writer.write_object_value("contacts", @backing_store.get("contacts"))
          writer.write_object_value("period", @backing_store.get("period"))
          writer.write_object_value("previousPeriod", @backing_store.get("previousPeriod"))
          writer.write_object_value("revenue", @backing_store.get("revenue"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
