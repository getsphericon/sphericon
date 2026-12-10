# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The Orders credited to one Broadcast or Automation and the net revenue of their Movements(ADR 0064), in the Reporting currency, read from the Movements and never stored: a refundlowers `amount` on its own day. Orders in another currency are counted in neither field.
      class MessageRevenue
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

        # Net revenue of those Orders, in the minor unit of the Reporting currency (cents for USD)
        def amount
          @backing_store.get("amount")
        end

        def amount=(value)
          @backing_store.set("amount", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Orders completed that are credited to it, in the Reporting currency
        def orders
          @backing_store.get("orders")
        end

        def orders=(value)
          @backing_store.set("orders", value)
        end

        # The Reporting currency, null until the first order or an owner or admin sets it; every figure is zero until then
        def reporting_currency
          @backing_store.get("reportingCurrency")
        end

        def reporting_currency=(value)
          @backing_store.set("reportingCurrency", value)
        end

        # Instantiates a new MessageRevenue and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a message_revenue
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          MessageRevenue.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "amount" => ->(n) { @backing_store.set("amount", n.get_number_value) },
            "orders" => ->(n) { @backing_store.set("orders", n.get_number_value) },
            "reportingCurrency" => ->(n) { @backing_store.set("reportingCurrency", n.get_object_value(->(pn) { Sphericon::Generated::Models::CurrencyCode.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_number_value("amount", @backing_store.get("amount"))
          writer.write_number_value("orders", @backing_store.get("orders"))
          writer.write_object_value("reportingCurrency", @backing_store.get("reportingCurrency"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
