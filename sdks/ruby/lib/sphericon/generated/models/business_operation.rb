# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Safe diagnostic for one operation, in the order received.
      class BusinessOperation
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

        # The kind property
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # The outcome property
        def outcome
          @backing_store.get("outcome")
        end

        def outcome=(value)
          @backing_store.set("outcome", value)
        end

        # When the current object properties were read. Absent for stored occurrence facts.
        def properties_as_of
          @backing_store.get("propertiesAsOf")
        end

        def properties_as_of=(value)
          @backing_store.set("propertiesAsOf", value)
        end

        # A safe reason code for an ignored operation.
        def reason
          @backing_store.get("reason")
        end

        def reason=(value)
          @backing_store.set("reason", value)
        end

        # Instantiates a new BusinessOperation and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a business_operation
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          BusinessOperation.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::BusinessOperationKind)) },
            "outcome" => ->(n) { @backing_store.set("outcome", n.get_enum_value(Sphericon::Generated::Models::BusinessOperationOutcome)) },
            "propertiesAsOf" => ->(n) { @backing_store.set("propertiesAsOf", n.get_date_time_value) },
            "reason" => ->(n) { @backing_store.set("reason", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_enum_value("outcome", @backing_store.get("outcome"))
          writer.write_date_time_value("propertiesAsOf", @backing_store.get("propertiesAsOf"))
          writer.write_string_value("reason", @backing_store.get("reason"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
