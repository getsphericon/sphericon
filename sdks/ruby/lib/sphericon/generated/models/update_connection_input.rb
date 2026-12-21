# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Update the Connection's name and Provider limit. Supplied settings are verified for the same Provider account before saving.
      class UpdateConnectionInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Write-only account settings. Field names come from the installed Provider manifest.
        def authorization
          @backing_store.get("authorization")
        end

        def authorization=(value)
          @backing_store.set("authorization", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Provider limit: most messages per rolling 24 hours (1 to 100 000 000) for every Integration through the Connection together; null clears the limit, omit to keep
        def max_per_day
          @backing_store.get("maxPerDay")
        end

        def max_per_day=(value)
          @backing_store.set("maxPerDay", value)
        end

        # Provider limit: most messages per second (1 to 10 000) for every Integration through the Connection together; null clears the limit, omit to keep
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

        # Instantiates a new UpdateConnectionInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a update_connection_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          UpdateConnectionInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "authorization" => ->(n) { @backing_store.set("authorization", n.get_object_value(->(pn) { Sphericon::Generated::Models::ConnectionSettings.create_from_discriminator_value(pn) })) },
            "maxPerDay" => ->(n) { @backing_store.set("maxPerDay", n.get_object_value(->(pn) { Sphericon::Generated::Models::MaxPerDay.create_from_discriminator_value(pn) })) },
            "maxPerSecond" => ->(n) { @backing_store.set("maxPerSecond", n.get_object_value(->(pn) { Sphericon::Generated::Models::MaxPerSecond.create_from_discriminator_value(pn) })) },
            "name" => ->(n) { @backing_store.set("name", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("authorization", @backing_store.get("authorization"))
          writer.write_object_value("maxPerDay", @backing_store.get("maxPerDay"))
          writer.write_object_value("maxPerSecond", @backing_store.get("maxPerSecond"))
          writer.write_string_value("name", @backing_store.get("name"))
        end
      end
    end
  end
end
