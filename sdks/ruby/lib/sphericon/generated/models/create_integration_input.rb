# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Create an Integration. The provider and channel are derived from `config.kind`. A Test inbox (`inbox`) takes no credentials, never becomes the default by itself, and a second one is refused with 409. A Telegram bot (`telegram`) is checked with Telegram and its webhook set before the save; a refusal is a 400. A Twilio account (`twilioApiKey` or `twilioAuthToken`) is checked with Twilio and its sender's callbacks set before the save; a refusal is a 400
      class CreateIntegrationInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Provider config as a create writes it, discriminated by `kind`: what an update takes, with the secrets a create has no stored one of required (ADR 0234)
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

        # Whether it becomes its Channel's default. The first Integration of a Channel is its default whatever this says, except a Test inbox
        def is_default
          @backing_store.get("isDefault")
        end

        def is_default=(value)
          @backing_store.set("isDefault", value)
        end

        # Provider limit: most messages per rolling 24 hours (1 to 100 000 000); omit or null for no limit, except on an SES-compatible service (`sesCompatible`), which requires it
        def max_per_day
          @backing_store.get("maxPerDay")
        end

        def max_per_day=(value)
          @backing_store.set("maxPerDay", value)
        end

        # Provider limit: most messages per second (1 to 10 000); omit or null for no limit, except on an SES-compatible service (`sesCompatible`), which requires it
        def max_per_second
          @backing_store.get("maxPerSecond")
        end

        def max_per_second=(value)
          @backing_store.set("maxPerSecond", value)
        end

        # Blank names it after where it sends from: its host, its region or endpoint, its bot or its sender
        def name
          @backing_store.get("name")
        end

        def name=(value)
          @backing_store.set("name", value)
        end

        # The Preset's params, validated against its `paramsSchema`: read the schema first. A Telegram integration takes none; a Twilio integration takes the `twilio` Preset's `auth_token`, required beside an API key; one that sends with its Auth Token has its callbacks signed with that token when it is left out
        def params
          @backing_store.get("params")
        end

        def params=(value)
          @backing_store.set("params", value)
        end

        # Name of a Preset from `presets_list` to read provider callbacks (bounces, complaints) with. A Telegram integration takes none: it always reads its bot's updates with the built-in `telegram` Preset. A Twilio integration always reads its callbacks with the built-in `twilio` Preset, which no other integration takes
        def preset
          @backing_store.get("preset")
        end

        def preset=(value)
          @backing_store.set("preset", value)
        end

        # Instantiates a new CreateIntegrationInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a create_integration_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          CreateIntegrationInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "config" => ->(n) { @backing_store.set("config", n.get_object_value(->(pn) { Sphericon::Generated::Models::CreateIntegrationConfigInput.create_from_discriminator_value(pn) })) },
            "enabled" => ->(n) { @backing_store.set("enabled", n.get_boolean_value) },
            "isDefault" => ->(n) { @backing_store.set("isDefault", n.get_boolean_value) },
            "maxPerDay" => ->(n) { @backing_store.set("maxPerDay", n.get_object_value(->(pn) { Sphericon::Generated::Models::MaxPerDay.create_from_discriminator_value(pn) })) },
            "maxPerSecond" => ->(n) { @backing_store.set("maxPerSecond", n.get_object_value(->(pn) { Sphericon::Generated::Models::MaxPerSecond.create_from_discriminator_value(pn) })) },
            "name" => ->(n) { @backing_store.set("name", n.get_string_value) },
            "params" => ->(n) { @backing_store.set("params", n.get_object_value(->(pn) { Sphericon::Generated::Models::JsonObject.create_from_discriminator_value(pn) })) },
            "preset" => ->(n) { @backing_store.set("preset", n.get_object_value(->(pn) { Sphericon::Generated::Models::CreateIntegrationInputPreset.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("config", @backing_store.get("config"))
          writer.write_boolean_value("enabled", @backing_store.get("enabled"))
          writer.write_boolean_value("isDefault", @backing_store.get("isDefault"))
          writer.write_object_value("maxPerDay", @backing_store.get("maxPerDay"))
          writer.write_object_value("maxPerSecond", @backing_store.get("maxPerSecond"))
          writer.write_string_value("name", @backing_store.get("name"))
          writer.write_object_value("params", @backing_store.get("params"))
          writer.write_object_value("preset", @backing_store.get("preset"))
        end
      end
    end
  end
end
