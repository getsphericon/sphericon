# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # One period of the Control group, from when it was set until it was reset or turned off (nullwhile it runs): the Contacts of each side and their Orders over the period, read from the OrderMovements and never stored. A Contact counts on its side from its creation, as long as it wascreated before the period ended.
      class ControlGroupPeriodReport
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

        # The Contacts in the Control group
        def control_group_contacts
          @backing_store.get("controlGroupContacts")
        end

        def control_group_contacts=(value)
          @backing_store.set("controlGroupContacts", value)
        end

        # When it ended; null for the period that runs now
        def ended_at
          @backing_store.get("endedAt")
        end

        def ended_at=(value)
          @backing_store.set("endedAt", value)
        end

        # The share of the Contacts with at least one Order completed in the period, 0 to 1
        def ordering_share
          @backing_store.get("orderingShare")
        end

        def ordering_share=(value)
          @backing_store.set("orderingShare", value)
        end

        # Orders completed in the period per Contact
        def orders_per_contact
          @backing_store.get("ordersPerContact")
        end

        def orders_per_contact=(value)
          @backing_store.set("ordersPerContact", value)
        end

        # The Reporting currency the revenue is in; null until the first Order or an owner or adminsets it, and every revenue figure is zero until then
        def reporting_currency
          @backing_store.get("reportingCurrency")
        end

        def reporting_currency=(value)
          @backing_store.set("reportingCurrency", value)
        end

        # Every other Contact
        def rest_contacts
          @backing_store.get("restContacts")
        end

        def rest_contacts=(value)
          @backing_store.set("restContacts", value)
        end

        # Net revenue per Contact of the Orders' Movements in the period, in the minor unit of theReporting currency (cents for USD); Orders in another currency count nowhere
        def revenue_per_contact
          @backing_store.get("revenuePerContact")
        end

        def revenue_per_contact=(value)
          @backing_store.set("revenuePerContact", value)
        end

        # The percentage of the Contacts it held back
        def share
          @backing_store.get("share")
        end

        def share=(value)
          @backing_store.set("share", value)
        end

        # When the period began
        def started_at
          @backing_store.get("startedAt")
        end

        def started_at=(value)
          @backing_store.set("startedAt", value)
        end

        # Instantiates a new ControlGroupPeriodReport and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a control_group_period_report
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ControlGroupPeriodReport.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "controlGroupContacts" => ->(n) { @backing_store.set("controlGroupContacts", n.get_number_value) },
            "endedAt" => ->(n) { @backing_store.set("endedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "orderingShare" => ->(n) { @backing_store.set("orderingShare", n.get_object_value(->(pn) { Sphericon::Generated::Models::ControlGroupComparison.create_from_discriminator_value(pn) })) },
            "ordersPerContact" => ->(n) { @backing_store.set("ordersPerContact", n.get_object_value(->(pn) { Sphericon::Generated::Models::ControlGroupComparison.create_from_discriminator_value(pn) })) },
            "reportingCurrency" => ->(n) { @backing_store.set("reportingCurrency", n.get_object_value(->(pn) { Sphericon::Generated::Models::CurrencyCode.create_from_discriminator_value(pn) })) },
            "restContacts" => ->(n) { @backing_store.set("restContacts", n.get_number_value) },
            "revenuePerContact" => ->(n) { @backing_store.set("revenuePerContact", n.get_object_value(->(pn) { Sphericon::Generated::Models::ControlGroupComparison.create_from_discriminator_value(pn) })) },
            "share" => ->(n) { @backing_store.set("share", n.get_number_value) },
            "startedAt" => ->(n) { @backing_store.set("startedAt", n.get_date_time_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_number_value("controlGroupContacts", @backing_store.get("controlGroupContacts"))
          writer.write_object_value("endedAt", @backing_store.get("endedAt"))
          writer.write_object_value("orderingShare", @backing_store.get("orderingShare"))
          writer.write_object_value("ordersPerContact", @backing_store.get("ordersPerContact"))
          writer.write_object_value("reportingCurrency", @backing_store.get("reportingCurrency"))
          writer.write_number_value("restContacts", @backing_store.get("restContacts"))
          writer.write_object_value("revenuePerContact", @backing_store.get("revenuePerContact"))
          writer.write_number_value("share", @backing_store.get("share"))
          writer.write_date_time_value("startedAt", @backing_store.get("startedAt"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
