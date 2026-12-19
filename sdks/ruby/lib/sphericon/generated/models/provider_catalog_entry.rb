# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Installed Provider metadata independent of any connected account.
      class ProviderCatalogEntry
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # The accountSchema property
        def account_schema
          @backing_store.get("accountSchema")
        end

        def account_schema=(value)
          @backing_store.set("accountSchema", value)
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

        # The capabilities property
        def capabilities
          @backing_store.get("capabilities")
        end

        def capabilities=(value)
          @backing_store.set("capabilities", value)
        end

        # The categories property
        def categories
          @backing_store.get("categories")
        end

        def categories=(value)
          @backing_store.set("categories", value)
        end

        # The description property
        def description
          @backing_store.get("description")
        end

        def description=(value)
          @backing_store.set("description", value)
        end

        # The displayName property
        def display_name
          @backing_store.get("displayName")
        end

        def display_name=(value)
          @backing_store.set("displayName", value)
        end

        # The documentationUrl property
        def documentation_url
          @backing_store.get("documentationUrl")
        end

        def documentation_url=(value)
          @backing_store.set("documentationUrl", value)
        end

        # The selected adapter is available and supports Event source intake.
        def event_source_available
          @backing_store.get("eventSourceAvailable")
        end

        def event_source_available=(value)
          @backing_store.set("eventSourceAvailable", value)
        end

        # The iconUrl property
        def icon_url
          @backing_store.get("iconUrl")
        end

        def icon_url=(value)
          @backing_store.set("iconUrl", value)
        end

        # How far the adapter is along; absent when its manifest names none.
        def maturity
          @backing_store.get("maturity")
        end

        def maturity=(value)
          @backing_store.set("maturity", value)
        end

        # The providerId property
        def provider_id
          @backing_store.get("providerId")
        end

        def provider_id=(value)
          @backing_store.set("providerId", value)
        end

        # How a Workspace sets the Provider up from the catalog, or why it cannot: a setup flow the app understands, or the reason the adapter's manifest or its executor holds it back.
        def setup
          @backing_store.get("setup")
        end

        def setup=(value)
          @backing_store.set("setup", value)
        end

        # The setupInstructions property
        def setup_instructions
          @backing_store.get("setupInstructions")
        end

        def setup_instructions=(value)
          @backing_store.set("setupInstructions", value)
        end

        # The smsSendSchema property
        def sms_send_schema
          @backing_store.get("smsSendSchema")
        end

        def sms_send_schema=(value)
          @backing_store.set("smsSendSchema", value)
        end

        # Present when `setup` is `unsupportedProvider` because of a setup schema.
        def unsupported
          @backing_store.get("unsupported")
        end

        def unsupported=(value)
          @backing_store.set("unsupported", value)
        end

        # Instantiates a new ProviderCatalogEntry and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a provider_catalog_entry
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ProviderCatalogEntry.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "accountSchema" => ->(n) { @backing_store.set("accountSchema", n.get_string_value) },
            "capabilities" => ->(n) { @backing_store.set("capabilities", n.get_collection_of_enum_values(Sphericon::Generated::Models::ProviderCapability)) },
            "categories" => ->(n) { @backing_store.set("categories", n.get_collection_of_enum_values(Sphericon::Generated::Models::ProviderCategory)) },
            "description" => ->(n) { @backing_store.set("description", n.get_string_value) },
            "displayName" => ->(n) { @backing_store.set("displayName", n.get_string_value) },
            "documentationUrl" => ->(n) { @backing_store.set("documentationUrl", n.get_string_value) },
            "eventSourceAvailable" => ->(n) { @backing_store.set("eventSourceAvailable", n.get_boolean_value) },
            "iconUrl" => ->(n) { @backing_store.set("iconUrl", n.get_string_value) },
            "maturity" => ->(n) { @backing_store.set("maturity", n.get_enum_value(Sphericon::Generated::Models::ProviderMaturity)) },
            "providerId" => ->(n) { @backing_store.set("providerId", n.get_string_value) },
            "setup" => ->(n) { @backing_store.set("setup", n.get_enum_value(Sphericon::Generated::Models::ProviderSetup)) },
            "setupInstructions" => ->(n) { @backing_store.set("setupInstructions", n.get_string_value) },
            "smsSendSchema" => ->(n) { @backing_store.set("smsSendSchema", n.get_string_value) },
            "unsupported" => ->(n) { @backing_store.set("unsupported", n.get_object_value(->(pn) { Sphericon::Generated::Models::ProviderUnsupported.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("accountSchema", @backing_store.get("accountSchema"))
          writer.write_collection_of_enum_values("capabilities", @backing_store.get("capabilities"))
          writer.write_collection_of_enum_values("categories", @backing_store.get("categories"))
          writer.write_string_value("description", @backing_store.get("description"))
          writer.write_string_value("displayName", @backing_store.get("displayName"))
          writer.write_string_value("documentationUrl", @backing_store.get("documentationUrl"))
          writer.write_boolean_value("eventSourceAvailable", @backing_store.get("eventSourceAvailable"))
          writer.write_string_value("iconUrl", @backing_store.get("iconUrl"))
          writer.write_enum_value("maturity", @backing_store.get("maturity"))
          writer.write_string_value("providerId", @backing_store.get("providerId"))
          writer.write_enum_value("setup", @backing_store.get("setup"))
          writer.write_string_value("setupInstructions", @backing_store.get("setupInstructions"))
          writer.write_string_value("smsSendSchema", @backing_store.get("smsSendSchema"))
          writer.write_object_value("unsupported", @backing_store.get("unsupported"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
