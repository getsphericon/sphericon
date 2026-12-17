# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A named authorization to use a Provider account in this Workspace.
      class ConnectionResource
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

        # Whether Workspace managers may replace its credentials.
        def can_change_authorization
          @backing_store.get("canChangeAuthorization")
        end

        def can_change_authorization=(value)
          @backing_store.set("canChangeAuthorization", value)
        end

        # Whether Workspace managers may remove it when it has no uses.
        def can_delete
          @backing_store.get("canDelete")
        end

        def can_delete=(value)
          @backing_store.set("canDelete", value)
        end

        # Whether Workspace managers may pause or resume it.
        def can_set_pause
          @backing_store.get("canSetPause")
        end

        def can_set_pause=(value)
          @backing_store.set("canSetPause", value)
        end

        # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # When a verified order most recently conflicted with an accepted financial fact.
        def last_order_conflict_at
          @backing_store.get("lastOrderConflictAt")
        end

        def last_order_conflict_at=(value)
          @backing_store.set("lastOrderConflictAt", value)
        end

        # Whether the Instance operator provisioned this Connection.
        def managed
          @backing_store.get("managed")
        end

        def managed=(value)
          @backing_store.set("managed", value)
        end

        # What a person calls a named row (a Tag, a Segment, a Rule, an Automation, a Template, aBroadcast, an Integration, a token, a Passkey, a Workspace): at most 100 characters. Surroundingspaces are trimmed before the name is stored, and a name that is empty then is refused (400).
        def name
          @backing_store.get("name")
        end

        def name=(value)
          @backing_store.set("name", value)
        end

        # Registration or release may require a retry if the provider call was interrupted.
        def order_subscription_state
          @backing_store.get("orderSubscriptionState")
        end

        def order_subscription_state=(value)
          @backing_store.set("orderSubscriptionState", value)
        end

        # Whether this Connection suspends every attached use.
        def paused
          @backing_store.get("paused")
        end

        def paused=(value)
          @backing_store.set("paused", value)
        end

        # The stable Provider identifier.
        def provider_id
          @backing_store.get("providerId")
        end

        def provider_id=(value)
          @backing_store.set("providerId", value)
        end

        # The version of the stored account settings.
        def settings_version
          @backing_store.get("settingsVersion")
        end

        def settings_version=(value)
          @backing_store.set("settingsVersion", value)
        end

        # Instantiates a new ConnectionResource and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a connection_resource
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ConnectionResource.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "canChangeAuthorization" => ->(n) { @backing_store.set("canChangeAuthorization", n.get_boolean_value) },
            "canDelete" => ->(n) { @backing_store.set("canDelete", n.get_boolean_value) },
            "canSetPause" => ->(n) { @backing_store.set("canSetPause", n.get_boolean_value) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "lastOrderConflictAt" => ->(n) { @backing_store.set("lastOrderConflictAt", n.get_date_time_value) },
            "managed" => ->(n) { @backing_store.set("managed", n.get_boolean_value) },
            "name" => ->(n) { @backing_store.set("name", n.get_string_value) },
            "orderSubscriptionState" => ->(n) { @backing_store.set("orderSubscriptionState", n.get_enum_value(Sphericon::Generated::Models::OrderSubscriptionState)) },
            "paused" => ->(n) { @backing_store.set("paused", n.get_boolean_value) },
            "providerId" => ->(n) { @backing_store.set("providerId", n.get_string_value) },
            "settingsVersion" => ->(n) { @backing_store.set("settingsVersion", n.get_number_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_boolean_value("canChangeAuthorization", @backing_store.get("canChangeAuthorization"))
          writer.write_boolean_value("canDelete", @backing_store.get("canDelete"))
          writer.write_boolean_value("canSetPause", @backing_store.get("canSetPause"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_date_time_value("lastOrderConflictAt", @backing_store.get("lastOrderConflictAt"))
          writer.write_boolean_value("managed", @backing_store.get("managed"))
          writer.write_string_value("name", @backing_store.get("name"))
          writer.write_enum_value("orderSubscriptionState", @backing_store.get("orderSubscriptionState"))
          writer.write_boolean_value("paused", @backing_store.get("paused"))
          writer.write_string_value("providerId", @backing_store.get("providerId"))
          writer.write_number_value("settingsVersion", @backing_store.get("settingsVersion"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
