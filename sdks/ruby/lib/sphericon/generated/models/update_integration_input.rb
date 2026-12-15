# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Update an Integration. Omit `config` to keep stored credentials; blank secret fields inside it keep the stored secret.
      class UpdateIntegrationInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Provider config submitted by the caller, discriminated by `kind`.
        def config
          @backing_store.get("config")
        end

        def config=(value)
          @backing_store.set("config", value)
        end

        # The enabled property
        def enabled
          @backing_store.get("enabled")
        end

        def enabled=(value)
          @backing_store.set("enabled", value)
        end

        # The Inbound adapter to read provider callbacks with; null removes it, omit to keep. Changing the adapter requires its settings in full: no secret carries over. A blank secret stays as saved; a new value rotates it
        def inbound
          @backing_store.get("inbound")
        end

        def inbound=(value)
          @backing_store.set("inbound", value)
        end

        # The isDefault property
        def is_default
          @backing_store.get("isDefault")
        end

        def is_default=(value)
          @backing_store.set("isDefault", value)
        end

        # Provider limit: most messages per rolling 24 hours (1 to 100 000 000); null clears the limit, omit to keep. An SES-compatible service (`sesCompatible`) cannot be left without it
        def max_per_day
          @backing_store.get("maxPerDay")
        end

        def max_per_day=(value)
          @backing_store.set("maxPerDay", value)
        end

        # Provider limit: most messages per second (1 to 10 000); null clears the limit, omit to keep. An SES-compatible service (`sesCompatible`) cannot be left without it
        def max_per_second
          @backing_store.get("maxPerSecond")
        end

        def max_per_second=(value)
          @backing_store.set("maxPerSecond", value)
        end

        # What a person calls a named row (a Tag, a Segment, a Rule, an Automation, a Template, aBroadcast, an Integration, a token, a Passkey, a Workspace): at most 100 characters. Surroundingspaces are trimmed before the name is stored, and a name that is empty then is refused (400).
        def name
          @backing_store.get("name")
        end

        def name=(value)
          @backing_store.set("name", value)
        end

        # Stop accepting the retiring value of every rotating secret
        def retire_secrets
          @backing_store.get("retireSecrets")
        end

        def retire_secrets=(value)
          @backing_store.set("retireSecrets", value)
        end

        # Instantiates a new UpdateIntegrationInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a update_integration_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          UpdateIntegrationInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "config" => ->(n) { @backing_store.set("config", n.get_object_value(->(pn) { Sphericon::Generated::Models::IntegrationConfigInput.create_from_discriminator_value(pn) })) },
            "enabled" => ->(n) { @backing_store.set("enabled", n.get_boolean_value) },
            "inbound" => ->(n) { @backing_store.set("inbound", n.get_object_value(->(pn) { Sphericon::Generated::Models::InboundInput.create_from_discriminator_value(pn) })) },
            "isDefault" => ->(n) { @backing_store.set("isDefault", n.get_boolean_value) },
            "maxPerDay" => ->(n) { @backing_store.set("maxPerDay", n.get_object_value(->(pn) { Sphericon::Generated::Models::MaxPerDay.create_from_discriminator_value(pn) })) },
            "maxPerSecond" => ->(n) { @backing_store.set("maxPerSecond", n.get_object_value(->(pn) { Sphericon::Generated::Models::MaxPerSecond.create_from_discriminator_value(pn) })) },
            "name" => ->(n) { @backing_store.set("name", n.get_string_value) },
            "retireSecrets" => ->(n) { @backing_store.set("retireSecrets", n.get_boolean_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("config", @backing_store.get("config"))
          writer.write_boolean_value("enabled", @backing_store.get("enabled"))
          writer.write_object_value("inbound", @backing_store.get("inbound"))
          writer.write_boolean_value("isDefault", @backing_store.get("isDefault"))
          writer.write_object_value("maxPerDay", @backing_store.get("maxPerDay"))
          writer.write_object_value("maxPerSecond", @backing_store.get("maxPerSecond"))
          writer.write_string_value("name", @backing_store.get("name"))
          writer.write_boolean_value("retireSecrets", @backing_store.get("retireSecrets"))
        end
      end
    end
  end
end
