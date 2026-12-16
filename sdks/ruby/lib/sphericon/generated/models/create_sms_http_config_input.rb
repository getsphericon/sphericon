# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # SMS over HTTP credentials as a create writes them
      class CreateSmsHttpConfigInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # HTTP Basic account identifier, without a colon
        def account_id
          @backing_store.get("accountId")
        end

        def account_id=(value)
          @backing_store.set("accountId", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # HTTPS translator endpoint without user information or a fragment
        def endpoint
          @backing_store.get("endpoint")
        end

        def endpoint=(value)
          @backing_store.set("endpoint", value)
        end

        # Configured sender
        def from
          @backing_store.get("from")
        end

        def from=(value)
          @backing_store.set("from", value)
        end

        # The kind property
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # Write-only HTTP Basic secret; blank keeps the stored secret for the same endpoint
        def secret
          @backing_store.get("secret")
        end

        def secret=(value)
          @backing_store.set("secret", value)
        end

        # Instantiates a new CreateSmsHttpConfigInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a create_sms_http_config_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          CreateSmsHttpConfigInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "accountId" => ->(n) { @backing_store.set("accountId", n.get_string_value) },
            "endpoint" => ->(n) { @backing_store.set("endpoint", n.get_string_value) },
            "from" => ->(n) { @backing_store.set("from", n.get_string_value) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::CreateSmsHttpConfigInputKind)) },
            "secret" => ->(n) { @backing_store.set("secret", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("accountId", @backing_store.get("accountId"))
          writer.write_string_value("endpoint", @backing_store.get("endpoint"))
          writer.write_string_value("from", @backing_store.get("from"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_string_value("secret", @backing_store.get("secret"))
        end
      end
    end
  end
end
