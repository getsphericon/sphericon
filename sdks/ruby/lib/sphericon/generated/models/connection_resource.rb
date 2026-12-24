# frozen_string_literal: true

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

        # The Connection ID.
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # Whether the Instance operator provisioned this Connection.
        def managed
          @backing_store.get("managed")
        end

        def managed=(value)
          @backing_store.set("managed", value)
        end

        # Provider limit set on the Connection: most messages per rolling 24 hours, shared by every Integration through it; null means none set
        def max_per_day
          @backing_store.get("maxPerDay")
        end

        def max_per_day=(value)
          @backing_store.set("maxPerDay", value)
        end

        # Provider limit set on the Connection: most messages per second, shared by every Integration through it (ADR 0327); null means none set
        def max_per_second
          @backing_store.get("maxPerSecond")
        end

        def max_per_second=(value)
          @backing_store.set("maxPerSecond", value)
        end

        # At most 100 characters; surrounding spaces are trimmed, and a name empty then is refused (400)
        def name
          @backing_store.get("name")
        end

        def name=(value)
          @backing_store.set("name", value)
        end

        # Whether this account needs a look (ADR 0305), as the server decides it from `standing`: it holds its Integrations, or its provider has put it on probation or in its sandbox. What one Integration through it needs is not counted, nor is a quota that could not be read.
        def needs_attention
          @backing_store.get("needsAttention")
        end

        def needs_attention=(value)
          @backing_store.set("needsAttention", value)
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

        # The Provider limit as enforced: the lower of the one set and the quota the provider reports, the one set on a tie
        def provider_limit
          @backing_store.get("providerLimit")
        end

        def provider_limit=(value)
          @backing_store.set("providerLimit", value)
        end

        # The revision of the state this answer shows (ADR 0119, 0222), which is also the answer's `ETag`: an update names it in `If-Match`. What the provider says of the account does not move it, nor does a token refresh or a store synchronization
        def revision
          @backing_store.get("revision")
        end

        def revision=(value)
          @backing_store.set("revision", value)
        end

        # The version of the stored account settings.
        def settings_version
          @backing_store.get("settingsVersion")
        end

        def settings_version=(value)
          @backing_store.set("settingsVersion", value)
        end

        # What the provider says about this Connection's account (ADR 0327): read once for every Integration through it, never per Integration.
        def standing
          @backing_store.get("standing")
        end

        def standing=(value)
          @backing_store.set("standing", value)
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
            "managed" => ->(n) { @backing_store.set("managed", n.get_boolean_value) },
            "maxPerDay" => ->(n) { @backing_store.set("maxPerDay", n.get_object_value(->(pn) { Sphericon::Generated::Models::ConnectionResourceMaxPerDay.create_from_discriminator_value(pn) })) },
            "maxPerSecond" => ->(n) { @backing_store.set("maxPerSecond", n.get_object_value(->(pn) { Sphericon::Generated::Models::ConnectionResourceMaxPerSecond.create_from_discriminator_value(pn) })) },
            "name" => ->(n) { @backing_store.set("name", n.get_string_value) },
            "needsAttention" => ->(n) { @backing_store.set("needsAttention", n.get_boolean_value) },
            "paused" => ->(n) { @backing_store.set("paused", n.get_boolean_value) },
            "providerId" => ->(n) { @backing_store.set("providerId", n.get_string_value) },
            "providerLimit" => ->(n) { @backing_store.set("providerLimit", n.get_object_value(->(pn) { Sphericon::Generated::Models::ProviderLimitStatus.create_from_discriminator_value(pn) })) },
            "revision" => ->(n) { @backing_store.set("revision", n.get_number_value) },
            "settingsVersion" => ->(n) { @backing_store.set("settingsVersion", n.get_number_value) },
            "standing" => ->(n) { @backing_store.set("standing", n.get_object_value(->(pn) { Sphericon::Generated::Models::ConnectionStanding.create_from_discriminator_value(pn) })) }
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
          writer.write_boolean_value("managed", @backing_store.get("managed"))
          writer.write_object_value("maxPerDay", @backing_store.get("maxPerDay"))
          writer.write_object_value("maxPerSecond", @backing_store.get("maxPerSecond"))
          writer.write_string_value("name", @backing_store.get("name"))
          writer.write_boolean_value("needsAttention", @backing_store.get("needsAttention"))
          writer.write_boolean_value("paused", @backing_store.get("paused"))
          writer.write_string_value("providerId", @backing_store.get("providerId"))
          writer.write_object_value("providerLimit", @backing_store.get("providerLimit"))
          writer.write_number_value("revision", @backing_store.get("revision"))
          writer.write_number_value("settingsVersion", @backing_store.get("settingsVersion"))
          writer.write_object_value("standing", @backing_store.get("standing"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
