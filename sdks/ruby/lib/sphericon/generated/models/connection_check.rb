# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Account checks are independent of stored activation state.
      class ConnectionCheck
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # Whether an account check found the account, a permission or a feature available.
        def access
          @backing_store.get("access")
        end

        def access=(value)
          @backing_store.set("access", value)
        end

        # The accountBalance property
        def account_balance
          @backing_store.get("accountBalance")
        end

        def account_balance=(value)
          @backing_store.set("accountBalance", value)
        end

        # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
        def additional_data
          @backing_store.get("AdditionalData")
        end

        def additional_data=(value)
          @backing_store.set("AdditionalData", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # The features property
        def features
          @backing_store.get("features")
        end

        def features=(value)
          @backing_store.set("features", value)
        end

        # Absent when the check found nothing in the account's way.
        def issue
          @backing_store.get("issue")
        end

        def issue=(value)
          @backing_store.set("issue", value)
        end

        # The permissions property
        def permissions
          @backing_store.get("permissions")
        end

        def permissions=(value)
          @backing_store.set("permissions", value)
        end

        # What the check found wrong with a setting, by code and property.
        def warnings
          @backing_store.get("warnings")
        end

        def warnings=(value)
          @backing_store.set("warnings", value)
        end

        # Instantiates a new ConnectionCheck and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a connection_check
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ConnectionCheck.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "access" => ->(n) { @backing_store.set("access", n.get_enum_value(Sphericon::Generated::Models::ConnectionCheckState)) },
            "accountBalance" => ->(n) { @backing_store.set("accountBalance", n.get_object_value(->(pn) { Sphericon::Generated::Models::ConnectionAccountBalance.create_from_discriminator_value(pn) })) },
            "features" => ->(n) { @backing_store.set("features", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::ConnectionFeatureCheck.create_from_discriminator_value(pn) })) },
            "issue" => ->(n) { @backing_store.set("issue", n.get_enum_value(Sphericon::Generated::Models::ConnectionCheckIssue)) },
            "permissions" => ->(n) { @backing_store.set("permissions", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::ConnectionPermissionCheck.create_from_discriminator_value(pn) })) },
            "warnings" => ->(n) { @backing_store.set("warnings", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::SenderWarning.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("access", @backing_store.get("access"))
          writer.write_object_value("accountBalance", @backing_store.get("accountBalance"))
          writer.write_collection_of_object_values("features", @backing_store.get("features"))
          writer.write_enum_value("issue", @backing_store.get("issue"))
          writer.write_collection_of_object_values("permissions", @backing_store.get("permissions"))
          writer.write_collection_of_object_values("warnings", @backing_store.get("warnings"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
