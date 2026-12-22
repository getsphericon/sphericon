# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # An anonymous device with the namespace its id is in
      class ErasedVisitor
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

        # Whose id it is: the tracker's or a customer data platform's
        def namespace
          @backing_store.get("namespace")
        end

        def namespace=(value)
          @backing_store.set("namespace", value)
        end

        # The visitor id
        def visitor_id
          @backing_store.get("visitorId")
        end

        def visitor_id=(value)
          @backing_store.set("visitorId", value)
        end

        # Instantiates a new ErasedVisitor and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a erased_visitor
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ErasedVisitor.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "namespace" => ->(n) { @backing_store.set("namespace", n.get_string_value) },
            "visitorId" => ->(n) { @backing_store.set("visitorId", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("namespace", @backing_store.get("namespace"))
          writer.write_string_value("visitorId", @backing_store.get("visitorId"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
