# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      class ConnectionFeatureCheck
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

        # A capability an installed adapter offers.
        def capability
          @backing_store.get("capability")
        end

        def capability=(value)
          @backing_store.set("capability", value)
        end

        # Present for delivery callbacks only.
        def hook_state
          @backing_store.get("hookState")
        end

        def hook_state=(value)
          @backing_store.set("hookState", value)
        end

        # Absent when the check found nothing in the feature's way.
        def issue
          @backing_store.get("issue")
        end

        def issue=(value)
          @backing_store.set("issue", value)
        end

        # Instantiates a new ConnectionFeatureCheck and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a connection_feature_check
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ConnectionFeatureCheck.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "availability" => ->(n) { @backing_store.set("availability", n.get_enum_value(Sphericon::Generated::Models::ConnectionCheckState)) },
            "capability" => ->(n) { @backing_store.set("capability", n.get_enum_value(Sphericon::Generated::Models::ProviderCapability)) },
            "hookState" => ->(n) { @backing_store.set("hookState", n.get_enum_value(Sphericon::Generated::Models::ConnectionHookState)) },
            "issue" => ->(n) { @backing_store.set("issue", n.get_enum_value(Sphericon::Generated::Models::ConnectionCheckIssue)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("availability", @backing_store.get("availability"))
          writer.write_enum_value("capability", @backing_store.get("capability"))
          writer.write_enum_value("hookState", @backing_store.get("hookState"))
          writer.write_enum_value("issue", @backing_store.get("issue"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
