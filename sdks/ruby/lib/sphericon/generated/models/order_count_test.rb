# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A test of how many Orders a Contact has: at least or at most `times`, over all time or within thelast `withinDays` days of their placement. "No Order in 90 days" is atMost 0 within 90 days, whicha Contact who never ordered also meets. A cancelled Order is not counted; a refunded one is, inany currency (ADR 0162).
      class OrderCountTest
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

        # Narrow the Orders to those with a line matching this filter on the line's keys: `product_id`,`sku`, `name`, `category`, `brand`, `variant`, `quantity` and `price` (ADR 0162, ADR 0180). AnOrder without lines matches none; the measure is taken over the Orders that pass, whole.
        def line
          @backing_store.get("line")
        end

        def line=(value)
          @backing_store.set("line", value)
        end

        # The measure property
        def measure
          @backing_store.get("measure")
        end

        def measure=(value)
          @backing_store.set("measure", value)
        end

        # How the count is bounded
        def operator
          @backing_store.get("operator")
        end

        def operator=(value)
          @backing_store.set("operator", value)
        end

        # The bound: zero or more
        def times
          @backing_store.get("times")
        end

        def times=(value)
          @backing_store.set("times", value)
        end

        # Count only the Orders placed in the last this many days; absent counts all time
        def within_days
          @backing_store.get("withinDays")
        end

        def within_days=(value)
          @backing_store.set("withinDays", value)
        end

        # Instantiates a new OrderCountTest and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a order_count_test
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          OrderCountTest.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "line" => ->(n) { @backing_store.set("line", n.get_object_value(->(pn) { Sphericon::Generated::Models::LineFilter.create_from_discriminator_value(pn) })) },
            "measure" => ->(n) { @backing_store.set("measure", n.get_enum_value(Sphericon::Generated::Models::OrderCountTestMeasure)) },
            "operator" => ->(n) { @backing_store.set("operator", n.get_enum_value(Sphericon::Generated::Models::EventCountOperator)) },
            "times" => ->(n) { @backing_store.set("times", n.get_number_value) },
            "withinDays" => ->(n) { @backing_store.set("withinDays", n.get_number_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("line", @backing_store.get("line"))
          writer.write_enum_value("measure", @backing_store.get("measure"))
          writer.write_enum_value("operator", @backing_store.get("operator"))
          writer.write_number_value("times", @backing_store.get("times"))
          writer.write_number_value("withinDays", @backing_store.get("withinDays"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
