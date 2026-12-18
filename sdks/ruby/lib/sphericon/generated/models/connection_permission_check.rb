# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      class ConnectionPermissionCheck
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

        # Whether an account check found the account, a permission or a feature available.
        def availability
          @backing_store.get("availability")
        end

        def availability=(value)
          @backing_store.set("availability", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # The permission property
        def permission
          @backing_store.get("permission")
        end

        def permission=(value)
          @backing_store.set("permission", value)
        end

        # Instantiates a new ConnectionPermissionCheck and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a connection_permission_check
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ConnectionPermissionCheck.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "availability" => ->(n) { @backing_store.set("availability", n.get_enum_value(Sphericon::Generated::Models::ConnectionCheckState)) },
            "permission" => ->(n) { @backing_store.set("permission", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("availability", @backing_store.get("availability"))
          writer.write_string_value("permission", @backing_store.get("permission"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
