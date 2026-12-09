# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A test of a moment: before or after `at`. Only a date-time with a UTC offset is a moment: amissing value, a date without a time, a date-time without an offset or a value that is not adate-time fails it.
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

        # The moment compared with
        def at
          @backing_store.get("at")
        end

        def at=(value)
          @backing_store.set("at", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # The kind property
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # Which side of `at` the moment is on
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
            "at" => ->(n) { @backing_store.set("at", n.get_date_time_value) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::MomentTestKind)) },
            "operator" => ->(n) { @backing_store.set("operator", n.get_enum_value(Sphericon::Generated::Models::MomentOperator)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_date_time_value("at", @backing_store.get("at"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_enum_value("operator", @backing_store.get("operator"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
