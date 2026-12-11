# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A test of when a Contact's last Order was placed: a Contact with no Order, or only cancelledones, matches none of them (ADR 0162)
      class OrderLastTestInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Narrow the Orders to those with a line matching this filter on the line's keys: `product_id`,`sku`, `name`, `category`, `brand`, `variant`, `quantity` and `price` (ADR 0162, ADR 0180). AnOrder without lines matches none; the last Order is the last of those that pass.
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

        # Before or after a moment, or within the last days, of the placement of the last Order
        def when_escaped
          @backing_store.get("when")
        end

        def when_escaped=(value)
          @backing_store.set("when", value)
        end

        # Instantiates a new OrderLastTestInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a order_last_test_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          OrderLastTestInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "line" => ->(n) { @backing_store.set("line", n.get_object_value(->(pn) { Sphericon::Generated::Models::LineFilterInput.create_from_discriminator_value(pn) })) },
            "measure" => ->(n) { @backing_store.set("measure", n.get_enum_value(Sphericon::Generated::Models::OrderLastTestInputMeasure)) },
            "when" => ->(n) { @backing_store.set("when", n.get_object_value(->(pn) { Sphericon::Generated::Models::OrderLastWhenInput.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("line", @backing_store.get("line"))
          writer.write_enum_value("measure", @backing_store.get("measure"))
          writer.write_object_value("when", @backing_store.get("when"))
        end
      end
    end
  end
end
