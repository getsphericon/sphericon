# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A sending-provider Integration. Credentials are write-only: the config is returned with secrets redacted.
      class IntegrationResource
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

        # Delivery channel
        def channel
          @backing_store.get("channel")
        end

        def channel=(value)
          @backing_store.set("channel", value)
        end

        # Provider config (secrets redacted)
        def config
          @backing_store.get("config")
        end

        def config=(value)
          @backing_store.set("config", value)
        end

        # Creation timestamp
        def created_at
          @backing_store.get("createdAt")
        end

        def created_at=(value)
          @backing_store.set("createdAt", value)
        end

        # When the integration was deleted (discarded); null while it is kept. A deleted integration is no longer listed, is read-only and cannot be restored, but stays readable by id for the history that names it; it is never the default, takes no new work, and its hook still reads the provider's callbacks.
        def discarded_at
          @backing_store.get("discardedAt")
        end

        def discarded_at=(value)
          @backing_store.set("discardedAt", value)
        end

        # Whether this integration may be used for sending
        def enabled
          @backing_store.get("enabled")
        end

        def enabled=(value)
          @backing_store.set("enabled", value)
        end

        # Where the provider posts this Integration's callbacks: paste it into the provider. The key in it is an address, not the authentication (the Preset's signature or secret is)
        def hook_url
          @backing_store.get("hookUrl")
        end

        def hook_url=(value)
          @backing_store.set("hookUrl", value)
        end

        # Unique identifier
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # Whether this is the default provider for its channel
        def is_default
          @backing_store.get("isDefault")
        end

        def is_default=(value)
          @backing_store.set("isDefault", value)
        end

        # Provider limit set on the Integration: most messages per rolling 24 hours; null means none
        def max_per_day
          @backing_store.get("maxPerDay")
        end

        def max_per_day=(value)
          @backing_store.set("maxPerDay", value)
        end

        # Provider limit set on the Integration: most messages per second; null means none
        def max_per_second
          @backing_store.get("maxPerSecond")
        end

        def max_per_second=(value)
          @backing_store.set("maxPerSecond", value)
        end

        # Human-readable label
        def name
          @backing_store.get("name")
        end

        def name=(value)
          @backing_store.set("name", value)
        end

        # The Preset's params as saved. A secret param (`writeOnly` in the Preset's schema) is shown as `********`, never its value
        def params
          @backing_store.get("params")
        end

        def params=(value)
          @backing_store.set("params", value)
        end

        # The Preset this Integration's provider callbacks are read with; null when it receives none
        def preset
          @backing_store.get("preset")
        end

        def preset=(value)
          @backing_store.set("preset", value)
        end

        # Concrete provider
        def provider
          @backing_store.get("provider")
        end

        def provider=(value)
          @backing_store.set("provider", value)
        end

        # The Provider limit as enforced and 24-hour usage
        def provider_limit
          @backing_store.get("providerLimit")
        end

        def provider_limit=(value)
          @backing_store.set("providerLimit", value)
        end

        # The revision of the state this answer shows (ADR 0119, 0222), which is also the answer's `ETag`: an update names it in `If-Match`. A provider's reading of the integration (its quota, standing and refusal) does not move it
        def revision
          @backing_store.get("revision")
        end

        def revision=(value)
          @backing_store.set("revision", value)
        end

        # Names of the secret params that are rotating: a retiring value is still accepted beside the current one
        def secrets_retiring
          @backing_store.get("secretsRetiring")
        end

        def secrets_retiring=(value)
          @backing_store.set("secretsRetiring", value)
        end

        # Last update timestamp
        def updated_at
          @backing_store.get("updatedAt")
        end

        def updated_at=(value)
          @backing_store.set("updatedAt", value)
        end

        # Instantiates a new IntegrationResource and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a integration_resource
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          IntegrationResource.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "channel" => ->(n) { @backing_store.set("channel", n.get_enum_value(Sphericon::Generated::Models::IntegrationChannel)) },
            "config" => ->(n) { @backing_store.set("config", n.get_object_value(->(pn) { Sphericon::Generated::Models::IntegrationConfig.create_from_discriminator_value(pn) })) },
            "createdAt" => ->(n) { @backing_store.set("createdAt", n.get_date_time_value) },
            "discardedAt" => ->(n) { @backing_store.set("discardedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "enabled" => ->(n) { @backing_store.set("enabled", n.get_boolean_value) },
            "hookUrl" => ->(n) { @backing_store.set("hookUrl", n.get_string_value) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "isDefault" => ->(n) { @backing_store.set("isDefault", n.get_boolean_value) },
            "maxPerDay" => ->(n) { @backing_store.set("maxPerDay", n.get_object_value(->(pn) { Sphericon::Generated::Models::IntegrationResourceMaxPerDay.create_from_discriminator_value(pn) })) },
            "maxPerSecond" => ->(n) { @backing_store.set("maxPerSecond", n.get_object_value(->(pn) { Sphericon::Generated::Models::IntegrationResourceMaxPerSecond.create_from_discriminator_value(pn) })) },
            "name" => ->(n) { @backing_store.set("name", n.get_string_value) },
            "params" => ->(n) { @backing_store.set("params", n.get_object_value(->(pn) { Sphericon::Generated::Models::JsonObject.create_from_discriminator_value(pn) })) },
            "preset" => ->(n) { @backing_store.set("preset", n.get_object_value(->(pn) { Sphericon::Generated::Models::IntegrationResourcePreset.create_from_discriminator_value(pn) })) },
            "provider" => ->(n) { @backing_store.set("provider", n.get_enum_value(Sphericon::Generated::Models::IntegrationProvider)) },
            "providerLimit" => ->(n) { @backing_store.set("providerLimit", n.get_object_value(->(pn) { Sphericon::Generated::Models::ProviderLimitStatus.create_from_discriminator_value(pn) })) },
            "revision" => ->(n) { @backing_store.set("revision", n.get_number_value) },
            "secretsRetiring" => ->(n) { @backing_store.set("secretsRetiring", n.get_collection_of_primitive_values(String)) },
            "updatedAt" => ->(n) { @backing_store.set("updatedAt", n.get_date_time_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("channel", @backing_store.get("channel"))
          writer.write_object_value("config", @backing_store.get("config"))
          writer.write_date_time_value("createdAt", @backing_store.get("createdAt"))
          writer.write_object_value("discardedAt", @backing_store.get("discardedAt"))
          writer.write_boolean_value("enabled", @backing_store.get("enabled"))
          writer.write_string_value("hookUrl", @backing_store.get("hookUrl"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_boolean_value("isDefault", @backing_store.get("isDefault"))
          writer.write_object_value("maxPerDay", @backing_store.get("maxPerDay"))
          writer.write_object_value("maxPerSecond", @backing_store.get("maxPerSecond"))
          writer.write_string_value("name", @backing_store.get("name"))
          writer.write_object_value("params", @backing_store.get("params"))
          writer.write_object_value("preset", @backing_store.get("preset"))
          writer.write_enum_value("provider", @backing_store.get("provider"))
          writer.write_object_value("providerLimit", @backing_store.get("providerLimit"))
          writer.write_number_value("revision", @backing_store.get("revision"))
          writer.write_collection_of_primitive_values("secretsRetiring", @backing_store.get("secretsRetiring"))
          writer.write_date_time_value("updatedAt", @backing_store.get("updatedAt"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
