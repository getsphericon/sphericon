# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A test of a moment: before or after a calendar day. The day begins and ends in the workspace'stime zone, where a date without a time, or a date-time without a UTC offset, is read too; abirthday is a date, compared with the day as one. A missing value, or one that is neither a datenor a date-time, fails it.
      class MomentTest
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

        # The calendar day compared with
        def day
          @backing_store.get("day")
        end

        def day=(value)
          @backing_store.set("day", value)
        end

        # The kind property
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # Which side of `day` the moment is on
        def operator
          @backing_store.get("operator")
        end

        def operator=(value)
          @backing_store.set("operator", value)
        end

        # Instantiates a new MomentTest and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a moment_test
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          MomentTest.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "day" => ->(n) { @backing_store.set("day", n.get_date_value) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::MomentTestKind)) },
            "operator" => ->(n) { @backing_store.set("operator", n.get_enum_value(Sphericon::Generated::Models::MomentOperator)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_date_value("day", @backing_store.get("day"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_enum_value("operator", @backing_store.get("operator"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
